---
phase: quick-261206-rvp
plan: 01
status: complete
completed: 2026-12-06
commits: [0d49924, 70fce85, 88e2010]
---

# Quick 261206-rvp: Serverseitige Sessions statt Basic-Auth-Token

Sessions (HttpOnly-Cookie `kita_session`, SameSite=Strict, Path=/api, Secure bei HTTPS) ersetzen das base64-Passwort-Token im localStorage. Basic Auth, Download-Token und Setup-Modus bleiben.

## Commits
- 0d49924 Migration v13 (sessions, nur SHA-256-Hash) + store/sessions.go + Tests
- 70fce85 Middleware (Cookie vor Basic), Login/Logout/Status/Setup/Passwort/Restore, Reset-Seite mit CSP-Hash + Tests
- 88e2010 Frontend: kein Token mehr, `auth_token` wird gelöscht, loggedIn aus /auth/status

## Verifikation
- `go vet ./...` sauber; `go test ./... -count=1` grün (handlers, middleware, store, transit)
- `npm run build` grün; grep ohne setToken/clearToken/btoa/Authorization; `auth_token` nur als removeItem
- `frontend/dist/` ist gitignored, nichts committet

## Deviations
Keine inhaltlichen. Hinweis: `gofmt -l` meldet bereits vorher unformatierte Dateien (u.a. backup.go), nicht angefasst.
