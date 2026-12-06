package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	apimw "github.com/pak/kita-springer-manager/internal/api/middleware"
	"github.com/pak/kita-springer-manager/internal/db"
	"github.com/pak/kita-springer-manager/internal/store"
)

func newAuthRouter(t *testing.T) (http.Handler, *db.Holder) {
	t.Helper()
	loginFailureDelay = 0
	holder, err := db.NewHolder(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetAuthCredentials(holder.DB(), "admin", "geheimes-passwort"); err != nil {
		t.Fatal(err)
	}
	h := New(holder, nil)
	r := chi.NewRouter()
	r.Use(apimw.RequireAuth(holder))
	r.Route("/api", func(r chi.Router) {
		r.Get("/auth/status", h.GetAuthStatus)
		r.Get("/auth/reset", h.ResetApp)
		r.Post("/auth/login", h.Login)
		r.Post("/auth/logout", h.Logout)
		r.Put("/auth/password", h.ChangePassword)
		r.Get("/auth/download-token", h.GetDownloadToken)
	})
	return r, holder
}

func call(r http.Handler, method, path, body string, cookie *http.Cookie, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func sessionCookieOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == apimw.SessionCookieName {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func login(t *testing.T, r http.Handler) *http.Cookie {
	rec := call(r, "POST", "/api/auth/login", `{"password":"geheimes-passwort"}`, nil, nil)
	if rec.Code != 200 {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	return sessionCookieOf(t, rec)
}

func TestLoginOKAndCookieAttrs(t *testing.T) {
	r, _ := newAuthRouter(t)
	rec := call(r, "POST", "/api/auth/login", `{"password":"geheimes-passwort"}`, nil, nil)
	if rec.Code != 200 {
		t.Fatalf("code %d", rec.Code)
	}
	c := sessionCookieOf(t, rec)
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/api" || c.Secure {
		t.Fatalf("bad attrs: %+v", c)
	}
	rec = call(r, "POST", "/api/auth/login", `{"password":"geheimes-passwort"}`, nil,
		map[string]string{"X-Forwarded-Proto": "https"})
	if !sessionCookieOf(t, rec).Secure {
		t.Fatal("expected Secure behind https")
	}
	if rec := call(r, "GET", "/api/auth/download-token", "", c, nil); rec.Code != 200 {
		t.Fatalf("cookie auth: %d", rec.Code)
	}
}

func TestLoginFailures(t *testing.T) {
	r, _ := newAuthRouter(t)
	rec := call(r, "POST", "/api/auth/login", `{"password":"falsch"}`, nil, nil)
	if rec.Code != 401 || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("wrong pw: %d cookies=%d", rec.Code, len(rec.Result().Cookies()))
	}
	rec = call(r, "POST", "/api/auth/login", `{"password":"x","foo":1}`, nil, nil)
	if rec.Code != 400 {
		t.Fatalf("unknown field: %d", rec.Code)
	}
}

func TestLogoutInvalidates(t *testing.T) {
	r, _ := newAuthRouter(t)
	c := login(t, r)
	rec := call(r, "POST", "/api/auth/logout", "", c, nil)
	if rec.Code != 200 || sessionCookieOf(t, rec).MaxAge >= 0 {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("no-store missing")
	}
	if rec := call(r, "GET", "/api/auth/download-token", "", c, nil); rec.Code != 401 {
		t.Fatalf("old cookie: %d", rec.Code)
	}
}

func TestChangePasswordInvalidatesOldSessions(t *testing.T) {
	r, _ := newAuthRouter(t)
	old := login(t, r)
	rec := call(r, "PUT", "/api/auth/password",
		`{"old_password":"geheimes-passwort","new_password":"neues-passwort-123"}`, old, nil)
	if rec.Code != 200 {
		t.Fatalf("change: %d %s", rec.Code, rec.Body)
	}
	nc := sessionCookieOf(t, rec)
	if rec := call(r, "GET", "/api/auth/download-token", "", old, nil); rec.Code != 401 {
		t.Fatalf("old session: %d", rec.Code)
	}
	if rec := call(r, "GET", "/api/auth/download-token", "", nc, nil); rec.Code != 200 {
		t.Fatalf("new session: %d", rec.Code)
	}
}

func TestStatusAuthenticated(t *testing.T) {
	r, _ := newAuthRouter(t)
	rec := call(r, "GET", "/api/auth/status", "", nil, nil)
	if !strings.Contains(rec.Body.String(), `"authenticated":false`) {
		t.Fatalf("anon: %s", rec.Body)
	}
	c := login(t, r)
	rec = call(r, "GET", "/api/auth/status", "", c, nil)
	if !strings.Contains(rec.Body.String(), `"authenticated":true`) {
		t.Fatalf("cookie: %s", rec.Body)
	}
}

func TestResetCSP(t *testing.T) {
	r, _ := newAuthRouter(t)
	rec := call(r, "GET", "/api/auth/reset", "", nil, nil)
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'sha256-") || strings.Contains(csp, "'self'") {
		t.Fatalf("csp: %s", csp)
	}
	if !strings.Contains(rec.Header().Get("Clear-Site-Data"), "cookies") {
		t.Fatal("cookies not cleared")
	}
	if !strings.Contains(rec.Body.String(), "<script>\n"+resetScript+"</script>") {
		t.Fatal("script body mismatch")
	}
}
