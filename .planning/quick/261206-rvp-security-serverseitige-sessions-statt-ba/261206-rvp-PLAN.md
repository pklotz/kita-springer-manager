---
phase: quick-261206-rvp
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/db/db.go
  - internal/store/sessions.go
  - internal/store/sessions_test.go
  - internal/api/middleware/auth.go
  - internal/api/middleware/session.go
  - internal/api/middleware/security.go
  - internal/api/middleware/auth_test.go
  - internal/api/handlers/auth.go
  - internal/api/handlers/auth_test.go
  - internal/api/handlers/backup.go
  - internal/api/router.go
  - frontend/src/api/index.js
  - frontend/src/main.js
  - frontend/src/views/LoginView.vue
  - frontend/src/views/SetupView.vue
  - frontend/src/views/SettingsView.vue
autonomous: true
requirements: [QUICK-261206-rvp]

must_haves:
  truths:
    - "Nach dem Login liegt kein Passwort und kein Basic-Token mehr in localStorage; ein alter 'auth_token' wird beim Start gelöscht"
    - "Login setzt das HttpOnly-Cookie kita_session (SameSite=Strict, Path=/api, Secure bei HTTPS); folgende /api-Requests sind damit authentifiziert"
    - "Eine Session läuft nach 8h Inaktivität bzw. 30 Tagen absolut ab und liefert dann 401"
    - "Logout löscht die Session serverseitig; das alte Cookie wird danach abgelehnt"
    - "Passwortwechsel invalidiert alle Sessions; der aufrufende Nutzer erhält eine neue Session und bleibt eingeloggt"
    - "DB-Restore löscht alle Sessions in der wiederhergestellten DB"
    - "Basic Auth (externe Clients) und Download-Token (?token=) funktionieren weiter; Setup-Modus bleibt offen, nach Setup ist der Nutzer eingeloggt"
    - "/api/auth/reset funktioniert trotz CSP script-src 'self' (Inline-Script per sha256-Hash erlaubt)"
  artifacts:
    - path: "internal/store/sessions.go"
      provides: "Session-CRUD, Ablaufprüfung, Cleanup (nur SHA-256-Hash gespeichert)"
      exports: ["CreateSession", "ValidateSession", "DeleteSession", "DeleteAllSessions", "PurgeExpiredSessions", "SessionIdleTimeout", "SessionAbsoluteTimeout"]
    - path: "internal/api/middleware/session.go"
      provides: "Cookie-Helfer + IsAuthenticated"
      exports: ["SessionCookieName", "SetSessionCookie", "ClearSessionCookie", "IsHTTPS", "IsAuthenticated"]
    - path: "internal/db/db.go"
      provides: "Migration v13 sessions-Tabelle"
      contains: "CREATE TABLE IF NOT EXISTS sessions"
  key_links:
    - from: "internal/api/middleware/auth.go"
      to: "store.ValidateSession"
      via: "Cookie kita_session vor Basic-Auth-Fallback"
      pattern: "ValidateSession"
    - from: "internal/api/handlers/auth.go"
      to: "store.DeleteAllSessions"
      via: "ChangePassword"
      pattern: "DeleteAllSessions"
    - from: "frontend/src/main.js"
      to: "/api/auth/status authenticated"
      via: "loggedIn.value = !!status.authenticated"
      pattern: "authenticated"
---

<objective>
Basic-Auth-Credential-Token im localStorage durch serverseitige Sessions mit HttpOnly-Cookie ersetzen (OWASP ASVS V7). Basic Auth bleibt als Fallback für externe Clients, Download-Token und Setup-Modus bleiben erhalten. Nebenbei wird die durch CSP blockierte Reset-Seite repariert.

Purpose: Das Klartext-äquivalente Passwort (base64) ist per XSS aus localStorage auslesbar und nie widerrufbar. Sessions sind HttpOnly, ablaufend und serverseitig invalidierbar.
Output: Migration v13, store/sessions.go, Login/Logout-Endpoints, Session-Middleware, Frontend ohne Token-Speicherung, Go-Tests.
</objective>

