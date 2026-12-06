package middleware

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/pak/kita-springer-manager/internal/db"
	"github.com/pak/kita-springer-manager/internal/store"
)

func newHolder(t *testing.T, withPassword bool) *db.Holder {
	t.Helper()
	h, err := db.NewHolder(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	if withPassword {
		if err := store.SetAuthCredentials(h.DB(), "admin", "geheimes-passwort"); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

func do(t *testing.T, h *db.Holder, method, path string, mod func(*http.Request)) int {
	t.Helper()
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	req := httptest.NewRequest(method, path, nil)
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	BasicAuth(h)(ok).ServeHTTP(rec, req)
	return rec.Code
}

func withCookie(v string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: SessionCookieName, Value: v}) }
}

func TestSessionCookieAuth(t *testing.T) {
	h := newHolder(t, true)
	tok, err := store.CreateSession(h.DB(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c := do(t, h, "GET", "/api/settings", withCookie(tok)); c != 200 {
		t.Fatalf("valid cookie: %d", c)
	}
	if c := do(t, h, "GET", "/api/settings", withCookie("unknown")); c != 401 {
		t.Fatalf("unknown cookie: %d", c)
	}
	if c := do(t, h, "GET", "/api/settings", nil); c != 401 {
		t.Fatalf("no creds: %d", c)
	}
}

func TestExpiredSession(t *testing.T) {
	h := newHolder(t, true)
	tok, _ := store.CreateSession(h.DB(), time.Now().Add(-9*time.Hour))
	if c := do(t, h, "GET", "/api/settings", withCookie(tok)); c != 401 {
		t.Fatalf("expired: %d", c)
	}
	var n int
	h.DB().QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n)
	if n != 0 {
		t.Fatal("expired row not deleted")
	}
}

func TestBasicAuthFallbackAndPublic(t *testing.T) {
	h := newHolder(t, true)
	basic := func(r *http.Request) { r.SetBasicAuth("admin", "geheimes-passwort") }
	if c := do(t, h, "GET", "/api/settings", basic); c != 200 {
		t.Fatalf("basic: %d", c)
	}
	bad := func(r *http.Request) { r.SetBasicAuth("admin", "falsch") }
	if c := do(t, h, "GET", "/api/settings", bad); c != 401 {
		t.Fatalf("bad basic: %d", c)
	}
	if c := do(t, h, "POST", "/api/auth/login", nil); c != 200 {
		t.Fatalf("login public: %d", c)
	}
	if c := do(t, h, "GET", "/index.html", nil); c != 200 {
		t.Fatalf("static public: %d", c)
	}
}

func TestSetupModeOpenAndDownloadToken(t *testing.T) {
	open := newHolder(t, false)
	if c := do(t, open, "GET", "/api/settings", nil); c != 200 {
		t.Fatalf("setup mode: %d", c)
	}
	h := newHolder(t, true)
	tok, err := store.GetDownloadToken(h.DB())
	if err != nil || tok == "" {
		t.Fatalf("token %q %v", tok, err)
	}
	if c := do(t, h, "GET", "/api/calendar.ics?token="+tok, nil); c != 200 {
		t.Fatalf("download token: %d", c)
	}
	if c := do(t, h, "GET", "/api/calendar.ics?token=bad", nil); c != 401 {
		t.Fatalf("bad download token: %d", c)
	}
}
