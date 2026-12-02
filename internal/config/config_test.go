package config

import (
	"io"
	"testing"
)

func TestConfigDefaultsAndFlags(t *testing.T) {
	t.Setenv("APP_ADDR", "127.0.0.1:8103")
	t.Setenv("APP_SECURE_COOKIE", "false")
	c, err := Parse(nil, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if c.Command != "serve" || c.Addr != "127.0.0.1:8103" {
		t.Fatalf("bad defaults: %+v", c)
	}
	t.Setenv("APP_DB", "data/alternativa.sqlite")
	c, err = Parse([]string{"serve", "--addr", "127.0.0.1:0"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if c.DB != "data/alternativa.sqlite" {
		t.Fatalf("flag did not override env: %+v", c)
	}
}
func TestConfigErrors(t *testing.T) {
	t.Setenv("APP_SECURE_COOKIE", "false")
	for _, args := range [][]string{{"bad"}, {"serve", "--addr", "1234"}, {"serve", "--cert", "only.pem"}, {"restore"}, {"serve", "--origin", "https://example.invalid/path"}, {"serve", "--db", ""}, {"serve", "extra"}, {"serve", "--origin", "https://user:pass@example.invalid"}} {
		if _, err := Parse(args, io.Discard); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	t.Setenv("APP_SECURE_COOKIE", "maybe")
	if _, err := Parse(nil, io.Discard); err == nil {
		t.Fatal("invalid env accepted")
	}
}
