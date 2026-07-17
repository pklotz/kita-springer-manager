---
phase: 02-auswertung-grundlage-navigation-filter
plan: 02
subsystem: ui
tags: [vue, vue-router, lucide-vue-next, frontend]

# Dependency graph
requires:
  - phase: 02-auswertung-grundlage-navigation-filter (plan 01)
    provides: Phase-Kontext, UI-Design-Contract (02-UI-SPEC.md), Pattern-Map (02-PATTERNS.md)
provides:
  - "Route /reports (lazy) in frontend/src/router/index.js"
  - "View-Shell frontend/src/views/ReportsView.vue mit Header (Zurück-Pfeil, Titel Auswertung)"
  - "Nav-Button 'Auswertung' neben 'Historie' im Kalender-Header (CalendarView.vue)"
affects: [02-03-filterleiste, 02-04-kennzahlen-leerzustand, 02-05-abnahme]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "View-Header-Muster (Zurück-Pfeil + Titel) 1:1 aus HistoryView.vue übernommen"
    - "Nav-Entry-Muster (RouterLink, neutral gestylt) 1:1 aus dem /history-Link übernommen"

key-files:
  created: [frontend/src/views/ReportsView.vue]
  modified: [frontend/src/router/index.js, frontend/src/views/CalendarView.vue]

key-decisions:
  - "ReportsView.vue enthält in diesem Plan ausschliesslich Header + Platzhalter-Kommentare — keine Refs, kein onMounted, kein API-Import (Filterleiste und Kennzahlen sind Plan 03/04)"
  - "npm ci ausgeführt, um node_modules im frisch ausgecheckten Worktree wiederherzustellen (keine neue Dependency — package-lock.json unverändert, Rule-3-Ausschluss betrifft nur neue Paketinstallationen)"

patterns-established:
  - "Auswertung-Shell folgt exakt dem HistoryView.vue-Header-Pattern für Konsistenz zwischen Ansehen-Views"

requirements-completed: [NAV-01, NAV-02]

# Metrics
duration: 20min
completed: 2026-07-17
---

# Phase 2 Plan 2: Auswertung-Shell, Route & Navigation Summary

**Route `/reports` mit ReportsView-Shell (Header + Zurück-Pfeil) und neutralem Nav-Button "Auswertung" neben "Historie" im Kalender**

## Performance

- **Duration:** ~20 min
- **Completed:** 2026-07-17
- **Tasks:** 2/2 completed
- **Files modified:** 3 (1 created, 2 modified)

## Accomplishments
- `/reports` ist eine auflösende, lazy geladene Route zwischen `/history` und `/worktime`
- `ReportsView.vue` rendert Header exakt nach `HistoryView.vue`-Vorbild (Zurück-Pfeil via `$router.back()`, Titel "Auswertung") — erfüllt NAV-02
- Kalender-Header zeigt neuen "Auswertung"-Button neben "Historie", neutral gestylt (nicht brand-farbig), `BarChart3`-Icon — erfüllt NAV-01

## Task Commits

Each task was committed atomically:

1. **Task 1: ReportsView-Shell anlegen und Route /reports registrieren** - `af5a031` (feat)
2. **Task 2: Nav-Button "Auswertung" im Kalender neben "Historie"** - `e7bc3cb` (feat)

_Note: this is a worktree parallel-execution agent; the orchestrator creates the plan-metadata commit after merge._

## Files Created/Modified
- `frontend/src/views/ReportsView.vue` - Neue View-Shell: Header mit Zurück-Pfeil (`$router.back()`) und Titel "Auswertung"; HTML-Kommentare als Platzhalter für Filterleiste (Plan 03) und Kennzahlen/Leerzustand (Plan 04)
- `frontend/src/router/index.js` - Ein Eintrag `{ path: '/reports', component: () => import('../views/ReportsView.vue') }` zwischen `/history` und `/worktime` eingefügt
- `frontend/src/views/CalendarView.vue` - Neuer `RouterLink to="/reports"` direkt nach dem `/history`-Link, gleiche neutrale Klassen (`bg-gray-100 text-gray-600 ...`), `BarChart3`-Icon; Icon-Import um `BarChart3` erweitert

## Decisions Made
- View-Header 1:1 aus `HistoryView.vue` kopiert (byte-identisch bis auf den Titeltext), wie im Plan vorgeschrieben — keine eigene Interpretation des UI-SPEC-Headers nötig, da UI-SPEC §1 exakt dasselbe Markup vorgibt
- `npm ci` im Worktree ausgeführt, da `node_modules` in frisch erstellten Git-Worktrees nicht vorhanden ist (gitignored) und für `npm run build`-Verifikation benötigt wurde. Dies ist keine neue Paketinstallation — `package-lock.json` ist unverändert, alle Pakete waren bereits deklariert.

## Deviations from Plan

None - plan executed exactly as written. Beide Tasks wurden 1:1 nach Plan-Vorgabe (inkl. exakter Klassen, Icon-Wahl, Einfügeposition) umgesetzt; keine Bugs, keine fehlende Funktionalität, keine blockierenden Probleme, keine architektonischen Änderungen.

## Issues Encountered
`npm run build` schlug initial mit `sh: vite: command not found` fehl, weil der Git-Worktree kein `node_modules`-Verzeichnis enthält (nicht versioniert). Behoben durch `npm ci` (stellt exakt die in `package-lock.json` deklarierten Versionen wieder her, keine neue Dependency) — danach lief der Build grün.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
Die Shell (`ReportsView.vue`), die Route (`/reports`) und der Einstiegspunkt (Nav-Button im Kalender) stehen. Plan 03 (Filterleiste) und Plan 04 (Kennzahlen-Kopfzeile, Leerzustand) können direkt in `ReportsView.vue` an den vorgesehenen Platzhalter-Kommentaren andocken, ohne Header oder Route erneut anzufassen. Kein Blocker.

---
*Phase: 02-auswertung-grundlage-navigation-filter*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/views/ReportsView.vue
- FOUND: .planning/phases/02-auswertung-grundlage-navigation-filter/02-02-SUMMARY.md
- FOUND: `/reports` route entry in frontend/src/router/index.js
- FOUND: `BarChart3` in frontend/src/views/CalendarView.vue
- FOUND: commit af5a031 (Task 1)
- FOUND: commit e7bc3cb (Task 2)
- FOUND: commit f885385 (SUMMARY.md)
