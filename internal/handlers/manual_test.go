package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHTTPManualPDFStaticAndPrivateExtensions(t *testing.T) {
	f := setupAPI(t)
	root := t.TempDir()
	pdf := []byte("%PDF-1.4\n%%EOF\n")
	for name, content := range map[string][]byte{
		"index.html":                  []byte("<html>test</html>"),
		"manual-circulo-italiano.pdf": pdf,
		"private.sqlite":              []byte("not public"),
		"credentials.json":            []byte("not public"),
	} {
		if err := os.WriteFile(filepath.Join(root, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.pdf")
	if err := os.WriteFile(outside, pdf, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "outside.pdf")); err != nil && runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	h := New(f.s, Options{Frontend: root})
	for _, test := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/manual-circulo-italiano.pdf", 200},
		{http.MethodHead, "/manual-circulo-italiano.pdf", 200},
		{http.MethodGet, "/missing.pdf", 404},
		{http.MethodGet, "/outside.pdf", 404},
		{http.MethodGet, "/private.sqlite", 404},
		{http.MethodGet, "/credentials.json", 404},
	} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(test.method, "http://example.com"+test.path, nil))
		if rr.Code != test.status {
			t.Fatalf("%s %s: %d", test.method, test.path, rr.Code)
		}
		if test.status == 200 && !strings.HasPrefix(rr.Header().Get("Content-Type"), "application/pdf") {
			t.Fatalf("PDF MIME incorrect: %s", rr.Header().Get("Content-Type"))
		}
		if test.method == http.MethodHead && rr.Body.Len() != 0 {
			t.Fatal("HEAD returned a body")
		}
	}
	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "http://example.com/manual-circulo-italiano.pdf", nil)
	r.Header.Set("Range", "bytes=0-7")
	h.ServeHTTP(rr, r)
	if rr.Code != 206 || rr.Body.String() != "%PDF-1.4" {
		t.Fatal("PDF Range request failed")
	}
}
