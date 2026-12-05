---
phase: quick-261205-vmz
plan: 01
status: complete
commits: [755e7e0, 6424191]
---

# Quick 261205-vmz: Security-Findings aus Lauf 46479428773

## Umgesetzt
- **755e7e0** Go-Module: excelize v2.11.1, golang.org/x/net v0.63.0, golang.org/x/crypto v0.60.0, go-chi/chi/v5 v5.5.0 (+ indirekt mscfb, efp, x/sys, x/text)
- **6424191** `npm update` im Frontend (nur package-lock.json; vite 6.4.6, vue 3.5.47, axios 1.22.0, follow-redirects 1.16.3, postcss 8.5.34, source-map-js 1.3.0, fast-uri 3.1.9, serialize-javascript 7.1.5, postcss-selector-parser 6.1.6)

## Prüfungen
| Prüfung | Ergebnis |
|---|---|
| `go build ./...` | ok |
| `go test ./...` | ok (kein `make test`-Target vorhanden) |
| `make govulncheck` mit Go 1.27.4 (= CI) | No vulnerabilities found |
| `make govulncheck` mit lokalem Go 1.27.1 | 12 Stdlib-Findings, Fix in go1.27.2–1.27.4 — nur lokal, CI nutzt 1.27.4 |
| `npm audit --omit=dev --audit-level=high` | ok |
| `npm audit` | 4 moderate (glob/minimatch über workbox-build) — blockiert nicht |
| `npm run build` | ok |
| `npm run lint` | Exit 1 vorher und nachher (vorbestehend, nicht durch Update) |
| `make grype` | Backend: keine Findings; Frontend: lokales Grype 0.111.1 kann CycloneDX 1.7 nicht lesen, DB 8 Wochen alt → lokal nicht aussagekräftig |

## Offen
- glob 11 / minimatch 10 (Moderate, Build-Tooling): erst mit neuem workbox-build lösbar
- Lokales Go auf 1.27.4 und Grype aktualisieren (`brew upgrade grype`)
- `npm run lint` schlägt vorbestehend fehl
