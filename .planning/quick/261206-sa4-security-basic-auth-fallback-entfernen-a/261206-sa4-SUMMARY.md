---
quick_id: 261206-sa4
status: complete
commits: [2d8a677, 42b6263]
---

# 261206-sa4: Basic-Auth-Fallback entfernt

- `RequireAuth`, vorher `BasicAuth`: Die Middleware akzeptiert nur noch das Session-Cookie. Weiterhin offen sind die öffentlichen Pfade, der Setup-Modus und der Download-Token für `calendar.ics` und `worktime/export`.
- `IsAuthenticated` prüft nur noch die Session. Damit liefert auch `/api/auth/status` bei Basic Auth `authenticated=false`.
- access.go protokolliert keinen Basic-Auth-Benutzernamen mehr.
- Test `TestBasicAuthRejectedAndPublic`: Auch korrekte Basic-Auth-Zugangsdaten ergeben 401.
- Kommentare in handlers/auth.go, store/auth.go und db.go angepasst. Nebenbei `gofmt` für handlers/auth.go (eine Leerzeile aus 261206-rvp).
- README und CLAUDE.md beschreiben jetzt Session-Cookies.

Verifiziert: `go vet ./...` und `go test ./internal/...` laufen grün.
Abweichung vom Ablauf: Den Plan hat der Orchestrator selbst geschrieben und direkt umgesetzt, ohne Planner- und Executor-Agenten, weil die Änderung klein und schon vollständig analysiert war.
