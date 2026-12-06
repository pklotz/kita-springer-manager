package middleware

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/pak/kita-springer-manager/internal/audit"
	"github.com/pak/kita-springer-manager/internal/store"
)

// SessionCookieName is the name of the HttpOnly session cookie.
const SessionCookieName = "kita_session"

func sessionCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookieName,
		Value:    value,
		Path:     "/api",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   IsHTTPS(r),
		MaxAge:   maxAge,
	}
}

// SetSessionCookie issues the session cookie for the given raw token.
func SetSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, sessionCookie(r, token, int(store.SessionAbsoluteTimeout.Seconds())))
}

// ClearSessionCookie expires the session cookie in the browser.
func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, sessionCookie(r, "", -1))
}

// IsAuthenticated reports whether the request carries a valid session cookie.
// HTTP Basic Auth is deliberately NOT accepted: it would bypass session
// expiry and server-side logout (ASVS V7).
func IsAuthenticated(conn *sql.DB, r *http.Request) bool {
	if c, err := r.Cookie(SessionCookieName); err == nil && c.Value != "" {
		ok, err := store.ValidateSession(conn, c.Value, time.Now())
		if err != nil {
			audit.L().Warn("auth.session.validate", "err", err.Error())
		} else if ok {
			return true
		}
	}
	return false
}
