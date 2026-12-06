package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	apimw "github.com/pak/kita-springer-manager/internal/api/middleware"
	"github.com/pak/kita-springer-manager/internal/audit"
	"github.com/pak/kita-springer-manager/internal/store"
)

// loginFailureDelay slows down password guessing (no rate limiter exists).
// Tests set it to 0.
var loginFailureDelay = 500 * time.Millisecond

// issueSession creates a server-side session and sets the cookie.
func (h *Handler) issueSession(w http.ResponseWriter, r *http.Request) error {
	tok, err := store.CreateSession(h.db(), time.Now())
	if err != nil {
		return err
	}
	apimw.SetSessionCookie(w, r, tok)
	return nil
}

// Login verifies the password and issues a session cookie.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "Ungültige Anfrage")
		return
	}
	configured, err := store.IsAuthConfigured(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}
	if !configured {
		writeError(w, 409, "Noch nicht eingerichtet")
		return
	}
	user := body.Username
	if user == "" {
		if user, err = store.GetAuthUsername(h.db()); err != nil {
			writeError(w, 500, "Server-Fehler")
			return
		}
	}
	if _, err := store.PurgeExpiredSessions(h.db(), time.Now()); err != nil {
		audit.L().Warn("auth.session.purge", "err", err.Error())
	}
	if !store.VerifyAuth(h.db(), user, body.Password) {
		audit.L().Warn("auth.login.failed", "remote", r.RemoteAddr)
		time.Sleep(loginFailureDelay)
		writeError(w, 401, "Benutzername oder Passwort falsch")
		return
	}
	if err := h.issueSession(w, r); err != nil {
		serverError(w, err)
		return
	}
	audit.L().Info("auth.login.success", "remote", r.RemoteAddr)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// GetAuthStatus reports whether a password has been set yet. Used by the
// frontend on bootstrap to decide between the setup screen and the app.
// This endpoint is unauthenticated.
func (h *Handler) GetAuthStatus(w http.ResponseWriter, r *http.Request) {
	configured, err := store.IsAuthConfigured(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}
	username := ""
	if configured {
		if u, err := store.GetAuthUsername(h.db()); err == nil {
			username = u
		}
	}
	writeJSON(w, 200, map[string]any{
		"configured":    configured,
		"username":      username,
		"authenticated": configured && apimw.IsAuthenticated(h.db(), r),
	})
}

// SetupAuth sets the initial credentials. Only callable while no password is
// configured (the auth middleware lets it through in that state). After the
// first successful call, this endpoint requires a session like every other.
func (h *Handler) SetupAuth(w http.ResponseWriter, r *http.Request) {
	configured, err := store.IsAuthConfigured(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}

	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "Ungültige Anfrage")
		return
	}

	// Once configured, this endpoint behaves like ChangePassword and requires
	// the caller to authenticate via session cookie (already enforced by the
	// middleware) and supply the current password as `username` field is
	// ignored.
	if configured {
		writeError(w, 409, "Bereits eingerichtet — bitte Passwort über die Einstellungen ändern")
		return
	}

	if err := store.SetAuthCredentials(h.db(), body.Username, body.Password); err != nil {
		if errors.Is(err, store.ErrPasswordTooShort) {
			writeError(w, 400, err.Error())
			return
		}
		serverError(w, err)
		return
	}
	if err := store.DeleteAllSessions(h.db()); err != nil {
		serverError(w, err)
		return
	}
	if err := h.issueSession(w, r); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// Logout deletes the server-side session and clears the cookie.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(apimw.SessionCookieName); err == nil {
		if err := store.DeleteSession(h.db(), c.Value); err != nil {
			audit.L().Warn("auth.logout.delete", "err", err.Error())
		}
	}
	apimw.ClearSessionCookie(w, r)
	audit.L().Info("auth.logout")
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

const resetHTMLHead = `<!doctype html>
<html lang="de"><head><meta charset="utf-8"><title>App-Reset</title>
<style>body{font-family:system-ui,sans-serif;max-width:480px;margin:4rem auto;padding:0 1rem;color:#374151}
h1{font-size:1.25rem}.ok{color:#059669}</style></head>
<body>
<h1>App-Reset</h1>
<p id="msg">Lösche Cache und Service Worker…</p>
<script>
`