<execution_context>
@$HOME/.claude/get-shit-done/workflows/execute-plan.md
@$HOME/.claude/get-shit-done/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@CLAUDE.md
@internal/api/middleware/auth.go
@internal/api/handlers/auth.go
@internal/store/auth.go

<interfaces>
Bestehend (unverändert nutzen):

internal/store/auth.go:
  func IsAuthConfigured(db *sql.DB) (bool, error)
  func GetAuthUsername(db *sql.DB) (string, error)
  func SetAuthCredentials(db *sql.DB, username, password string) error   // ErrPasswordTooShort
  func VerifyAuth(db *sql.DB, username, password string) bool
  func VerifyDownloadToken(db *sql.DB, supplied string) bool
  (newDownloadToken nutzt crypto/rand + hex — gleiches Muster für Session-Token)

internal/db: func Open(path string) (*sql.DB, error) (führt Migrationen aus); func NewHolder(path string) (*Holder, error); (h *Holder) DB() *sql.DB. Migrationen = Slice `migrations [][]string` in db.go, aktuell 12 Einträge (v12 = actual_break_minutes). Neuer Eintrag v13 wird angehängt. db importiert store NICHT → store-Tests dürfen internal/db importieren.

internal/api/middleware/security.go: func isHTTPS(r *http.Request) bool (r.TLS != nil || X-Forwarded-Proto=https). SecurityHeaders setzt CSP global für ALLE Responses inkl. /api/auth/reset → Inline-Script der Reset-Seite wird aktuell blockiert.

internal/api/handlers/handler.go: type Handler{holder *db.Holder; transit *transit.Client}; func New(holder, tc) *Handler; h.db(); h.holderRef(); writeJSON(w,status,v); writeError(w,status,msg) (loggt WARN); serverError(w,err); decodeJSON(r,v) (DisallowUnknownFields).

