---
phase: 03-auswertung-charts-tabelle-export
plan: 02
subsystem: ui
tags: [vue3, tailwind, chart, reports, css-svg-free]

# Dependency graph
requires:
  - phase: 03-auswertung-charts-tabelle-export (Plan 01)
    provides: "utils/reportAggregate.js (aggregateReport), composables/useChartTooltip.js (Hover/Tap-Tooltip-State + Rand-Clamping)"
provides:
  - "ReportsChartKita.vue: horizontales Einsätze-pro-Kita-Balkenchart in Trägerfarbe mit Detail-Tooltip (CHART-01, CHART-02, CHART-05)"
  - "Nachgezogener CHART-01-Wortlaut in REQUIREMENTS.md (D-02)"
  - "Nachgezogenes Phase-3-Erfolgskriterium #1 in ROADMAP.md (D-02)"
affects: [03-06-integration]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Horizontale Balkenliste (statt WorktimeChart.vue's vertikale Tagesbalken) — Balkenbreite in % relativ zu maxCount, Farbe aus providerColor"
    - "Tooltip-Vertikalposition pro Zeile berechnet (getBoundingClientRect je aktiver Zeile), Horizontalposition über gemeinsames useChartTooltip/clampTooltipLeft-Composable aus Plan 01"

key-files:
  created:
    - frontend/src/components/ReportsChartKita.vue
  modified:
    - .planning/REQUIREMENTS.md
    - .planning/ROADMAP.md

key-decisions:
  - "Flattening von providers[].kitas zu einer trägerübergreifenden Liste erfolgt in der Komponente selbst (nicht in aggregateReport), weil nur dieses Chart eine trägerübergreifende Kita-Sicht braucht — Tabelle (Plan 04) und CSV (Plan 05) bleiben bei der Träger→Kita-Verschachtelung von aggregateReport"
  - "Tooltip-Vertikalposition (oberhalb der aktiven Zeile) ist eine notwendige Ergänzung zum reinen Horizontal-Clamp aus useChartTooltip, da die Zeilen (anders als WorktimeChart.vue's gleich hohe Tagesspalten) untereinander gestapelt sind — Composable liefert bewusst nur Indizes/Horizontal-Clamp, Vertikalposition bleibt Chart-spezifisch (dokumentiert im Composable selbst)"

patterns-established:
  - "Trägerübergreifende Flatten-und-Sortier-Idiom für Balkencharts, die eine reine Rangfolge (nicht Träger→Kita-Hierarchie) zeigen sollen"

requirements-completed: [CHART-01, CHART-02, CHART-05]

duration: ~15min
completed: 2026-07-17
---

# Phase 3 Plan 02: Kita-Balkenchart (Einsätze) Summary

**Horizontales Einsätze-pro-Kita-Balkenchart in Trägerfarbe mit Hover/Tap-Tooltip; REQUIREMENTS.md CHART-01 und ROADMAP.md Phase-3-Erfolgskriterium #1 auf dieselbe (umgedrehte) visuelle Kodierung nachgezogen.**

## Performance

- **Duration:** ~15 min
- **Completed:** 2026-07-17
- **Tasks:** 2/2 completed
- **Files modified:** 3 (1 created, 2 doc-edits)

## Accomplishments
- `ReportsChartKita.vue` liefert eine absteigend nach Einsätzen sortierte horizontale Balkenliste je Kita (Balkenlänge = Einsätze, Stunden als Text), Balkenfarbe aus der Trägerfarbe (`providerColor`), mit Hover/Tap-Tooltip (Kita, Träger + Farbpunkt, Einsätze, Stunden) und Rand-Clamping über das gemeinsame `useChartTooltip`-Composable aus Plan 01.
- `REQUIREMENTS.md` (CHART-01) und `ROADMAP.md` (Phase-3-Erfolgskriterium #1) beschreiben jetzt dieselbe visuelle Kodierung wie der Code — Balken = Einsätze, Stunden = Text (D-02) — statt des ursprünglichen "Stunden als Balken"-Wortlauts.

## Task Commits

1. **Task 1: ReportsChartKita.vue anlegen (CHART-01, CHART-02, CHART-05)** - `4587cea` (feat)
2. **Task 2: CHART-01 (REQUIREMENTS.md) und Phase-3-Erfolgskriterium #1 (ROADMAP.md) nachziehen (D-02)** - `b3a5c6d` (docs)

**Plan metadata:** (this commit, added after SUMMARY.md)

## Files Created/Modified
- `frontend/src/components/ReportsChartKita.vue` - Neue Chart-Komponente: flattet `aggregateReport(items)`-Ergebnis trägerübergreifend, sortiert absteigend nach Einsätzen (Tie-Break: Stunden, dann `localeCompare`), rendert horizontale Balken in Trägerfarbe mit Inline-Label und Detail-Tooltip
- `.planning/REQUIREMENTS.md` - CHART-01-Wortlaut nachgezogen (Einsätze als Balken, Stunden als Text, Verweis auf D-02)
- `.planning/ROADMAP.md` - Phase-3-Erfolgskriterium #1 nachgezogen (gleicher Wortlaut-Dreh); Progress-Tabelle unverändert (Orchestrator-Zuständigkeit)

## Decisions Made
- Träger-Zuordnung pro Zeile kommt ausschliesslich aus dem `aggregateReport`-Ergebnis (`pg.providerName`, `k.providerColor`), nie aus `a.provider_id` direkt — hält die Threat-Model-Vorgabe T-03-03 (keine ungeprüften Rohwerte in `:style`) und CALC-04 (Träger-Fallback über `effectiveProvider`) automatisch ein, weil `aggregateReport` diese Auflösung bereits in Plan 01 vorgenommen hat.
- Tooltip-Vertikalposition wird zusätzlich zur horizontalen Clamp-Logik aus `useChartTooltip` pro aktiver Zeile berechnet (nicht Teil des Composables) — notwendig, weil die Zeilen hier (anders als `WorktimeChart.vue`'s Tagesspalten) untereinander statt nebeneinander liegen; das Composable selbst bleibt bewusst chart-strukturunabhängig (siehe Kommentar in `useChartTooltip.js`).
- `kitas`/`providers`-Props analog `WorktimeChart.vue` deklariert, aber in dieser Komponente nicht ausgewertet, da `aggregateReport` die Träger-/Kita-Auflösung bereits über die angereicherten `items` erhält — konsistent mit der Plan-Vorgabe ("analog WorktimeChart"), ohne totes Aggregations-Duplikat einzuführen.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
`node_modules` existierte im frisch ausgecheckten Worktree nicht (nicht versioniert). `npm ci` gegen die vorhandene `package-lock.json` ausgeführt, um `npm run build` gemäss Verify-Schritt lauffähig zu machen — kein neues Paket hinzugefügt, nur bestehende Dependencies aus dem Lockfile installiert. Zusätzlich zur Build-Verifikation wurde die SFC über `@vue/compiler-sfc` (script + template) kompiliert, um sicherzustellen, dass die Komponente auch dann syntaktisch korrekt ist, wenn sie (vor Plan 06) noch nirgends importiert wird und `vite build` sie deshalb nicht transformiert.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
`ReportsChartKita.vue` steht als eigenständige, ungebundene Komponente bereit (Props: `items`, `kitas`, `providers`). Die Einbindung in `ReportsView.vue` (Mounten nur bei `considered.length > 0`, Positionierung gemäss D-05-Reihenfolge: Träger-Balken → Kita-Chart → Verlauf → Tabelle) ist laut ROADMAP.md explizit Plan 03-06 vorbehalten und wurde hier bewusst nicht vorgezogen. Keine Blocker für 03-03 (Träger-100%-Balken + Verlaufs-Chart), da beide Pläne unabhängig auf demselben `aggregateReport`/`useChartTooltip`-Fundament aus Plan 01 aufsetzen.

---
*Phase: 03-auswertung-charts-tabelle-export*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/components/ReportsChartKita.vue
- FOUND: .planning/phases/03-auswertung-charts-tabelle-export/03-02-SUMMARY.md
- FOUND: 4587cea (Task 1 commit)
- FOUND: b3a5c6d (Task 2 commit)
- FOUND: a7dd1a7 (SUMMARY commit)
