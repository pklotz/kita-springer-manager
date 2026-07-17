---
phase: 02-auswertung-grundlage-navigation-filter
plan: 01
subsystem: ui
tags: [vue, frontend-utils, esbuild-harness, pure-functions]

# Dependency graph
requires: []
provides:
  - "frontend/src/utils/provider.js — effectiveProvider(a, kitas, providers) als reine, Vue-freie Funktion"
  - "frontend/src/utils/hours.js — assignmentHours(a) -> { minutes, source } als dünner Wrapper über time.js"
  - "WorktimeView.vue konsumiert effectiveProvider per Import statt Inline-Definition (Verhalten unverändert)"
affects: [02-02, 02-03, 02-04, ReportsView.vue]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Vue-freie Utility-Module unter frontend/src/utils/ mit genau einem Named Export im export-function-Stil von time.js"
    - "Node/esbuild-Harness als ausführbarer Verifikationsschritt für Frontend-Utils ohne Test-Framework"

key-files:
  created:
    - frontend/src/utils/provider.js
    - frontend/src/utils/hours.js
  modified:
    - frontend/src/views/WorktimeView.vue

key-decisions:
  - "effectiveProvider unverändert extrahiert (leerer String als Zwischenwert, null als Rückgabe) — keine Verhaltensänderung beim Herauslösen aus WorktimeView.vue"
  - "hours.js importiert Arithmetik ausschliesslich aus time.js (netWorkMinutes, diffMinutes, requiredBreakMinutes) statt neue Berechnung zu schreiben"
  - "hours.js löst den Träger nicht selbst auf (kein Import von provider.js) — a.provider muss vom Aufrufer bereits der effektive Träger sein"

patterns-established:
  - "Frontend-Utils ohne Test-Framework werden mit esbuild --bundle --format=esm gebündelt und per node --input-type=module gegen inline Assertions geprüft"

requirements-completed: [CALC-01, CALC-02, CALC-04]

# Metrics
duration: 6min
completed: 2026-07-17
---

# Phase 2 Plan 1: Auswertung-Grundlage (provider.js, hours.js) Summary

**Zwei Vue-freie Utility-Module extrahiert/neu gebaut: `effectiveProvider` (Träger-Fallback über Kita) aus `WorktimeView.vue` gelöst, `assignmentHours` liefert Ist-Netto oder Plan-minus-Pflichtpause mit Herkunfts-Flag — beide durch ausführbare Node/esbuild-Assertions für CALC-01/02/04 belegt.**

## Performance

- **Duration:** ~6 min
- **Started:** 2026-07-17T07:20:00Z (approx.)
- **Completed:** 2026-07-17T07:26:09Z
- **Tasks:** 2/2
- **Files modified:** 3 (2 created, 1 modified)

## Accomplishments
- `frontend/src/utils/provider.js` — `effectiveProvider(a, kitas, providers)` extrahiert aus `WorktimeView.vue`, identisches Fallback-Verhalten (eigener `provider_id` → Kita-Fallback → `null`), 5/5 Node-Assertions grün (`PROVIDER_OK`)
- `frontend/src/utils/hours.js` — `assignmentHours(a)` liefert `{ minutes, source }`: `booked` bei vorhandenen Ist-Zeiten (netto), `estimated` als Plan-minus-Pflichtpause-Fallback, 8/8 Node-Assertions grün (`HOURS_OK`), inkl. 510/booked, 510/estimated, 495 mit Träger-Minimum, 240 ohne Pflichtpause, Halbbuchung → 0, leere Zeiten → 0
- `WorktimeView.vue` refaktoriert auf den Import statt Inline-Definition — Build grün, exakt eine Aufrufstelle umgestellt, `git diff --stat` zeigt nur Import-Zeile + entfernte Definition + Aufrufstelle (2 insertions, 13 deletions)

## Task Commits

Each task was committed atomically:

1. **Task 1: effectiveProvider nach utils/provider.js extrahieren** - `4c074c5` (feat)
2. **Task 2: utils/hours.js — Stunden pro Einsatz mit Herkunfts-Flag** - `261b35f` (feat)

**Plan metadata:** committed together with this SUMMARY.md (worktree mode — orchestrator merges after wave completion)

## Files Created/Modified
- `frontend/src/utils/provider.js` - `effectiveProvider(a, kitas, providers)`, reine Funktion, kein Vue-Import
- `frontend/src/utils/hours.js` - `assignmentHours(a)` → `{ minutes, source }`, dünner Wrapper über `time.js`
- `frontend/src/views/WorktimeView.vue` - Inline-`effectiveProvider` entfernt, Import ergänzt, einzige Aufrufstelle in `recorded` umgestellt

