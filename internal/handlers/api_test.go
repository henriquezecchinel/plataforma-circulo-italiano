package handlers

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"circuloitaliano/internal/db"
	"circuloitaliano/internal/services"
)

type apiFixture struct {
	s      *services.Service
	server *httptest.Server
	client *http.Client
	h      http.Handler
}

func setupAPI(t *testing.T) *apiFixture {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	s := services.New(store)
	s.Now = func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) }
	if _, err = s.CreateUser(context.Background(), "admin", "Responsável Teste", "senha-de-teste-1234"); err != nil {
		t.Fatal(err)
	}
	h := New(s, Options{Version: "test-v1", Frontend: filepath.Join(t.TempDir(), "absent")})
	server := httptest.NewServer(h)
	jar, _ := cookiejar.New(nil)
	f := &apiFixture{s: s, server: server, client: &http.Client{Jar: jar, Timeout: 5 * time.Second}, h: h}
	t.Cleanup(func() { server.Close(); _ = store.Close() })
	return f
}
func (f *apiFixture) request(t *testing.T, method, path string, input any, want int) map[string]any {
	t.Helper()
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, f.server.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", f.server.URL)
	res, err := f.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != want {
		t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, res.StatusCode, want, data)
	}
	var result map[string]any
	if err = json.Unmarshal(data, &result); err != nil {
		t.Fatalf("not JSON: %s (%v)", data, err)
	}
	if want >= 400 {
		if _, ok := result["error"].(string); !ok {
			t.Fatal("missing error", result)
		}
	}
	return result
}
func (f *apiFixture) login(t *testing.T) {
	f.request(t, "POST", "/api/auth/login", map[string]any{"username": "admin", "password": "senha-de-teste-1234"}, 200)
}
func emptyBody() map[string]any { return map[string]any{} }
func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
func fmtID(prefix string, id any) string { return prefix + fmt.Sprintf("%.0f", id) }

func TestHTTPAuthenticationAuthorizationLogoutExpiry(t *testing.T) {
	f := setupAPI(t)
	for _, p := range []string{"/api/auth/me", "/api/dashboard", "/api/items", "/api/stock", "/api/movements", "/api/volunteers", "/api/campaigns"} {
		f.request(t, "GET", p, nil, 401)
	}
	for _, test := range []struct{ method, path string }{{"POST", "/api/items"}, {"POST", "/api/movements"}, {"POST", "/api/volunteers"}, {"PUT", "/api/volunteers/1"}, {"POST", "/api/campaigns"}, {"PUT", "/api/campaigns/1"}, {"POST", "/api/campaigns/1/publish"}, {"POST", "/api/campaigns/1/close"}, {"POST", "/api/auth/logout"}} {
		f.request(t, test.method, test.path, emptyBody(), 401)
	}
	f.request(t, "POST", "/api/auth/login", map[string]string{"username": "admin", "password": "incorrect"}, 401)
	f.login(t)
	me := f.request(t, "GET", "/api/auth/me", nil, 200)
	u := me["user"].(map[string]any)
	if u["name"] != "Responsável Teste" || len(u) != 3 {
		t.Fatal(me)
	}
	cookies := f.client.Jar.Cookies(mustURL(t, f.server.URL))
	if len(cookies) != 1 || len(cookies[0].Value) != 43 {
		t.Fatal("no session", cookies)
	}
	old := cookies[0].Value
	f.request(t, "POST", "/api/auth/logout", emptyBody(), 200)
	f.request(t, "GET", "/api/auth/me", nil, 401)
	req := httptest.NewRequest("GET", "http://example.com/api/auth/me", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: old})
	rr := httptest.NewRecorder()
	f.h.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatal("revoked cookie accepted")
	}
	f.login(t)
	now := f.s.Now()
	f.s.Now = func() time.Time { return now.Add(9 * time.Hour) }
	f.request(t, "GET", "/api/auth/me", nil, 401)
}

