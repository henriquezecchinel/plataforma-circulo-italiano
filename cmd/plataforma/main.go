package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"circuloitaliano/internal/config"
	"circuloitaliano/internal/db"
	"circuloitaliano/internal/handlers"
	"circuloitaliano/internal/services"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	c, err := config.Parse(args, os.Stderr)
	if err != nil {
		return err
	}
	if c.Command == "config" {
		return json.NewEncoder(os.Stdout).Encode(c)
	}
	if c.Command == "health" {
		return health(c)
	}
	if c.Command == "restore" {
		if err = db.Restore(c.From, c.To); err != nil {
			return err
		}
		fmt.Println("Restauração íntegra em novo arquivo; sessões revogadas:", c.To)
		return nil
	}
	if c.Command == "backup" || c.Command == "revoke-user" {
		if _, err = os.Lstat(c.DB); err != nil {
			return fmt.Errorf("banco existente obrigatório para %s: %w", c.Command, err)
		}
	}
	store, err := db.Open(c.DB)
	if err != nil {
		return err
	}
	defer store.Close()
	service := services.New(store)
	ctx := context.Background()
	switch c.Command {
	case "backup":
		p, e := store.Backup(ctx, c.BackupDir, false, time.Now())
		if e != nil {
			return e
		}
		fmt.Println(p)
		return nil
	case "create-user":
		// Password is read from stdin only, never flags, logs, command-line arguments.
		data, e := io.ReadAll(io.LimitReader(os.Stdin, 74))
		if e != nil {
			return e
		}
		password := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
		u, e := service.CreateUser(ctx, c.Username, c.Name, password)
		if e != nil {
			return e
		}
		fmt.Printf("Responsável autorizado criado (id=%d).\n", u.ID)
		return nil
	case "revoke-user":
		var id int64
		if e := store.DB.QueryRow("SELECT id FROM users WHERE username=?", c.Username).Scan(&id); e != nil {
			return errors.New("usuário não encontrado")
		}
		if e := service.RevokeUser(ctx, id); e != nil {
			return e
		}
		fmt.Println("Sessões do responsável revogadas.")
		return nil
	}
	logger := log.New(os.Stderr, "plataforma: ", log.LstdFlags)
	handler := handlers.New(service, handlers.Options{Version: version, Frontend: c.Frontend, Origin: c.Origin, SecureCookie: c.SecureCookie, Logger: logger})
	signalCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	workerCtx, cancel := context.WithCancel(signalCtx)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); store.DailyBackups(workerCtx, c.BackupDir, logger) }()
	server := &http.Server{Addr: c.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384, ErrorLog: logger}
	failed := make(chan error, 1)
	go func() {
		logger.Printf("HTTP em %s (Ctrl+C para parar)", c.Addr)
		if c.Cert != "" {
			failed <- server.ListenAndServeTLS(c.Cert, c.Key)
		} else {
			failed <- server.ListenAndServe()
		}
	}()
	select {
	case <-signalCtx.Done():
	case err = <-failed:
	}
	cancel()
	shutdownCtx, finish := context.WithTimeout(context.Background(), 10*time.Second)
	defer finish()
	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = server.Close()
	}
	wg.Wait()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return shutdownErr
}
func health(c config.Config) error {
	host, port, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	scheme := "http"
	if c.Cert != "" {
		scheme = "https"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(scheme + "://" + net.JoinHostPort(host, port) + "/api/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var result struct {
		Status string `json:"status"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1024)).Decode(&result); err != nil {
		return err
	}
	if resp.StatusCode != 200 || result.Status != "ok" {
		return errors.New("health não está ok")
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
