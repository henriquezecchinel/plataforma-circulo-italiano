package db_test

import (
	"context"
	"database/sql"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"circuloitaliano/internal/db"
	"circuloitaliano/internal/models"
	"circuloitaliano/internal/services"
)

func open(t *testing.T) *db.Store {
	t.Helper()
	s, err := db.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
func TestBackupWithRelativeDirectory(t *testing.T) {
	store := open(t)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Rel(cwd, filepath.Join(t.TempDir(), "relative-backups"))
	if err != nil || filepath.IsAbs(dir) {
		t.Fatal("expected relative path", dir, err)
	}
	for _, daily := range []bool{false, true} {
		path, err := store.Backup(context.Background(), dir, daily, time.Now())
		if err != nil {
			t.Fatal("relative backup directory failed", daily, err)
		}
		if !filepath.IsAbs(path) {
			t.Fatal("backup must return an unambiguous absolute path", path)
		}
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Fatal("backup missing or empty", err)
		}
	}
}

func TestMigrationsPragmasAndDatabaseFile(t *testing.T) {
	s := open(t)
	path := s.Path
	var version, foreignKeys int
	var mode string
	if err := s.DB.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&version); err != nil || version != 1 {
		t.Fatal(version, err)
	}
	if err := s.DB.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatal("foreign keys off", err)
	}
	if err := s.DB.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatal("WAL off", mode, err)
	}
	var timeout int
	if err := s.DB.QueryRow("PRAGMA busy_timeout").Scan(&timeout); err != nil || timeout < 5000 {
		t.Fatal("busy timeout", timeout, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if err = db.Integrity(again.DB); err != nil {
		t.Fatal(err)
	}
	if err = again.DB.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&version); err != nil || version != 1 {
		t.Fatal("migration repeated", version, err)
	}
	empty := filepath.Join(t.TempDir(), "existing.sqlite")
	if err = os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	previous, err := db.Open(empty)
	if err != nil {
		t.Fatal(err)
	}
	_ = previous.Close()
	link := filepath.Join(t.TempDir(), "linked.sqlite")
	t.Run("symlink", func(t *testing.T) {
		if err := os.Symlink(path, link); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("symlink permission unavailable: %v", err)
			}
			t.Fatal(err)
		}
		if linked, err := db.Open(link); err == nil {
			_ = linked.Close()
			t.Fatal("symlink DB accepted")
		}
	})
}
func TestBackupRestoreConsistencyRetentionPermissionsAndRevokedSessions(t *testing.T) {
	store := open(t)
	service := services.New(store)
	service.Now = func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) }
	ctx := context.Background()
	user, err := service.CreateUser(ctx, "responsavel", "Responsável", "senha-de-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	_, token, _, err := service.Login(ctx, user.Username, "senha-de-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "backups")
	anchor := service.Now()
	var last string
	for day := 0; day < 9; day++ {
		last, err = store.Backup(context.Background(), dir, true, anchor.AddDate(0, 0, day))
		if err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 7 {
		t.Fatalf("retention got %d", len(entries))
	}
	if entries[0].Name() != "auto-2026-11-18.sqlite" {
		t.Fatal("retained wrong dates", entries)
	}
	again, err := store.Backup(context.Background(), dir, true, anchor.AddDate(0, 0, 8))
	if err != nil || again != last {
		t.Fatal("daily not idempotent", again, err)
	}
	manual, err := store.Backup(context.Background(), dir, false, anchor)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{store.Path, manual, last} {
			fi, err := os.Stat(path)
			if err != nil || fi.Mode().Perm() != 0600 {
				t.Fatal("file permissions", path, err)
			}
		}
		fi, err := os.Stat(dir)
		if err != nil || fi.Mode().Perm() != 0700 {
			t.Fatal("directory permissions", err)
		}
	}
	target := filepath.Join(t.TempDir(), "restored.sqlite")
	if err = db.Restore(manual, target); err != nil {
		t.Fatal(err)
	}
	restored, err := db.Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err = db.Integrity(restored.DB); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"items", "movements", "volunteers", "campaigns", "users"} {
		var a, b int
		if err = store.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&a); err != nil {
			t.Fatal(err)
		}
		if err = restored.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&b); err != nil || a != b {
			t.Fatalf("restore counts %s %d %d %v", table, a, b, err)
		}
	}
	if _, err = services.New(restored).Authenticate(context.Background(), token); err == nil {
		t.Fatal("restoration revived cookie")
	}
	if err = db.Restore(manual, target); err == nil {
		t.Fatal("restore overwrote destination")
	}
	if err = db.Restore(manual, manual); err == nil {
		t.Fatal("restore overwrote source")
	}
	bad := filepath.Join(t.TempDir(), "corrupt.sqlite")
	if err = os.WriteFile(bad, []byte("not a database"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = db.Restore(bad, filepath.Join(t.TempDir(), "bad-target.sqlite")); err == nil {
		t.Fatal("corrupt backup restored")
	}
}
func TestBackupDuringWritesIsConsistent(t *testing.T) {
	store := open(t)
	s := services.New(store)
	ctx := context.Background()
	result, err := store.DB.Exec("INSERT INTO users(username,name,password_hash) VALUES('test','Responsável','not-login-enabled')")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	item, err := s.CreateItem(ctx, models.Item{Name: "Arroz", Category: "Teste", Unit: "kg"})
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{ID: uid, Name: "Responsável"}
	var wg sync.WaitGroup
	errs := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for n := 0; n < 100; n++ {
			if _, e := s.CreateMovement(ctx, services.MovementInput{Type: "entry", ItemID: item.ID, Quantity: 1, Date: "2026-11-16"}, user); e != nil {
				errs <- e
				return
			}
		}
	}()
	dir := t.TempDir()
	for n := 0; n < 3; n++ {
		p, e := store.Backup(ctx, dir, false, time.Now())
		if e != nil {
			t.Fatal(e)
		}
		slashPath := filepath.ToSlash(p)
		if !strings.HasPrefix(slashPath, "/") {
			slashPath = "/" + slashPath
		}
		u := url.URL{Scheme: "file", Path: slashPath, RawQuery: "mode=ro"}
		snapshot, e := sql.Open("sqlite", u.String())
		if e != nil {
			t.Fatal(e)
		}
		var stock, ledger int64
		e = snapshot.QueryRow("SELECT balance_milli,(SELECT coalesce(sum(quantity_milli),0) FROM movements) FROM items WHERE id=?", item.ID).Scan(&stock, &ledger)
		if e != nil {
			_ = snapshot.Close()
			t.Fatal(e)
		}
		if stock != ledger {
			_ = snapshot.Close()
			t.Fatalf("inconsistent WAL snapshot: stock=%d ledger=%d", stock, ledger)
		}
		if e = db.Integrity(snapshot); e != nil {
			_ = snapshot.Close()
			t.Fatal(e)
		}
		_ = snapshot.Close()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
}
func TestDailySchedulerStopsWithContext(t *testing.T) {
	store := open(t)
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { store.DailyBackups(ctx, dir, log.New(io.Discard, "", 0)); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	found := false
	for time.Now().Before(deadline) {
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasPrefix(f.Name(), "auto-") {
				found = true
			}
		}
		if found {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("scheduler did not stop")
	}
	if !found {
		t.Fatal("scheduler did not create today's backup")
	}
}