## Decisions Made
- Extraktion 1:1 ohne Verhaltensänderung — `kitas`/`providers` werden als explizite Parameter statt geschlossener Refs übergeben (Aufrufstelle reicht `.value` durch), Fallback-Semantik (leerer String Zwischenwert, `null` Rückgabe) bewusst nicht "verbessert"
- `hours.js` re-exportiert keine der bestehenden `time.js`-Helfer (`formatHours`, `formatHm`, `legalMinBreakMinutes`, `breakMinutes`) — bleiben ausschliesslich in `time.js`
- `hours.js` importiert `utils/provider` (bzw. die dortige Auflösung) nicht selbst — die Trägeranreicherung ist Aufgabe des Aufrufers (kommt in Plan 04 für `ReportsView.vue`)

## Deviations from Plan

None — plan executed exactly as written. Zwei Nebenpunkte, beide innerhalb der Deviation-Regeln (Rule 3, blockierend, kein neues Paket):

**1. [Rule 3 - Blocking] `npm ci` im Frontend-Verzeichnis vor dem esbuild-Harness ausgeführt**
- **Found during:** Task 1 (erster `esbuild`-Aufruf)
- **Issue:** `node_modules/` existierte im frischen Worktree nicht — `./node_modules/.bin/esbuild` fehlte, blockierte den geplanten Verifikationsschritt
- **Fix:** `npm ci` (nicht `npm install`) gegen das bestehende `package-lock.json` ausgeführt — installiert exakt die gelockten Versionen, keine neue Dependency, kein Paket-Legitimitäts-Check nötig (T-02-SC im Threat Model: "installiert KEIN Paket")
- **Files modified:** keine (nur `node_modules/`, gitignored)
- **Verification:** `git diff --exit-code frontend/package.json` und `frontend/package-lock.json` unverändert (0 exit code)
- **Committed in:** n/a (node_modules ist gitignored, kein Commit nötig)

**2. [Rule 1 - Bug] Doc-Kommentar in `hours.js` umformuliert, um `grep -q "utils/provider"`-Check nicht versehentlich zu triggern**
- **Found during:** Task 2 (zweiter automatisierter Verify-Schritt)
- **Issue:** Erster Entwurf des Doc-Kommentars enthielt wörtlich den String `utils/provider` ("does not import utils/provider") — der Acceptance-Check `! grep -q "utils/provider" src/utils/hours.js` schlug fehl, obwohl kein tatsächlicher Import vorhanden war (reiner Kommentartext löste den Grep aus)
- **Fix:** Kommentar umformuliert auf "does not import that module" ohne den literalen Pfad-String
- **Files modified:** frontend/src/utils/hours.js
- **Verification:** Beide automatisierten Verify-Schritte aus Task 2 grün (`HOURS_OK` + Grep-Check)
- **Committed in:** `261b35f` (Task 2 commit, vor dem Commit korrigiert)

---

**Total deviations:** 2 auto-fixed (1 blocking/npm-ci, 1 bug/comment-wording)
**Impact on plan:** Beide notwendig, um die geplanten Verify-Schritte überhaupt ausführen zu können bzw. bestehen zu lassen. Kein Scope Creep, keine neue Dependency, keine Verhaltensänderung.

## Issues Encountered
None beyond the deviations documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- `effectiveProvider` und `assignmentHours` stehen als reine, getestete Bausteine für `ReportsView.vue` (Plan 03/04) bereit
- `WorktimeView.vue` verhält sich identisch zu vorher (Build grün, Verhalten unverändert) — keine Regression für bestehende Nutzung
- Keine Blocker für die nächsten Pläne dieser Phase

---
*Phase: 02-auswertung-grundlage-navigation-filter*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/utils/provider.js
- FOUND: frontend/src/utils/hours.js
- FOUND: .planning/phases/02-auswertung-grundlage-navigation-filter/02-01-SUMMARY.md
- FOUND: 4c074c5 (feat(02-01): effectiveProvider nach utils/provider.js extrahieren)
- FOUND: 261b35f (feat(02-01): utils/hours.js — Stunden pro Einsatz mit Herkunfts-Flag)
- FOUND: c352611 (docs(02-01): complete Auswertung-Grundlage plan)
