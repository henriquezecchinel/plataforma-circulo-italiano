package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"circuloitaliano/internal/models"
	"circuloitaliano/internal/services"
)

const CookieName = "circulo_session"

type Options struct {
	Version, Frontend, Origin string
	SecureCookie              bool
	Logger                    *log.Logger
}
type API struct {
	Service *services.Service
	Options Options
	limiter *loginLimiter
}
type userKey struct{}
type endpoint func(http.ResponseWriter, *http.Request) error

func New(service *services.Service, options Options) http.Handler {
	if options.Logger == nil {
		options.Logger = log.New(io.Discard, "", 0)
	}
	a := &API{Service: service, Options: options, limiter: &loginLimiter{entries: make(map[string]attempt)}}
	mux := http.NewServeMux()
	route := func(p string, private bool, methods map[string]endpoint) {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if private {
				cookie, err := r.Cookie(CookieName)
				if err != nil {
					a.writeError(w, &services.Error{Status: 401, Message: "Entre para acessar esta área."})
					return
				}
				user, err := service.Authenticate(r.Context(), cookie.Value)
				if err != nil {
					a.writeError(w, err)
					return
				}
				r = r.WithContext(context.WithValue(r.Context(), userKey{}, user))
			}
			fn, ok := methods[r.Method]
			if !ok {
				allowed := []string{}
				for m := range methods {
					allowed = append(allowed, m)
				}
				w.Header().Set("Allow", strings.Join(allowed, ", "))
				a.writeError(w, &services.Error{Status: 405, Message: "Método não permitido."})
				return
			}
			if err := fn(w, r); err != nil {
				a.writeError(w, err)
			}
		})
	}
	route("/api/health", false, map[string]endpoint{"GET": func(w http.ResponseWriter, r *http.Request) error {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := service.Store.DB.PingContext(ctx); err != nil {
			return &services.Error{Status: 503, Message: "Banco indisponível."}
		}
		return respond(w, 200, map[string]string{"status": "ok"})
	}})
	route("/api/meta", false, map[string]endpoint{"GET": func(w http.ResponseWriter, r *http.Request) error {
		return respond(w, 200, map[string]string{"name": "Círculo Italiano — gestão solidária", "version": options.Version, "notice": "Acesso restrito às rotinas internas."})
	}})
	route("/api/auth/login", false, map[string]endpoint{"POST": a.login})
	route("/api/auth/me", true, map[string]endpoint{"GET": func(w http.ResponseWriter, r *http.Request) error {
		return respond(w, 200, map[string]any{"user": current(r)})
	}})
	route("/api/auth/logout", true, map[string]endpoint{"POST": a.logout})
	route("/api/dashboard", true, map[string]endpoint{"GET": func(w http.ResponseWriter, r *http.Request) error {
		d, err := service.Dashboard(r.Context())
		if err != nil {
			return err
		}
		return respond(w, 200, d)
	}})
	route("/api/items", true, map[string]endpoint{"GET": a.items, "POST": a.createItem})
	route("/api/stock", true, map[string]endpoint{"GET": a.items})
	route("/api/movements", true, map[string]endpoint{"GET": a.movements, "POST": a.createMovement})
	route("/api/volunteers", true, map[string]endpoint{"GET": a.volunteers, "POST": a.createVolunteer})
	route("/api/volunteers/{id}", true, map[string]endpoint{"PUT": a.updateVolunteer})
	route("/api/campaigns", true, map[string]endpoint{"GET": a.campaigns, "POST": a.createCampaign})
	route("/api/campaigns/{id}", true, map[string]endpoint{"PUT": a.updateCampaign})
	route("/api/campaigns/{id}/publish", true, map[string]endpoint{"POST": a.publishCampaign})
	route("/api/campaigns/{id}/close", true, map[string]endpoint{"POST": a.closeCampaign})
	route("/api/public/campaigns", false, map[string]endpoint{"GET": func(w http.ResponseWriter, r *http.Request) error {
		c, err := service.PublicCampaigns(r.Context())
		if err != nil {
			return err
		}
		return respond(w, 200, map[string]any{"items": c})
	}})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		a.writeError(w, &services.Error{Status: 404, Message: "Rota de API não encontrada."})
	})
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		a.writeError(w, &services.Error{Status: 404, Message: "Rota de API não encontrada."})
	})
	mux.HandleFunc("/", a.static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api") {
			w.Header().Set("Cache-Control", "no-store")
		}
		defer func() {
			if recover() != nil {
				options.Logger.Print("erro interno tratado")
				a.writeError(w, errors.New("panic"))
			}
		}()
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			if !a.sameOrigin(r) {
				a.writeError(w, &services.Error{Status: 403, Message: "Origem não permitida. Recarregue a página pela origem da aplicação."})
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func current(r *http.Request) models.User { return r.Context().Value(userKey{}).(models.User) }
func respond(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}
func (a *API) writeError(w http.ResponseWriter, err error) {
	status := 500
	message := "Não foi possível concluir a operação. Tente novamente."
	var typed *services.Error
	if errors.As(err, &typed) {
		status = typed.Status
		message = typed.Message
	} else {
		a.Options.Logger.Print("operação interna falhou")
	}
	_ = respond(w, status, map[string]string{"error": message})
}
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	mediatype, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediatype != "application/json" {
		return &services.Error{Status: 400, Message: "Envie Content-Type application/json."}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	data, err := io.ReadAll(r.Body)
	trimmed := strings.TrimSpace(string(data))
	if err != nil || trimmed == "" || trimmed[0] != '{' {
		return services.Invalid("Envie um objeto JSON de até 32 KiB.")
	}
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err = dec.Decode(dst); err != nil {
		return services.Invalid("JSON inválido, campo desconhecido ou valor fora do limite.")
	}
	if err = dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return services.Invalid("Envie somente um objeto JSON.")
	}
	return nil
}
func empty(w http.ResponseWriter, r *http.Request) error {
	var body struct{}
	return decode(w, r, &body)
}
func id(r *http.Request) (int64, error) {
	n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || n <= 0 {
		return 0, services.Invalid("Identificador inválido.")
	}
	return n, nil
}
func (a *API) sameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "null" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
		return false
	}
	expected := a.Options.Origin
	if expected == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		expected = scheme + "://" + r.Host
	}
	return origin == expected
}
func (a *API) setCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.Options.SecureCookie || r.TLS != nil, Expires: expires, MaxAge: int(a.Service.SessionTTL.Seconds())})
}
func (a *API) login(w http.ResponseWriter, r *http.Request) error {
	if !a.limit(w, r) {
		return &services.Error{Status: 429, Message: "Muitas tentativas. Aguarde 15 minutos."}
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	cookie, _ := r.Cookie(CookieName)
	u, token, expires, err := a.Service.Login(r.Context(), input.Username, input.Password)
	if err != nil {
		return err
	}
	if cookie != nil {
		if err = a.Service.Logout(r.Context(), cookie.Value); err != nil {
			return err
		}
	}
	a.setCookie(w, r, token, expires)
	return respond(w, 200, map[string]any{"user": u})
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) error {
	if err := empty(w, r); err != nil {
		return err
	}
	c, _ := r.Cookie(CookieName)
	if err := a.Service.Logout(r.Context(), c.Value); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(1, 0), HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: a.Options.SecureCookie || r.TLS != nil})
	return respond(w, 200, map[string]bool{"ok": true})
}

