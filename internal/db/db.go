package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	DB   *sql.DB
	Path string
}

func Open(path string) (*Store, error) {
	if path == "" || path == ":memory:" {
		return nil, errors.New("informe um caminho de arquivo SQLite")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	_, statErr := os.Lstat(abs)
	existed := statErr == nil
	if statErr != nil && !os.IsNotExist(statErr) {
		return nil, statErr
	}
	if existed {
		fi, e := os.Lstat(abs)
		if e != nil || !fi.Mode().IsRegular() {
			return nil, errors.New("banco deve ser arquivo regular, sem link simbólico")
		}
	}
	if err = os.MkdirAll(filepath.Dir(abs), 0700); err != nil {
		return nil, err
	}
	if !existed {
		f, e := os.OpenFile(abs, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if e != nil {
			return nil, e
		}
		if e = f.Close(); e != nil {
			return nil, e
		}
	}
	if err = os.Chmod(abs, 0600); err != nil {
		return nil, err
	}
	uri := fileURI(abs)
	database, err := sql.Open("sqlite", uri+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	fail := func(err error) (*Store, error) { _ = database.Close(); return nil, err }
	if err = database.Ping(); err != nil {
		return fail(err)
	}
	if err = checkLegacyDatabase(database); err != nil {
		return fail(err)
	}
	s := &Store{DB: database, Path: abs}
	if err = s.migrate(); err != nil {
		return fail(err)
	}
	return s, nil
}

// Reject installations provisioned by the retired sample loader without changing their records.
func checkLegacyDatabase(database *sql.DB) error {
	var hasSettings bool
	if err := database.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='app_settings')").Scan(&hasSettings); err != nil || !hasSettings {
		return err
	}
	var marked bool
	err := database.QueryRow("SELECT EXISTS(SELECT 1 FROM app_settings WHERE key IN ('seed_version','seed_date') OR (key='demo' AND value='true'))").Scan(&marked)
	if err != nil {
		return err
	}
	if marked {
		return errors.New("banco incompatível: selecione uma base operacional ou informe um novo caminho")
	}
	return nil
}

func fileURI(path string) string {
	slashPath := filepath.ToSlash(path)
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	return (&url.URL{Scheme: "file", Path: slashPath}).String()
}

func (s *Store) Close() error { return s.DB.Close() }
func (s *Store) migrate() error {
	if _, err := s.DB.Exec("CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		return err
	}
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	for _, f := range files {
		n, err := strconv.Atoi(strings.SplitN(f.Name(), "_", 2)[0])
		if err != nil {
			return err
		}
		var found int
		if err = s.DB.QueryRow("SELECT count(*) FROM schema_migrations WHERE version=?", n).Scan(&found); err != nil {
			return err
		}
		if found > 0 {
			continue
		}
		content, err := migrations.ReadFile("migrations/" + f.Name())
		if err != nil {
			return err
		}
		tx, err := s.DB.BeginTx(context.Background(), nil)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(string(content)); err == nil {
			_, err = tx.Exec("INSERT INTO schema_migrations(version) VALUES(?)", n)
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", n, err)
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func Integrity(database *sql.DB) error {
	var result string
	if err := database.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return err
	}
	if result != "ok" {
		return errors.New("integridade SQLite inválida")
	}
	rows, err := database.Query("PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return errors.New("chave estrangeira inválida")
	}
	return rows.Err()
}
