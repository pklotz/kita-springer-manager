---
phase: 02-auswertung-grundlage-navigation-filter
plan: 04
subsystem: ui
tags: [vue, aggregation, kpi-tiles, empty-states]

# Dependency graph
requires:
  - phase: 02-auswertung-grundlage-navigation-filter (plan 01)
    provides: "frontend/src/utils/hours.js — assignmentHours(a) -> { minutes, source }"
  - phase: 02-auswertung-grundlage-navigation-filter (plan 03)
    provides: "ReportsView.vue Filterleiste + Daten-Ladelogik (enriched, providerFilter, kitaFilter, fromMonth, toMonth, activePreset, applyPreset, rangeLabel, initialLoading, refetching, providers, kitas)"
provides:
  - "ReportsView.vue Aggregations-Kette: consideredAll/considered (CALC-05-gefiltert, mit assignmentHours angereichert)"
  - "ReportsView.vue Kennzahlen-Kopfzeile: vier grid-cols-4-Kacheln (Total Stunden, Anzahl Einsätze, Ø Stunden/Einsatz, Kitas/Anteil) + Herkunfts-Zeile"
  - "ReportsView.vue zwei Leerzustände (Variante A: kein Filter/keine Daten, Variante B: Filter aktiv/keine Treffer) mit Ausweg-CTA"
affects: [02-05-abnahme]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "assignmentHours(a) genau einmal pro Einsatz in einem .map() berechnet und als a.hours angehängt — alle nachgelagerten Kennzahlen-Computeds lesen nur a.hours.minutes/a.hours.source"
    - "Dreistufiger v-if/v-else-if/v-else-Block (initialLoading-Skeleton / KPI-Card / Leerzustand) als einzige Sichtbarkeits-Weiche unter der Filterleiste"
    - "Zähler/Nenner-Trennung für D-06 (sharePercent): Zähler aus considered (gefiltert), Nenner aus consideredAll (nur zeitraum-, nicht filter-abhängig)"

key-files:
  created: []
  modified:
    - frontend/src/views/ReportsView.vue

key-decisions:
  - "CALC-05-Filter besteht aus exakt zwei Bedingungen (status !== 'free', date <= today) — die Ist-Zeit-Bedingung aus WorktimeView.vue Zeile 119-123 bewusst nicht übernommen, sonst wären CALC-02/CALC-03 tot"
  - "sharePercent gibt den fertig formatierten String inkl. %-Suffix zurück ('18%', '<1%', '0%') statt einer reinen Zahl — hält die Formatierungslogik (kaufmännische Rundung, <1%-Sonderfall) an einer Stelle statt im Template"
  - "filterLabel und resetFilters direkt neben der D-08-Kaskade platziert (nicht im Template inline) — reine Text-Interpolation, kein v-html, für T-02-09"
  - "Empty-State-Block ist v-else des KPI-Card-v-else-if — Precedence-Check (providerFilter || kitaFilter) entscheidet erst INNERHALB dieses Blocks zwischen Variante A/B, nicht über zwei getrennte v-if-Ketten"

requirements-completed: [TAB-01, CALC-03, CALC-05, FILT-06]

# Metrics
duration: ~20min
completed: 2026-07-17
---

# Phase 2 Plan 4: Kennzahlen-Kopfzeile, Herkunfts-Zeile, Leerzustände Summary

**Die vier Kennzahlen-Kacheln (Total Stunden, Anzahl Einsätze, Ø Stunden/Einsatz, Kitas/Anteil), die Herkunfts-Zeile und zwei präzise unterschiedene Leerzustände fertiggestellt — CALC-05 filtert freie Tage und Zukunfts-Einsätze über `<=`, CALC-03 weist geschätzte Einsätze aus, D-06 tauscht die vierte Kachel bei aktivem Kita-Filter komplett gegen einen Anteilswert.**

## Performance

- **Duration:** ~20 min
- **Completed:** 2026-07-17
- **Tasks:** 3/3
- **Files modified:** 1

## Accomplishments

- **Task 1 — Aggregation:** `consideredAll` filtert `enriched` nach CALC-05 mit genau `a.status !== 'free' && a.date <= today` (kein Ist-Zeit-Filter), reichert jeden Einsatz einmalig mit `assignmentHours(a)` als `a.hours` an. `considered` wendet zusätzlich `providerFilter`/`kitaFilter` an. Kennzahlen-Computeds `totalMin`/`totalCount`/`avgMin`/`kitaCount` sowie Herkunft `bookedCount`/`estimatedCount` bauen ausschliesslich auf `considered` auf. `sharePercent` (D-06) verwendet als Nenner explizit `consideredAll` (zeitraum-, nicht filterabhängig) und formatiert kaufmännisch gerundet mit `<1%`/`100%`-Sonderfällen.
- **Task 2 — Kennzahlen-Kacheln:** Vier `grid-cols-4`-Kacheln exakt nach UI-SPEC §4 (mobile/Desktop-Label-Paare, `text-[10px]`/`text-[9px]`-Fit-Werte unverändert übernommen), Kachel 4 tauscht Label+Wert+Quelle vollständig zwischen "Bespielte Kitas" (Default) und "Anteil am Volumen" (bei aktivem Kita-Filter) via `<template v-if>`/`<template v-else>` innerhalb derselben Grid-Zelle — das Grid bleibt in beiden Zuständen vierspaltig. Herkunfts-Zeile nur bei `estimatedCount > 0`, `refetching` dimmt nur diese Card, nie die Filterleiste.
- **Task 3 — Zwei Leerzustände:** Dreistufige `v-if`/`v-else-if`/`v-else`-Weiche (Skeleton / KPI-Card / Leerzustand) ersetzt den Plan-03-Platzhalterkommentar. Innerhalb des Leerzustands entscheidet die Präzedenzregel (`providerFilter || kitaFilter` → immer Variante B) zwischen den beiden Copy-Varianten. `filterLabel` (Computed) löst Träger-/Kita-Namen über die bereits geladenen Listen auf und wird per reiner Text-Interpolation gerendert (kein `v-html`, T-02-09). `resetFilters` setzt ausschliesslich `providerFilter`/`kitaFilter` zurück, Zeitraum/Chip-Zustand bleiben unangetastet. Variante-A-CTA ruft dieselbe `applyPreset('last12')`-Funktion wie die Chips auf.