type attempt struct {
	Count int
	Until time.Time
}
type loginLimiter struct {
	mu      sync.Mutex
	entries map[string]attempt
}

func (a *API) limit(w http.ResponseWriter, r *http.Request) bool {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	now := a.Service.Now()
	l := a.limiter
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, v := range l.entries {
		if !now.Before(v.Until) {
			delete(l.entries, k)
		}
	}
	v := l.entries[ip]
	if v.Until.IsZero() {
		if len(l.entries) >= 10000 {
			w.Header().Set("Retry-After", "900")
			return false
		}
		v.Until = now.Add(15 * time.Minute)
	}
	v.Count++
	l.entries[ip] = v
	if v.Count > 20 {
		w.Header().Set("Retry-After", fmt.Sprint(int(v.Until.Sub(now).Seconds())+1))
		return false
	}
	return true
}

func (a *API) static(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		a.writeError(w, &services.Error{Status: 405, Message: "Método não permitido."})
		return
	}
	clean := path.Clean("/" + r.URL.Path)
	for _, segment := range strings.Split(clean, "/") {
		if strings.HasPrefix(segment, ".") {
			http.NotFound(w, r)
			return
		}
	}
	if a.Options.Frontend == "" {
		http.Error(w, "Frontend Angular ainda não configurado; API disponível em /api/health.", 503)
		return
	}
	ext := strings.ToLower(path.Ext(clean))
	allowed := map[string]bool{".pdf": true, ".html": true, ".js": true, ".css": true, ".svg": true, ".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".avif": true, ".ico": true, ".woff": true, ".woff2": true, ".ttf": true, ".otf": true, ".webmanifest": true}
	if ext != "" && !allowed[ext] {
		http.NotFound(w, r)
		return
	}
	root, err := filepath.Abs(a.Options.Frontend)
	if err != nil {
		http.Error(w, "Frontend indisponível.", 503)
		return
	}
	rel := strings.TrimPrefix(clean, "/")
	target := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Stat(target)
	if err == nil && fi.Mode().IsRegular() && ext != "" {
		real, e := filepath.EvalSymlinks(target)
		if e != nil || !strings.HasPrefix(real, root+string(os.PathSeparator)) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, target)
		return
	}
	// Missing asset paths are 404, never the SPA. Only extensionless routes fall back.
	if path.Ext(clean) != "" {
		http.NotFound(w, r)
		return
	}
	index := filepath.Join(root, "index.html")
	real, e := filepath.EvalSymlinks(index)
	if e != nil || !strings.HasPrefix(real, root+string(os.PathSeparator)) {
		http.Error(w, "Frontend Angular ainda não compilado. Execute scripts/build.sh; API disponível em /api/health.", 503)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, index)
}
