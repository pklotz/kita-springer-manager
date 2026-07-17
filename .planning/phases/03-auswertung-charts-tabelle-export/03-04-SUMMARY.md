---
phase: 03-auswertung-charts-tabelle-export
plan: 04
subsystem: ui
tags: [vue, tailwind, table, reports, plan-ist-vergleich]

# Dependency graph
requires:
  - phase: 03-01
    provides: "utils/reportAggregate.js (aggregateReport), utils/hours.js hasActual-Fix, utils/time.js Helfer"
provides:
  - "ReportsTable.vue: zweistufige Träger→Kita-Tabelle mit Plan/Ist-Vergleich (booked-only), Multi-Open-Disclosure, zwei Renderings"
affects: [03-06-reports-view-assembly]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "reactive({}) keyed by id für Multi-Open-Disclosure (kein single active-index-Ref) — Muster aus ProvidersView.vue"
    - "0-sichere Stundenformatierung (formatHoursSafe) statt formatHours direkt, da formatHours(0) === ''"
    - "Zwei-Rendering-Split (sm:hidden Karten / hidden sm:table Tabelle) mit template v-for/v-if statt v-for+v-if auf demselben Element"

key-files:
  created: [frontend/src/components/ReportsTable.vue]
  modified: []

key-decisions:
  - "Vorzeichen (+/−) und Prozent explizit im Abweichungstext gesetzt, Farbe (red-600/emerald-600) nur als Verstärkung — Aussage trägt auch ohne Farbe (D-12)"
  - "Kita-Zeilen teilen sich die Anteil-Spaltenposition mit Ø Stunden/Einsatz statt einer eigenen Spalte — folgt UI-SPEC-Vorgabe wörtlich"
  - "Kita-Trs im Desktop-Rendering über <template v-for><template v-if> statt v-for+v-if auf derselben <tr>, um Vue-3-Kompilerwarnung zu vermeiden"

patterns-established:
  - "hoursCell(minutes, hasComparison) als zentrale Helper-Funktion für alle Plan/Ist-Zellen — '–' bei fehlendem Vergleich, sonst 0-sicherer Wert"

requirements-completed: [TAB-02, TAB-03, TAB-04, TAB-05]

# Metrics
duration: 6min
completed: 2026-07-17
---

# Phase 3 Plan 04: Träger→Kita-Tabelle mit Plan/Ist-Vergleich Summary

**Zweistufige `ReportsTable.vue`: Träger-Übersichtszeilen mit Multi-Open-Disclosure zu Kita-Details, Plan/Ist-Abweichung ausschliesslich aus gebuchten Einsätzen (Stunden + Prozent, farbcodiert), gerendert als Handy-Karten und Desktop-Tabelle ohne Horizontal-Scroll.**

## Performance

- **Duration:** 6 min
- **Started:** 2026-07-17T20:19:20+02:00 (Basis-Commit vor Plan-Start)
- **Completed:** 2026-07-17T20:25:31+02:00
- **Tasks:** 2/2
- **Files modified:** 1 (neu)

## Accomplishments
- `ReportsTable.vue` liest ausschliesslich `aggregateReport(items)` als Datenbasis — keine eigene Re-Aggregation, Zahlen sind per Konstruktion identisch mit dem künftigen CSV-Export (D-13)
- Multi-Open-Disclosure (`reactive({})` keyed by `providerId`) erlaubt mehrere gleichzeitig offene Trägerzeilen (D-10), initial alles zu
- Plan/Ist-Vergleich zeigt `'–'` statt erfundener Abweichung, wenn eine Gruppe keine gebuchten Einsätze hat (D-08); Abweichungstext trägt explizites Vorzeichen + Prozent, Farbe nur als Verstärkung (D-12)
- Zwei vollständige Renderings (Handy-Karten `sm:hidden`, Desktop-Tabelle `hidden sm:table`) mit identischen Spalten, kein `overflow-x`, Kita-Einrückung am Handy über Padding/Border statt Tabellen-Indent (D-11)
- Ein einziger Grand-Total-Footer (`report.totals`) über alle sichtbaren Träger

## Task Commits

Each task was committed atomically:

1. **Task 1: Aggregation, Plan/Ist-Vergleich und Disclosure-State (TAB-02, TAB-03, TAB-04)** - `4c782a2` (feat)
2. **Task 2: Zwei Renderings — Handy-Karten und Desktop-Tabelle (TAB-05, D-11)** - `faf6248` (feat)

_Kein separater Plan-Metadaten-Commit — Worktree-Ausführung; STATE.md/ROADMAP.md werden vom Orchestrator nach Wave-Abschluss aktualisiert._

## Files Created/Modified
- `frontend/src/components/ReportsTable.vue` (181 Zeilen) - Zweistufige Träger→Kita-Tabelle: `<script setup>` mit `report`/`expandedProviders`/`toggleProvider`/`hoursCell`/`deviationText`/`deviationClass`; Template mit Handy-Karten- und Desktop-Tabellen-Rendering, Grand-Total-Footer, Copywriting-Caption

## Decisions Made
- 0-sichere Stundenformatierung als eigene `formatHoursSafe`-Funktion (Fallback `'0'` vor Delegation an `formatHours`) statt eines `|| 0`-Patches direkt am Aufrufer — vermeidet Wiederholung über sechs Aufrufstellen (Plan-Vorschlag war eine von mehreren möglichen Varianten, beide gleichwertig; diese wurde gewählt, weil sie an einer Stelle steht)
- Kita-`<tr>`-Zeilen im Desktop-Rendering über `<template v-for><template v-if>...</template></template>` statt `v-for` + `v-if` auf derselben `<tr>` — Vue 3 kompiliert Letzteres zwar, aber mit impliziter Priorität, die der Compiler explizit als zu vermeidendes Muster warnt; die Plan-Skizze zeigte nur die Kurzform, die saubere Trennung war notwendig für ein wartbares Template ohne Compiler-Warnung

## Deviations from Plan

None - plan executed exactly as written. Die 0-sichere Formatierung und die `<template v-for>`/`<template v-if>`-Struktur sind Implementierungsdetails innerhalb der vom Plan vorgegebenen Freiheit ("Anzeige-Helfer ... z.B. ... oder formatHours mit `|| 0`-Fallback"), keine Abweichung von den Akzeptanzkriterien.

## Issues Encountered
None.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- `ReportsTable.vue` ist eigenständig lauffähig (Props `items`/`kitas`/`providers`) und bereit, in Plan 03-06 zusammen mit den Charts und dem CSV-Export in `ReportsView.vue` eingebunden zu werden — Einbindung selbst ist nicht Teil dieses Plans (`files_modified` beschränkt auf `ReportsTable.vue`)
- Keine Blocker. `cd frontend && npm run build` ist grün; alle Grep-Verifikationen aus dem Plan bestanden

---
*Phase: 03-auswertung-charts-tabelle-export*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/components/ReportsTable.vue
- FOUND: 4c782a2 (Task 1 commit)
- FOUND: faf6248 (Task 2 commit)
- FOUND: 1488e9d (this SUMMARY commit)
