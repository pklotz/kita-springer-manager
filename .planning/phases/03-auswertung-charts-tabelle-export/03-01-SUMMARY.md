---
phase: 03-auswertung-charts-tabelle-export
plan: 01
subsystem: ui
tags: [vue3, frontend-aggregation, composable, reports]

# Dependency graph
requires:
  - phase: 02-auswertung-grundlage-navigation-filter
    provides: "assignmentHours(a), effectiveProvider(a, kitas, providers), ReportsView.vue considered/consideredAll computeds mit angehängtem provider/kita/hours"
provides:
  - "hasActual verlangt Start UND Ende in assignmentHours (D-09/WR-03-Korrektur)"
  - "aggregateReport(considered) → { providers, totals } — geteilte Träger→Kita-Aggregation inkl. Plan/Ist"
  - "useChartTooltip(containerRef) + clampTooltipLeft(rawCenterLeft, containerWidth) — Hover/Tap-State + Rand-Clamping (D-06/D-07)"
affects: [03-02, 03-03, 03-04, 03-05, "reports-charts", "reports-tabelle", "csv-export"]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Pure-function aggregation module (kein DOM/Vue) für Tabelle + CSV mit garantiert identischen Zahlen"
    - "Composable useChartTooltip.js als geteilte Hover/Tap/Clamp-Mechanik für alle Chart-Komponenten (neues Verzeichnis frontend/src/composables/)"

key-files:
  created:
    - frontend/src/utils/reportAggregate.js
    - frontend/src/composables/useChartTooltip.js
  modified:
    - frontend/src/utils/hours.js

key-decisions:
  - "hasActual verlangt jetzt Start UND Ende (Und- statt Oder-Verknüpfung) — behebt WR-03, verhindert erfundene -100%-Abweichung in TAB-04"
  - "reportAggregate.js exportiert genau eine Funktion und bleibt DOM-/Vue-frei, damit Tabelle (Plan 04) und CSV (Plan 05) garantiert dieselben Zahlen liefern (D-13)"
  - "clampTooltipLeft zusätzlich in den Rückgabewert von useChartTooltip aufgenommen (nicht nur als separater Named Export), damit Chart-Komponenten sie ohne Zweit-Import direkt destrukturieren können"

patterns-established:
  - "Composables-Verzeichnis frontend/src/composables/ neu angelegt — erster Composable des Projekts"
  - "Plan/Ist-Berechnung (booked-only Filter, gross-minus-required-break-Formel) einmal in reportAggregate.js implementiert statt pro Verbraucher dupliziert"

requirements-completed: [CHART-05, TAB-04]

# Metrics
duration: 3min
completed: 2026-07-17
---

# Phase 3 Plan 01: Wave-1 Shared Contracts Summary

**Drei geteilte Wave-1-Kontrakte: hasActual-Korrektur in hours.js (D-09/WR-03), Träger→Kita-Aggregation reportAggregate.js (D-13) und Tooltip-Composable useChartTooltip.js (D-06/D-07) — alle drei DOM-/UI-frei und von Plan 02–05 direkt importierbar.**

## Performance

- **Duration:** 3 min (Task-Commits 20:14:20–20:16:46 UTC+2)
- **Started:** 2026-07-17T20:13:48+02:00 (Worktree-Setup)
- **Completed:** 2026-07-17T20:16:46+02:00
- **Tasks:** 3/3 completed
- **Files modified:** 3 (1 modified, 2 created)

## Accomplishments
- `hours.js`: `hasActual` verlangt jetzt Start UND Ende — ein halb gebuchter Einsatz zählt als geschätzt statt als "gebucht mit 0 Minuten" (behebt WR-03 aus 02-REVIEW.md)
- `reportAggregate.js`: eine reine Funktion `aggregateReport(considered)` liefert die zweistufige Träger→Kita-Struktur inkl. `sharePercent`, `avgMin` und booked-only Plan/Ist-Vergleich (`hasComparison`, `planMin`, `istMin`, `deviationMin`) auf beiden Ebenen
- `useChartTooltip.js`: neues Composables-Verzeichnis mit Hover/Tap-State-Maschine (`hoveredIdx`/`stickyIdx`/`activeIdx`, Click-away-Dismiss) und der Clamp-Hilfe `clampTooltipLeft` für das D-07-Rand-Clamping

## Task Commits

