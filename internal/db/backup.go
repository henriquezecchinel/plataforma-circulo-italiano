package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Backup uses SQLite's consistent online VACUUM INTO, including committed WAL data.
func (s *Store) Backup(ctx context.Context, dir string, daily bool, now time.Time) (string, error) {
	// SQLite file URIs used for validation require an unambiguous absolute path.
	absoluteDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	dir = absoluteDir
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("diretório de backup inválido")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return "", err
	}
	name := "manual-" + now.UTC().Format("20060102T150405.000000000") + ".sqlite"
	if daily {
		name = "auto-" + now.UTC().Format("2006-01-02") + ".sqlite"
	}
	dest := filepath.Join(dir, name)
	if _, err := os.Lstat(dest); err == nil {
		if daily {
			fi, statErr := os.Lstat(dest)
			if statErr != nil || !fi.Mode().IsRegular() {
				return "", errors.New("backup diário existente não é arquivo regular")
			}
			if err = validateFile(dest); err != nil {
				return "", err
			}
			if err = os.Chmod(dest, 0600); err != nil {
				return "", err
			}
			if err = retainDaily(dir, 7); err != nil {
				return "", err
			}
			return dest, nil
		}
		return "", errors.New("backup já existe")
	} else if !os.IsNotExist(err) {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".backup-*.sqlite")
	if err != nil {
		return "", err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if err = f.Close(); err != nil {
		return "", err
	}
	// SQLite's VACUUM INTO accepts a bound filename; no shell/string interpolation.
	if _, err = s.DB.ExecContext(ctx, "VACUUM INTO ?", temp); err != nil {
		return "", err
	}
	if err = validateFile(temp); err != nil {
		return "", err
	}
	if err = syncFile(temp); err != nil {
		return "", err
	}
	// Link publishes without silently overwriting even under concurrent processes.
	if err = os.Link(temp, dest); err != nil {
		if daily && errors.Is(err, os.ErrExist) {
			return dest, nil
		}
		return "", err
	}
	if daily {
		if err = retainDaily(dir, 7); err != nil {
			return "", err
		}
	}
	return dest, nil
}

func retainDaily(dir string, keep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	names := []string{}
	for _, e := range entries {
		n := e.Name()
		if e.Type().IsRegular() && strings.HasPrefix(n, "auto-") && strings.HasSuffix(n, ".sqlite") {
			if _, err := time.Parse("2006-01-02", strings.TrimSuffix(strings.TrimPrefix(n, "auto-"), ".sqlite")); err == nil {
				names = append(names, n)
			}
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		if err = os.Remove(filepath.Join(dir, names[0])); err != nil {
			return err
		}
		names = names[1:]
	}
	return nil
}

// DailyBackups stops with ctx; no OS scheduler/autostart is installed.
func (s *Store) DailyBackups(ctx context.Context, dir string, logger *log.Logger) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		if _, err := s.Backup(ctx, dir, true, time.Now()); err != nil && ctx.Err() == nil {
			logger.Print("backup diário falhou; verifique diretório e integridade")
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func validateFile(path string) error {
	database, err := sql.Open("sqlite", fileURI(path)+"?mode=ro&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	if err = Integrity(database); err != nil {
		return err
	}
	var version int
	if err = database.QueryRow("SELECT max(version) FROM schema_migrations").Scan(&version); err != nil {
		return errors.New("arquivo não contém schema da plataforma")
	}
	if version != 1 {
		return fmt.Errorf("schema incompatível: %d", version)
	}
	return checkLegacyDatabase(database)
}
func syncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// Restore creates a DIFFERENT, nonexistent target. The source must be a completed
// backup, not a live database copied without its WAL. No existing file is replaced.
func Restore(source, target string) error {
	src, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	dst, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if src == dst {
		return errors.New("restauração exige arquivo de destino diferente")
	}
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("backup deve ser arquivo regular")
	}
	if err = validateFile(src); err != nil {
		return err
	}
	if _, err = os.Lstat(dst); !os.IsNotExist(err) {
		return errors.New("destino já existe ou é inacessível; nada foi sobrescrito")
	}
	if err = os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(dst)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = validateFile(dst); err != nil {
		return err
	}
	// Revoke sessions in the restored copy. A restored backup cannot revive cookies.
	restored, err := sql.Open("sqlite", fileURI(dst))
	if err != nil {
		return err
	}
	_, err = restored.Exec("DELETE FROM sessions")
	closeErr := restored.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	ok = true
	return nil
}