func TestHTTPMetadataAndEmptyInstallation(t *testing.T) {
	f := setupAPI(t)
	meta := f.request(t, "GET", "/api/meta", nil, 200)
	if meta["name"] != "Círculo Italiano — gestão solidária" || meta["version"] != "test-v1" {
		t.Fatal(meta)
	}
	campaigns := f.request(t, "GET", "/api/public/campaigns", nil, 200)
	if items, ok := campaigns["items"].([]any); !ok || len(items) != 0 {
		t.Fatal(campaigns)
	}
	f.login(t)
	for _, path := range []string{"/api/items", "/api/movements", "/api/volunteers", "/api/campaigns"} {
		result := f.request(t, "GET", path, nil, 200)
		if items, ok := result["items"].([]any); !ok || len(items) != 0 {
			t.Fatal(path, result)
		}
	}
}

func TestHTTPOriginCSRFAndCookieFlags(t *testing.T) {
	f := setupAPI(t)
	f.login(t)
	for _, origin := range []string{"", "null", "http://evil.invalid", "http://example.com.evil.invalid", "http://user:pass@example.com", "http://example.com/path"} {
		r := httptest.NewRequest("POST", "http://example.com/api/auth/logout", strings.NewReader("{}"))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		f.h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("origin %q accepted (%d)", origin, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "https://example.com/api/auth/login", strings.NewReader(`{"username":"admin","password":"senha-de-teste-1234"}`))
	r.TLS = &tls.ConnectionState{}
	r.Header.Set("Origin", "https://example.com")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("unsafe cookie %+v", cookies)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("CORS exposure")
	}
	r = httptest.NewRequest("POST", "http://example.com/api/auth/login", strings.NewReader(`{"username":"admin","password":"senha-de-teste-1234"}`))
	r.Header.Set("Origin", "http://example.com")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("cross-site fetch accepted")
	}
}

func TestHTTPRateLimitAndJSONValidation(t *testing.T) {
	f := setupAPI(t)
	for i := 0; i < 20; i++ {
		r := httptest.NewRequest("POST", "http://example.com/api/auth/login", strings.NewReader(`{"unknown":true}`))
		r.Header.Set("Origin", "http://example.com")
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Forwarded-For", string(rune('a'+i)))
		w := httptest.NewRecorder()
		f.h.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "http://example.com/api/auth/login", strings.NewReader("{}"))
	r.Header.Set("Origin", "http://example.com")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("no rate limit", w.Code)
	}
	now := f.s.Now()
	f.s.Now = func() time.Time { return now.Add(16 * time.Minute) }
	w = httptest.NewRecorder()
	r.Body = io.NopCloser(strings.NewReader(`{"unknown":1}`))
	f.h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("limiter failed to reset: %d", w.Code)
	}
}

func TestHTTPItemsMovementsFiltersValidation(t *testing.T) {
	f := setupAPI(t)
	f.login(t)
	i := f.request(t, "POST", "/api/items", map[string]any{"name": "Arroz Teste", "category": "Alimentos", "unit": "kg"}, 201)
	iid := i["id"]
	f.request(t, "POST", "/api/items", map[string]any{"name": "Sem unidade", "category": "Alimentos"}, 400)
	base := map[string]any{"type": "entry", "item_id": iid, "quantity": 3.125, "date": "2026-11-01"}
	m := f.request(t, "POST", "/api/movements", base, 201)
	if m["donor"] != "" || m["quantity"] != 3.125 || m["responsible_name"] != "Responsável Teste" {
		t.Fatal(m)
	}
	for _, test := range []struct {
		key   string
		value any
	}{{"quantity", 0}, {"quantity", -1}, {"quantity", 0.0001}, {"date", "2026-02-30"}, {"responsible_name", "Fake actor"}, {"unit", "litro"}, {"donor", strings.Repeat("a", 201)}} {
		copy := map[string]any{}
		for k, v := range base {
			copy[k] = v
		}
		copy[test.key] = test.value
		f.request(t, "POST", "/api/movements", copy, 400)
	}
	f.request(t, "POST", "/api/movements", map[string]any{"type": "exit", "item_id": iid, "quantity": 4, "date": "2026-11-16", "purpose": "Ensaio"}, 409)
	f.request(t, "POST", "/api/movements", map[string]any{"type": "exit", "item_id": iid, "quantity": 1.125, "date": "2026-11-16", "purpose": "Ensaio"}, 201)
	page := f.request(t, "GET", "/api/movements?from=2026-11-16&type=exit&page=1&page_size=1", nil, 200)
	if page["total"] != float64(1) || len(page["items"].([]any)) != 1 {
		t.Fatal(page)
	}
	stock := f.request(t, "GET", "/api/stock?category=Alimentos&q=Arroz", nil, 200)
	items := stock["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["balance"] != float64(2) {
		t.Fatal(stock)
	}
	f.request(t, "GET", "/api/movements?page=NaN", nil, 400)
	f.request(t, "DELETE", "/api/movements", emptyBody(), 405)
	f.request(t, "POST", "/api/items", map[string]any{"name": strings.Repeat("x", 33000), "category": "x", "unit": "kg"}, 400)
	// SQL metacharacters are data, not instructions.
	f.request(t, "GET", "/api/stock?q=%27%20OR%201%3D1%20--", nil, 200)
}

