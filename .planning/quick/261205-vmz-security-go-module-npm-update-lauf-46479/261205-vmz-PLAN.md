---
phase: quick-261205-vmz
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - go.mod
  - go.sum
  - frontend/package-lock.json
autonomous: true
requirements: [SEC-QUICK-261205]

must_haves:
  truths:
    - "excelize v2.11.1, golang.org/x/net v0.63.0, golang.org/x/crypto v0.60.0, go-chi/chi/v5 v5.5.0"
    - "`go build ./...`, `make test` und `make govulncheck` laufen grün"
    - "`npm update` im Frontend ohne Major-Updates; `npm audit --omit=dev --audit-level=high` grün; `npm run build` grün"
    - "`make grype` meldet nichts mehr ab High"
    - "Kein Push"
---

# Quick 261205-vmz: Security-Findings aus Lauf 46479428773 beheben

Ausgangslage: Security-Workflow (Lauf 46479428773, Commit b84d4a5) rot in allen drei Jobs.

## Task 1: Go-Module anheben
- files: go.mod, go.sum
- action: `go get github.com/xuri/excelize/v2@v2.11.1 golang.org/x/net@v0.63.0 golang.org/x/crypto@v0.60.0 github.com/go-chi/chi/v5@v5.5.0 && go mod tidy`
- verify: `go build ./...`, `make test`, `make govulncheck`
- done: Commit `Security: Go-Module aktualisiert (excelize, x/net, x/crypto, chi)`

## Task 2: Frontend-Abhängigkeiten im bestehenden Range aktualisieren
- files: frontend/package-lock.json
- action: `cd frontend && npm update`
- verify: `npm audit --omit=dev --audit-level=high`, `npm run build`, `npm audit` (Rest dokumentieren)
- done: Commit `Security: npm update im Frontend`

## Task 3: Abschlussprüfung
- verify: `make grype` (SBOM-Scan), Vergleich mit Ausgangs-Report; Ergebnis in SUMMARY