Each task was committed atomically:

1. **Task 1: hasActual verschärfen (D-09 / WR-03)** - `a073e77` (fix)
2. **Task 2: Geteilte Aggregation reportAggregate.js anlegen** - `d06b2c9` (feat)
3. **Task 3: Tooltip-Composable useChartTooltip.js anlegen (D-06/D-07)** - `6fa9dee` (feat)

**Plan metadata:** committed separately after this summary (worktree mode — orchestrator finalizes shared metadata)

## Files Created/Modified
- `frontend/src/utils/hours.js` - `hasActual`-Bedingung von Oder auf Und geändert (eine Zeile + präzisierter Kommentar)
- `frontend/src/utils/reportAggregate.js` - neu: `aggregateReport(considered)` → `{ providers, totals }`, importiert `diffMinutes`/`requiredBreakMinutes` aus `./time`
- `frontend/src/composables/useChartTooltip.js` - neu: `useChartTooltip(containerRef)` + `clampTooltipLeft(rawCenterLeft, containerWidth)`

## Decisions Made
- `clampTooltipLeft` sowohl als eigenständiger Named Export als auch im Rückgabeobjekt von `useChartTooltip` bereitgestellt — Plan-Acceptance-Criteria verlangten beides ("Rückgabe enthält … clampTooltipLeft" UND "Exportiere zusätzlich die Clamp-Hilfe"); die Funktionsdeklaration wird per JS-Hoisting sicher referenziert, keine Laufzeitabhängigkeit von der Deklarationsreihenfolge im Modul.
- Sonst keine Abweichungen vom im Plan spezifizierten Aggregations-/Composable-Verhalten.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `npm ci` im Worktree ausgeführt, um Build-Verifikation zu ermöglichen**
- **Found during:** Task 2 (Build-Verify-Schritt `cd frontend && npm run build`)
- **Issue:** Git-Worktrees teilen `node_modules` nicht mit dem Hauptrepo; das Verzeichnis fehlte komplett im Worktree, `vite` war dadurch nicht auffindbar (`sh: vite: command not found`)
- **Fix:** `npm ci` im Worktree-`frontend/`-Verzeichnis ausgeführt — installiert exakt die im vorhandenen `package-lock.json` gepinnten Versionen, keine neue/andere Abhängigkeit hinzugefügt (kein Package-Legitimacy-Gate nötig, da kein neuer Paketname)
- **Files modified:** keine Tracked-Files (node_modules ist per `.gitignore` ausgeschlossen, `package-lock.json` unverändert)
- **Verification:** `npm run build` läuft danach fehlerfrei durch (Vite-Build + PWA-Precache), `git status --short` zeigt keine neuen Tracked-Änderungen durch den Install
- **Committed in:** N/A (kein Commit nötig — node_modules bleibt gitignored, package-lock.json unverändert)

---

**Total deviations:** 1 auto-fixed (1 blocking — Umgebungssetup, kein Code-Fix)
**Impact on plan:** Kein Einfluss auf den Plan-Scope; reine Wiederherstellung der reproduzierbaren Build-Umgebung im frisch erstellten Worktree.

## Issues Encountered
- Git-Worktree-spezifisches Fehlen von `node_modules` (siehe Deviation oben) — behoben, kein Blocker für nachfolgende Tasks.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- `aggregateReport`, `useChartTooltip`/`clampTooltipLeft` und das korrigierte `assignmentHours` stehen als stabile Importe für Plan 02 (ReportsChartKita/Provider), Plan 03 (ReportsChartTrend), Plan 04 (ReportsTable) und Plan 05 (CSV-Export) bereit — keine dieser Downstream-Pläne muss die drei Dateien aus diesem Plan erneut anfassen.
- Kein Blocker. Build ist grün (`cd frontend && npm run build` erfolgreich).

---
*Phase: 03-auswertung-charts-tabelle-export*
*Completed: 2026-07-17*

## Self-Check: PASSED

All created files and commit hashes verified present:
- FOUND: frontend/src/utils/hours.js
- FOUND: frontend/src/utils/reportAggregate.js
- FOUND: frontend/src/composables/useChartTooltip.js
- FOUND: .planning/phases/03-auswertung-charts-tabelle-export/03-01-SUMMARY.md
- FOUND: a073e77, d06b2c9, 6fa9dee, b6ce655