## Task Commits

Each task was committed atomically:

1. **Task 1: Aggregation — berücksichtigte Einsätze, Summen, Herkunfts-Zählung** - `88f1558` (feat)
2. **Task 2: Kennzahlen-Kacheln und Herkunfts-Zeile** - `994fcf7` (feat)
3. **Task 3: Zwei Leerzustände mit Ausweg** - `711655d` (feat)

_Note: this is a worktree parallel-execution agent; the orchestrator creates the plan-metadata commit after merge, and updates STATE.md/ROADMAP.md/REQUIREMENTS.md centrally._

## Files Created/Modified

- `frontend/src/views/ReportsView.vue` — vollständige Phase-2-Seite: Aggregations-Kette (`consideredAll`/`considered` und alle Kennzahlen-Computeds), vier Kennzahlen-Kacheln mit D-06-Tausch, Herkunfts-Zeile (CALC-03), zwei Leerzustände mit Ausweg (FILT-06)

## Decisions Made

- `sharePercent` liefert bereits den fertig formatierten String inkl. `%`-Suffix (`'18%'`, `'<1%'`, `'0%'`, `'100%'`) statt einer reinen Zahl — hält die gesamte Rundungs-/Sonderfall-Logik in einem Computed statt im Template verteilt.
- `today` wird als einfache `const` (nicht als Computed) berechnet, analog zu `WorktimeView.vue` Zeile 102 — ändert sich während der Lebensdauer der Komponente nicht.
- Der Leerzustand ist bewusst als `v-else` des KPI-Card-`v-else-if` modelliert (nicht als eigene vierte Bedingung in der äusseren Weiche) — die Variante-A/B-Unterscheidung passiert erst innerhalb dieses Blocks, weil beide Varianten denselben Container (`text-center py-12 sm:py-16`, gleiche Dimm-Behandlung) teilen.
- `filterLabel` schliesst den (durch die D-08-Kaskade eigentlich unerreichbaren) Fall "nur Kita ohne Träger" defensiv mit ein, wie im Plan explizit als dritter Fall benannt.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `npm ci` vor den `npm run build`-Verifikationsschritten ausgeführt**
- **Found during:** Task 1 (erster `npm run build`-Aufruf)
- **Issue:** `node_modules/` existierte im Worktree nicht (gitignored) — `vite: command not found`
- **Fix:** `npm ci` gegen das bestehende `package-lock.json` ausgeführt — installiert exakt die gelockten Versionen, keine neue Dependency, kein Paket-Legitimitäts-Check nötig (T-02-SC: "installiert kein Paket")
- **Files modified:** keine (nur `node_modules/`, gitignored)
- **Verification:** `git diff --exit-code package.json` — 0 exit code (unverändert), `npm run build` danach grün
- **Committed in:** n/a (node_modules ist gitignored, kein Commit nötig)

Keine weiteren Abweichungen — die Aggregations-, Kachel- und Leerzustand-Logik wurde exakt wie im Plan spezifiziert umgesetzt, inklusive aller drei bindenden Details aus dem Plan-Fliesstext (`<=` statt `<`, keine Ist-Zeit-Bedingung, `assignmentHours` genau einmal pro Einsatz).

---

**Total deviations:** 1 auto-fixed (blocking/npm-ci, identisch zum bereits in 02-01 und 02-03 dokumentierten Setup-Schritt)
**Impact on plan:** Notwendig, um die geplanten `npm run build`-Verify-Schritte überhaupt ausführen zu können. Kein Scope Creep, keine neue Dependency, keine Verhaltensänderung an der geplanten Funktionalität.

## Issues Encountered

Keine über die oben dokumentierte Abweichung hinaus.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- `ReportsView.vue` liefert nach diesem Plan eine vollständige, korrekte Phase-2-Seite: Filterleiste (Plan 03) + Kennzahlen-Kopfzeile + Herkunfts-Zeile + zwei Leerzustände (dieser Plan).
- Kein Stub-Risiko: alle vier Kacheln lesen echte, aus geladenen Daten berechnete Werte; keine hardcodierten Platzhalter.
- Manuelle 320px-Viewport-Verifikation (D-07) ist laut Plan-Verifikationsabschnitt explizit Plan 05 zugewiesen — hier nicht durchgeführt, kein Blocker, da die exakten Fit-Werte aus UI-SPEC §4 unverändert übernommen wurden.
- Kein Blocker für Plan 05 (Abnahme).

---
*Phase: 02-auswertung-grundlage-navigation-filter*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/views/ReportsView.vue
- FOUND: .planning/phases/02-auswertung-grundlage-navigation-filter/02-04-SUMMARY.md
- FOUND: 88f1558 (feat(02-04): Aggregation — berücksichtigte Einsätze, Summen, Herkunfts-Zählung)
- FOUND: 994fcf7 (feat(02-04): Kennzahlen-Kacheln und Herkunfts-Zeile)
- FOUND: 711655d (feat(02-04): Zwei Leerzustände mit Ausweg)
- FOUND: 5ca733c (docs(02-04): complete Kennzahlen-Kopfzeile, Herkunfts-Zeile, Leerzustände plan)