// resetScript is the exact inline script body; its sha256 is whitelisted in
// the per-response CSP of ResetApp.
const resetScript = `(async () => {
  try {
    if ('serviceWorker' in navigator) {
      const regs = await navigator.serviceWorker.getRegistrations()
      await Promise.all(regs.map(r => r.unregister()))
    }
    if (window.caches) {
      const keys = await caches.keys()
      await Promise.all(keys.map(k => caches.delete(k)))
    }
    try { localStorage.clear() } catch {}
    try { sessionStorage.clear() } catch {}
    document.getElementById('msg').innerHTML =
      '<span class="ok">Fertig.</span> Weiterleitung zur App…'
    setTimeout(() => location.replace('/'), 800)
  } catch (e) {
    document.getElementById('msg').textContent =
      'Reset fehlgeschlagen: ' + e + ' — bitte Browser-Daten manuell löschen.'
  }
})()
`

const resetHTMLTail = `</script>
</body></html>`

var resetScriptCSP = func() string {
	sum := sha256.Sum256([]byte(resetScript))
	return "default-src 'none'; style-src 'unsafe-inline'; script-src 'sha256-" +
		base64.StdEncoding.EncodeToString(sum[:]) +
		"'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"
}()

// ResetApp is the manual escape hatch for clients stuck on a stale Service
// Worker / cached bundle. The Clear-Site-Data response header tells modern
// browsers to wipe all caches, all stored data, and unregister all SWs for
// this origin. A small JS payload also runs the unregister manually as a
// fallback for browsers with patchy Clear-Site-Data support (Safari).
//
// No auth required — the whole point is to be reachable when the user is
// unable to even render the login screen because of a stuck SW.
func (h *Handler) ResetApp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Clear-Site-Data", `"cache", "cookies", "storage"`)
	w.Header().Set("Content-Security-Policy", resetScriptCSP)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(resetHTMLHead + resetScript + resetHTMLTail))
}

// GetDownloadToken returns the current ?token=... value for subscription URLs
// (calendar.ics, worktime/export). Used by the Settings UI to render the
// webcal:// link.
func (h *Handler) GetDownloadToken(w http.ResponseWriter, r *http.Request) {
	tok, err := store.GetDownloadToken(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}
	if tok == "" {
		// Should only happen on legacy DBs that pre-date this feature;
		// generate one on demand so the UI always has something to show.
		tok, err = store.RegenerateDownloadToken(h.db())
		if err != nil {
			writeError(w, 500, "Server-Fehler")
			return
		}
	}
	writeJSON(w, 200, map[string]string{"token": tok})
}

// RegenerateDownloadToken rotates the token, invalidating any existing
// subscriptions. Caller is already authenticated via the session middleware.
func (h *Handler) RegenerateDownloadToken(w http.ResponseWriter, r *http.Request) {
	tok, err := store.RegenerateDownloadToken(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}
	writeJSON(w, 200, map[string]string{"token": tok})
}

// ChangePassword updates the password. Caller is already authenticated by the
// middleware (session cookie), but we still require old_password in the body to
// guard against an unattended browser re-using cached credentials.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
		Username    string `json:"username"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, 400, "Ungültige Anfrage")
		return
	}

	user, err := store.GetAuthUsername(h.db())
	if err != nil {
		writeError(w, 500, "Server-Fehler")
		return
	}
	if !store.VerifyAuth(h.db(), user, body.OldPassword) {
		writeError(w, 403, "Aktuelles Passwort falsch")
		return
	}
	if err := store.SetAuthCredentials(h.db(), body.Username, body.NewPassword); err != nil {
		if errors.Is(err, store.ErrPasswordTooShort) {
			writeError(w, 400, err.Error())
			return
		}
		serverError(w, err)
		return
	}
	// Invalidate every session, then keep the caller logged in with a new one.
	if err := store.DeleteAllSessions(h.db()); err != nil {
		serverError(w, err)
		return
	}
	if err := h.issueSession(w, r); err != nil {
		serverError(w, err)
		return
	}
	audit.L().Info("auth.password.changed")
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