internal/api/router.go: r.Use(apimw.BasicAuth(holder)) nach CORS; /api/auth/* Routen: GET status, GET reset, POST setup, POST logout, PUT password, GET/POST download-token.

middleware importiert db + store + audit; handlers importiert middleware bisher nicht — handlers darf apimw importieren (kein Zyklus).

Frontend frontend/src/api/index.js: TOKEN_KEY='auth_token', loggedIn=ref(!!localStorage...), setToken/clearToken, authApi{status,setup,login(password),changePassword,logout,getDownloadToken,regenerateDownloadToken}, blobDownload via axios (funktioniert mit Cookies unverändert). vite.config.js Proxy '/api' → http://localhost:9092 (Cookies host-gebunden ohne Port → funktionieren in `make dev` ohne Änderung; Secure wird über HTTP nicht gesetzt).
</interfaces>
</context>

<tasks>

<task type="auto" tdd="true">
  <name>Task 1: Migration v13 + store/sessions.go + Store-Tests</name>
  <files>internal/db/db.go, internal/store/sessions.go, internal/store/sessions_test.go</files>
  <behavior>
    - CreateSession liefert 64-Hex-Rohtoken; in der Tabelle steht nur sha256-hex(token), nie der Rohtoken
    - ValidateSession(token, now) true für frische Session; false für unbekannten/leeren Token
    - Idle: last_seen älter als 8h → false und Zeile gelöscht
    - Absolut: created_at älter als 30 Tage → false und Zeile gelöscht, auch wenn last_seen frisch
    - last_seen wird nur aktualisiert, wenn älter als 1 Minute (Throttle)
    - DeleteSession entfernt genau diese Session; DeleteAllSessions leert die Tabelle
    - PurgeExpiredSessions löscht nur abgelaufene Zeilen und gibt Anzahl zurück
  </behavior>
  <action>
In internal/db/db.go einen Migrationseintrag v13 anhängen (Kommentar "v13: server-side sessions (token_hash = SHA-256 hex, never the raw token)"): CREATE TABLE IF NOT EXISTS sessions (token_hash TEXT PRIMARY KEY, created_at INTEGER NOT NULL, last_seen INTEGER NOT NULL) — Zeitstempel als Unix-Sekunden (Claude's Discretion: INTEGER statt RFC3339 für einfache Vergleiche). Zusätzlich CREATE INDEX IF NOT EXISTS idx_sessions_last_seen ON sessions(last_seen).

Neue Datei internal/store/sessions.go (plain functions, kein Receiver, Fehler mit fmt.Errorf("...: %w") gewrappt):
- Exportierte Konstanten SessionIdleTimeout = 8*time.Hour, SessionAbsoluteTimeout = 30*24*time.Hour; unexportiert sessionTouchInterval = time.Minute.
- hashSessionToken(raw string) string: hex(sha256(raw)).
- CreateSession(db *sql.DB, now time.Time) (string, error): 32 Byte crypto/rand → hex Rohtoken; INSERT token_hash, created_at=now.Unix(), last_seen=now.Unix(); gibt Rohtoken zurück.
- ValidateSession(db *sql.DB, raw string, now time.Time) (bool, error): leerer raw → false,nil. SELECT created_at,last_seen WHERE token_hash=?; ErrNoRows → false,nil. Abgelaufen (now-last_seen > Idle oder now-created_at > Absolute) → DELETE der Zeile, false,nil. Sonst wenn now-last_seen > sessionTouchInterval → UPDATE last_seen. true,nil. Lookup erfolgt über den Hash als PK (Hash-Vergleich in SQL ist unkritisch, da Angreifer den Hash nicht kontrolliert).
- DeleteSession(db, raw string) error (leerer raw → nil), DeleteAllSessions(db) error, PurgeExpiredSessions(db, now time.Time) (int64, error) mit WHERE last_seen < now-idle OR created_at < now-absolute.

Neue Datei internal/store/sessions_test.go (package store): Helper openTestDB(t) via db.Open(filepath.Join(t.TempDir(),"test.db")) mit t.Cleanup(Close). Tests für alle Behavior-Punkte; Raw-Token-Check per SELECT COUNT(*) WHERE token_hash=raw == 0; Throttle prüfen durch Validate bei now+30s (last_seen unverändert) und now+2min (last_seen aktualisiert). Erst Tests schreiben (RED), dann Implementierung (GREEN).
  </action>
  <verify>
    <automated>cd /Users/pak/Projects/kita-springer-manager && go test ./internal/store/ -run Session -count=1 && go vet ./internal/store/ ./internal/db/</automated>
  </verify>
  <done>Migration v13 vorhanden, alle Session-Store-Tests grün, kein Rohtoken in der DB.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Session-Middleware, Login/Logout/Status/Setup/Passwort/Restore + Reset-CSP + Tests</name>
  <files>internal/api/middleware/session.go, internal/api/middleware/auth.go, internal/api/middleware/security.go, internal/api/middleware/auth_test.go, internal/api/handlers/auth.go, internal/api/handlers/auth_test.go, internal/api/handlers/backup.go, internal/api/router.go</files>
  <behavior>
    - Middleware: gültiges Cookie → 200; unbekanntes Cookie ohne Basic → 401; abgelaufene Session (via store.CreateSession mit now-9h) → 401 und Zeile gelöscht; Basic Auth weiterhin akzeptiert; Download-Token-Bypass und Setup-Modus unverändert; nicht-/api-Pfade öffentlich
    - POST /api/auth/login: korrekte Daten → 200 {status:ok} + Set-Cookie kita_session mit HttpOnly, SameSite=Strict, Path=/api (Secure nur bei X-Forwarded-Proto=https); falsches Passwort → 401 deutsche Meldung, kein Cookie; unbekanntes JSON-Feld → 400
    - Logout: Session-Zeile gelöscht, Cookie mit Max-Age<0 gelöscht, Cache-Control no-store; altes Cookie danach 401
    - ChangePassword: alle bestehenden Sessions ungültig; Response setzt neues gültiges Cookie
    - GET /api/auth/status liefert authenticated:true mit gültigem Cookie oder Basic, sonst false
    - SetupAuth setzt bei Erfolg ein Session-Cookie
  </behavior>
  <action>
Neue Datei internal/api/middleware/session.go:
- const SessionCookieName = "kita_session".
- IsHTTPS(r) exportieren: isHTTPS in security.go zu IsHTTPS umbenennen (einzige Definition, Aufrufer in SecurityHeaders anpassen).
- SetSessionCookie(w, r, token string): http.SetCookie mit Name, Value, Path "/api", HttpOnly true, SameSite http.SameSiteStrictMode, Secure IsHTTPS(r), MaxAge int(store.SessionAbsoluteTimeout.Seconds()).
- ClearSessionCookie(w, r): gleiche Attribute, Value "", MaxAge -1.
- IsAuthenticated(conn *sql.DB, r *http.Request) bool: Cookie vorhanden und store.ValidateSession(conn, value, time.Now()) true → true (DB-Fehler → false, via audit.L().Warn loggen); sonst r.BasicAuth() + store.VerifyAuth.

internal/api/middleware/auth.go: publicAPIPaths um "/api/auth/login" ergänzen. Nach dem Setup-Modus-Check und vor dem Download-Token-Bypass: Cookie-Prüfung. Reihenfolge: öffentlich → Setup-Modus → Session-Cookie → Download-Token → Basic Auth → 401 "Unauthorized". Am einfachsten: Download-Token-Bypass bleibt, danach `if IsAuthenticated(conn, r)` → next, sonst 401. Funktionsname BasicAuth beibehalten (kein Router-Churn), Doc-Kommentar aktualisieren (Session-Cookie primär, Basic Auth als Fallback für externe Clients).

internal/api/handlers/auth.go (handlers importiert apimw "github.com/pak/kita-springer-manager/internal/api/middleware"):
- Paket-Variable loginFailureDelay = 500*time.Millisecond (Tests setzen sie auf 0); keine Rate-Limiting-Infrastruktur vorhanden, daher konstante Verzögerung bei Fehlschlag.
- Helper issueSession(w, r) error: store.CreateSession(h.db(), time.Now()) → apimw.SetSessionCookie.
- Login (POST /api/auth/login): body {username,password} via decodeJSON (400 "Ungültige Anfrage"). Nicht konfiguriert → 409 "Noch nicht eingerichtet". Leerer username → store.GetAuthUsername (Frontend sendet nur das Passwort, Single-User). Opportunistisch store.PurgeExpiredSessions (Fehler nur loggen). VerifyAuth false → audit.L().Warn("auth.login.failed", "remote", r.RemoteAddr), time.Sleep(loginFailureDelay), writeError 401 "Benutzername oder Passwort falsch". Erfolg → issueSession, audit.L().Info("auth.login.success", "remote", r.RemoteAddr), Cache-Control no-store, 200 {status:ok}.
- Logout: Cookie lesen → store.DeleteSession (Fehler loggen), apimw.ClearSessionCookie, audit.L().Info("auth.logout"), Cache-Control no-store, 200. Kommentar aktualisieren.
- GetAuthStatus: zusätzlich "authenticated": configured && apimw.IsAuthenticated(h.db(), r).
- SetupAuth: nach erfolgreichem SetAuthCredentials → store.DeleteAllSessions (Altlasten) + issueSession, damit der Nutzer nach dem Setup eingeloggt ist.
- ChangePassword: nach erfolgreichem SetAuthCredentials → store.DeleteAllSessions, dann issueSession (Nutzer bleibt eingeloggt; gewählte Option laut Aufgabe Punkt 5), audit.L().Info("auth.password.changed"). Kommentare "Basic Auth" → "Session oder Basic Auth".
- ResetApp (CSP-Fix): SecurityHeaders setzt CSP vor dem Handler, daher blockiert script-src 'self' das Inline-Script. Script-Inhalt (Text zwischen script-Tags, exakt) in eine Paket-Konstante resetScript auslagern, das HTML per Konkatenation zusammensetzen; Hash einmalig als Paket-Variable berechnen: "sha256-" + base64.StdEncoding(sha256(resetScript)). Im Handler w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src '<hash>'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'") — überschreibt die globale CSP nur für diese Response. Clear-Site-Data um "cookies" erweitern (`"cache", "cookies", "storage"`), damit auch die Session im Escape-Hatch verschwindet.

internal/api/handlers/backup.go RestoreBackup: nach dem Passwort-Wipe zusätzlich store.DeleteAllSessions(h.db()) (Backups können sessions-Zeilen enthalten; Fehler via audit.L().Error loggen) und apimw.ClearSessionCookie(w, r).

internal/api/router.go: r.Post("/auth/login", h.Login) ergänzen. CORS AllowedHeaders behält Authorization (Basic-Fallback).

Tests (httptest, DB via db.NewHolder(filepath.Join(t.TempDir(),"t.db")), Passwort via store.SetAuthCredentials):
- internal/api/middleware/auth_test.go: BasicAuth(holder) um einen 200-Handler wickeln, Fälle aus <behavior> (Cookie gültig/unbekannt/abgelaufen, Basic, Setup-Modus offen, Download-Token für GET /api/calendar.ics).
- internal/api/handlers/auth_test.go: api.NewRouter ist wegen assets fs.FS umständlich → stattdessen chi-Router lokal mit apimw.BasicAuth + den Auth-Routen aufbauen, handlers.New(holder, nil); loginFailureDelay = 0 im Test (package handlers intern testen). Fälle: Login ok/falsch/unbekanntes Feld, Cookie-Attribute prüfen (HttpOnly, SameSite Strict, Path /api, Secure bei X-Forwarded-Proto=https), Logout invalidiert, ChangePassword invalidiert alte Cookies + liefert neues gültiges, Status authenticated true/false, Reset-Response-CSP enthält den sha256-Hash und kein 'self' in script-src.
  </action>
  <verify>
    <automated>cd /Users/pak/Projects/kita-springer-manager && go test ./... -count=1 && go vet ./...</automated>
  </verify>
  <done>Alle Go-Tests grün, go vet sauber; Login/Logout/Status/Passwort/Restore/Setup arbeiten mit Sessions; Reset-Seite hat eigene CSP mit Script-Hash.</done>
</task>

<task type="auto">
  <name>Task 3: Frontend auf Cookie-Sessions umstellen</name>
  <files>frontend/src/api/index.js, frontend/src/main.js, frontend/src/views/LoginView.vue, frontend/src/views/SetupView.vue, frontend/src/views/SettingsView.vue</files>
  <action>
frontend/src/api/index.js: TOKEN_KEY, restoredToken, setToken, clearToken und jeden Authorization-Header entfernen. Neuer Kopfkommentar: Auth läuft über HttpOnly-Session-Cookie kita_session, das der Browser same-origin automatisch mitsendet; JS sieht keine Credentials. Direkt auf Modulebene localStorage.removeItem('auth_token') ausführen (Legacy-Credential purgen, try/catch). `export const loggedIn = ref(false)` — wird in main.js aus /auth/status gesetzt. 401-Interceptor: statt clearToken() nur loggedIn.value = false (Toast-Logik "Sitzung abgelaufen" beibehalten, /auth/-Calls weiter ausgenommen). authApi:
- setup(password): POST /auth/setup (Server setzt Cookie), loggedIn.value = true.
- login(password): POST /auth/login mit { password } (username optional, Server nutzt den konfigurierten); bei 401 throw new Error('Falsches Passwort'); bei Erfolg loggedIn.value = true.
- changePassword: nur PUT /auth/password (Server stellt neues Cookie aus) — kein setToken mehr.
- logout: POST /auth/logout (Fehler ignorieren), loggedIn.value = false, window.location.replace('/').
Kommentare bei blobDownload ("JS-managed Authorization header") und backupApi ("clear the local token") an Cookies anpassen; blobDownload-Logik bleibt (axios sendet Cookies mit).

frontend/src/main.js bootstrap: loggedIn zusätzlich zu authApi importieren; nach authApi.status() `loggedIn.value = !!status.authenticated` setzen, bevor die App gemountet wird. Bei Fehler im catch loggedIn false lassen (LoginView erscheint).

Kommentare anpassen: LoginView.vue ("setToken flips..." → "authApi.login setzt loggedIn"), SetupView.vue ("the browser will prompt" → Server hat Session-Cookie gesetzt, Reload landet eingeloggt in der App), SettingsView.vue Restore-Kommentar ("cached token" → Server hat Passwort und alle Sessions gelöscht).

Abschliessend grep sicherstellen, dass keine Referenzen auf auth_token ausser dem removeItem, Authorization, setToken, clearToken oder btoa in frontend/src verbleiben. vite.config.js bleibt unverändert (Proxy same-host, Cookie Path=/api passt).
  </action>
  <verify>
    <automated>cd /Users/pak/Projects/kita-springer-manager/frontend && npm run build && test "$(grep -rnE "setToken|clearToken|btoa\(|Authorization" src | wc -l | tr -d ' ')" = "0" && test "$(grep -rn "auth_token" src | grep -v removeItem | wc -l | tr -d ' ')" = "0"</automated>
  </verify>
  <done>Frontend baut; keine Credential-Speicherung mehr; loggedIn kommt aus /api/auth/status.authenticated; Login/Setup/Passwortwechsel/Logout arbeiten über Cookies.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| Browser → /api | Cookie/Basic-Credentials und JSON-Bodies sind untrusted |
| Externer Client → /api/calendar.ics, /api/worktime/export | Download-Token per Query |
| Backup-Datei → Holder.Swap | Hochgeladene DB kann sessions-Zeilen enthalten |

## STRIDE Threat Register

| Threat ID | Category | Component | Disposition | Mitigation Plan |
|-----------|----------|-----------|-------------|-----------------|
| T-rvp-01 | Information Disclosure | localStorage auth_token | mitigate | Token-Speicherung entfernt, Legacy-Wert beim Start gelöscht, Cookie HttpOnly |
| T-rvp-02 | Spoofing | sessions-Tabelle / DB-Backup-Leak | mitigate | Nur SHA-256-Hash gespeichert; Restore löscht alle Sessions |
| T-rvp-03 | Tampering (CSRF) | Cookie-authentifizierte POST/PUT/DELETE | mitigate | SameSite=Strict, Path=/api; CORS-Whitelist unverändert |
| T-rvp-04 | Elevation | Session-Lebensdauer | mitigate | Idle 8h, absolut 30 Tage, Logout + Passwortwechsel invalidieren serverseitig |
| T-rvp-05 | Spoofing (Brute Force) | POST /api/auth/login | mitigate | bcrypt + 500 ms Verzögerung bei Fehlschlag + Audit-Log auth.login.failed |
| T-rvp-06 | Information Disclosure | Cookie über HTTP | mitigate | Secure bei TLS oder X-Forwarded-Proto=https (IsHTTPS wie HSTS) |
| T-rvp-07 | Tampering | /api/auth/reset Inline-Script | mitigate | Per-Response-CSP mit sha256-Hash statt 'unsafe-inline' |
| T-rvp-08 | Denial of Service | GET /api/auth/reset (öffentlich, löscht Cookies) | accept | Nur Abmeldung des eigenen Browsers, Single-User, bestehendes Verhalten |
</threat_model>

<verification>
- go test ./... -count=1 und go vet ./... grün
- cd frontend && npm run build grün
- Manuell optional (make dev): Login → DevTools zeigt kita_session HttpOnly, localStorage ohne auth_token; Logout → 401 auf /api/settings
</verification>

<success_criteria>
- Keine Credentials mehr im Browser-Storage; Auth über HttpOnly-Session-Cookie
- Sessions laufen ab (8h idle / 30d absolut), werden bei Logout, Passwortwechsel und Restore invalidiert, abgelaufene beim Login aufgeräumt
- Basic-Auth-Fallback, Download-Token und Setup-Modus funktionieren weiter
- Reset-Seite läuft unter CSP
- Commit-Stil: "Security: serverseitige Sessions statt Basic-Auth-Token im localStorage"
</success_criteria>

<output>
Create `.planning/quick/261206-rvp-security-serverseitige-sessions-statt-ba/261206-rvp-SUMMARY.md` when done
</output>