func TestHTTPVolunteersCampaignCRUDAndPublicWhitelist(t *testing.T) {
	f := setupAPI(t)
	f.login(t)
	v := f.request(t, "POST", "/api/volunteers", map[string]any{"name": "Voluntário 01", "contact": "one@example.invalid", "availability": "Sábado"}, 201)
	body := map[string]any{"name": "Voluntário editado", "contact": "two@example.invalid", "availability": "Domingo", "status": "inactive"}
	f.request(t, "PUT", fmtID("/api/volunteers/", v["id"]), body, 200)
	vs := f.request(t, "GET", "/api/volunteers?q=editado&status=inactive", nil, 200)
	if len(vs["items"].([]any)) != 1 {
		t.Fatal(vs)
	}
	body["status"] = "active"
	f.request(t, "PUT", fmtID("/api/volunteers/", v["id"]), body, 200)
	var users int
	if err := f.s.Store.DB.QueryRow("SELECT count(*) FROM users").Scan(&users); err != nil || users != 1 {
		t.Fatal("volunteer created login", users, err)
	}
	cbody := map[string]any{"title": "Campanha de livros", "description": "Coleta de livros", "start_date": "2026-11-01", "end_date": "2026-12-31", "location": "Biblioteca", "contact": "campanha@example.invalid", "needed_items": "Livros"}
	c := f.request(t, "POST", "/api/campaigns", cbody, 201)
	if c["status"] != "draft" {
		t.Fatal(c)
	}
	cid := fmtID("/api/campaigns/", c["id"])
	public := f.request(t, "GET", "/api/public/campaigns", nil, 200)
	if len(public["items"].([]any)) != 0 {
		t.Fatal("draft leaked")
	}
	cbody["title"] = "Campanha revisada"
	f.request(t, "PUT", cid, cbody, 200)
	f.request(t, "POST", cid+"/publish", emptyBody(), 200)
	// Separate unauthenticated browser/client receives explicit DTO only.
	clean := &http.Client{Timeout: 5 * time.Second}
	res, err := clean.Get(f.server.URL + "/api/public/campaigns")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var publicBody struct {
		Items []map[string]any `json:"items"`
	}
	if err = json.NewDecoder(res.Body).Decode(&publicBody); err != nil {
		t.Fatal(err)
	}
	if len(publicBody.Items) != 1 {
		t.Fatal(publicBody)
	}
	allowed := map[string]bool{"id": true, "title": true, "description": true, "start_date": true, "end_date": true, "location": true, "contact": true, "needed_items": true, "status": true}
	for k := range publicBody.Items[0] {
		if !allowed[k] {
			t.Fatal("public leaked field", k)
		}
	}
	if len(publicBody.Items[0]) != len(allowed) {
		t.Fatal("public missing contract fields")
	}
	f.request(t, "POST", cid+"/close", emptyBody(), 200)
	public = f.request(t, "GET", "/api/public/campaigns", nil, 200)
	if len(public["items"].([]any)) != 0 {
		t.Fatal("closed still public")
	}
	f.request(t, "PUT", "/api/volunteers/999", body, 404)
	f.request(t, "POST", "/api/campaigns/999/publish", emptyBody(), 404)
}

