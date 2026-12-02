package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"circuloitaliano/internal/db"
	"circuloitaliano/internal/handlers"
	"circuloitaliano/internal/services"
)

func cleanEnv(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{"APP_SECURE_COOKIE": "false", "APP_ORIGIN": "", "APP_TLS_CERT": "", "APP_TLS_KEY": "", "APP_ADDR": "127.0.0.1:8103"} {
		t.Setenv(k, v)
	}
}
func TestCLIHealthAgainstRealStore(t *testing.T) {
	cleanEnv(t)
	store, err := db.Open(filepath.Join(t.TempDir(), "health.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := httptest.NewServer(handlers.New(services.New(store), handlers.Options{}))
	defer server.Close()
	if err = run([]string{"health", "--addr", strings.TrimPrefix(server.URL, "http://")}); err != nil {
		t.Fatal(err)
	}
	if err = run([]string{"unknown"}); err == nil {
		t.Fatal("unknown command accepted")
	}
	if err = run([]string{"config"}); err != nil {
		t.Fatal(err)
	}
}
func TestCLIBackupRestoreAndRefuseMissingDB(t *testing.T) {
	cleanEnv(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "origem.sqlite")
	store, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	backups := filepath.Join(dir, "backups")
	if err = run([]string{"backup", "--db", path, "--backup-dir", backups}); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(backups)
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	restore := filepath.Join(dir, "restored.sqlite")
	args := []string{"restore", "--from", filepath.Join(backups, files[0].Name()), "--to", restore}
	if err = run(args); err != nil {
		t.Fatal(err)
	}
	if err = run(args); err == nil {
		t.Fatal("overwrote restore")
	}
	missing := filepath.Join(dir, "missing.sqlite")
	if err = run([]string{"backup", "--db", missing, "--backup-dir", backups}); err == nil {
		t.Fatal("backed up missing DB")
	}
	if _, err = os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("backup created missing DB")
	}
}
func TestCLICreateUserAndRevoke(t *testing.T) {
	cleanEnv(t)
	path := filepath.Join(t.TempDir(), "normal.sqlite")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.WriteString("senha-de-teste-12345\n")
	if err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	original := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = original; _ = r.Close() }()
	if err = run([]string{"create-user", "--db", path, "--username", "responsavel", "--name", "Responsável"}); err != nil {
		t.Fatal(err)
	}
	store, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := services.New(store)
	_, token, _, err := s.Login(context.Background(), "responsavel", "senha-de-teste-12345")
	if err != nil {
		t.Fatal(err)
	}
	if err = run([]string{"revoke-user", "--db", path, "--username", "responsavel"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(context.Background(), token); err == nil {
		t.Fatal("CLI failed to revoke")
	}
	if err = run([]string{"revoke-user", "--db", path, "--username", "no-such-user"}); err == nil {
		t.Fatal("unknown user revoked")
	}
}