func TestHTTPSPAFallbackNeverServesPrivateFilesOrAPIs(t *testing.T) {
	f := setupAPI(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<html>Plataforma Círculo Italiano</html>"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.js"), []byte("console.log('test')"), 0600); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(secret, []byte("must never leak"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "leak.js")); err != nil && runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	for _, file := range []string{"go.mod", "private.sqlite", "bundle.js.map", "settings.json"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("must never leak"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := New(f.s, Options{Frontend: root})
	for _, test := range []struct {
		path string
		code int
		html bool
	}{{"/admin", 200, true}, {"/campanhas", 200, true}, {"/main.js", 200, false}, {"/missing.js", 404, false}, {"/api/typo", 404, false}, {"/api", 404, false}, {"/.env", 404, false}, {"/leak.js", 404, false}, {"/go.mod", 404, false}, {"/private.sqlite", 404, false}, {"/bundle.js.map", 404, false}, {"/settings.json", 404, false}} {
		r := httptest.NewRequest("GET", "http://example.com"+test.path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.code || strings.Contains(w.Body.String(), "must never leak") {
			t.Fatalf("%s status=%d body=%s", test.path, w.Code, w.Body.String())
		}
		if test.html && !strings.Contains(w.Body.String(), "Plataforma Círculo Italiano") {
			t.Fatal("SPA missing")
		}
		if strings.HasPrefix(test.path, "/api") && !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal("API fell back to HTML")
		}
	}
	r := httptest.NewRequest("GET", "http://example.com/admin", nil)
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "Frontend Angular") {
		t.Fatal("no clear missing-build error")
	}
}

func TestHTTPStrictJSONAndSecurityHeaders(t *testing.T) {
	f := setupAPI(t)
	for _, test := range []struct{ body, contentType string }{
		{"null", "application/json"}, {"[]", "application/json"},
		{"{} {}", "application/json"}, {"{", "application/json"},
		{"{}", "text/plain"}, {"", "application/json"},
		{`{"unexpected":true}`, "application/json"},
	} {
		r := httptest.NewRequest("POST", "http://example.com/api/auth/login", strings.NewReader(test.body))
		r.Header.Set("Origin", "http://example.com")
		r.Header.Set("Content-Type", test.contentType)
		w := httptest.NewRecorder()
		f.h.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatalf("accepted JSON %q: status %d", test.body, w.Code)
		}
	}
	f.request(t, "GET", "/api/auth/login", nil, 405)
	r := httptest.NewRequest("GET", "http://example.com/api/health", nil)
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	for _, name := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy", "Cache-Control"} {
		if w.Header().Get(name) == "" {
			t.Fatal("missing security header", name)
		}
	}
}

func TestHTTPConcurrentExits(t *testing.T) {
	f := setupAPI(t)
	f.login(t)
	i := f.request(t, "POST", "/api/items", map[string]any{"name": "Item compartilhado", "category": "Teste", "unit": "unidade"}, 201)
	f.request(t, "POST", "/api/movements", map[string]any{"type": "entry", "item_id": i["id"], "quantity": 3, "date": "2026-11-16"}, 201)
	var wg sync.WaitGroup
	status := make(chan int, 10)
	for n := 0; n < 10; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, _ := json.Marshal(map[string]any{"type": "exit", "item_id": i["id"], "quantity": 1, "date": "2026-11-16", "purpose": "Teste"})
			r, _ := http.NewRequest("POST", f.server.URL+"/api/movements", bytes.NewReader(data))
			r.Header.Set("Origin", f.server.URL)
			r.Header.Set("Content-Type", "application/json")
			res, err := f.client.Do(r)
			if err != nil {
				status <- 0
				return
			}
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
			status <- res.StatusCode
		}()
	}
	wg.Wait()
	close(status)
	success, conflicts := 0, 0
	for code := range status {
		switch code {
		case 201:
			success++
		case 409:
			conflicts++
		default:
			t.Fatalf("unexpected status %d", code)
		}
	}
	if success != 3 || conflicts != 7 {
		t.Fatalf("success %d conflicts %d", success, conflicts)
	}
	stock := f.request(t, "GET", "/api/stock", nil, 200)
	if stock["items"].([]any)[0].(map[string]any)["balance"] != float64(0) {
		t.Fatal(stock)
	}
}
