---
phase: 03-auswertung-charts-tabelle-export
plan: 03
subsystem: ui
tags: [vue, tailwind, dayjs, charts, reports]

# Dependency graph
requires:
  - phase: 03-auswertung-charts-tabelle-export (plan 01)
    provides: "aggregateReport() (utils/reportAggregate.js) and useChartTooltip()/clampTooltipLeft() (composables/useChartTooltip.js)"
provides:
  - "ReportsChartProvider.vue — 100%-stacked Träger bar with legend and tooltip (CHART-03)"
  - "ReportsChartTrend.vue — stacked monthly Träger trend with <3-month visibility gate (CHART-04)"
  - "Shared tooltip clamp/highlight idiom (CHART-05) applied to both new charts"
affects: [03-06]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Chart components consume already-filtered/enriched `items` props — no re-fetching or re-filtering inside chart components"
    - "useChartTooltip composable + clampTooltipLeft reused verbatim across chart components for hover/tap/dismiss + edge-clamped tooltip positioning"
    - "Active-element highlighting: opacity-100 on active bar/segment/column, opacity-40 on siblings, transition-opacity duration-150"

key-files:
  created:
    - frontend/src/components/ReportsChartProvider.vue
    - frontend/src/components/ReportsChartTrend.vue
  modified: []

key-decisions:
  - "fmtHours(minutes) = formatHours(minutes) || '0' used in both new components to avoid the documented formatHours(0) === '' pitfall leaking into legend/tooltip text"
  - "ReportsChartTrend.vue bounds its month-bucket loop with a guard counter (240 iterations) as defense-in-depth against malformed fromMonth/toMonth props, without changing the documented >= 2-month gate logic"

requirements-completed: [CHART-03, CHART-04, CHART-05]

# Metrics
duration: ~15min
completed: 2026-07-17
---

# Phase 3 Plan 3: Träger-100%-Balken & Monats-Verlauf Charts Summary

**ReportsChartProvider.vue (100%-stacked Träger bar + legend) and ReportsChartTrend.vue (stacked monthly Träger trend with a <3-month hide gate), both wired to the shared useChartTooltip/clampTooltipLeft mechanics from Plan 01.**

## Performance

- **Duration:** ~15 min
- **Started:** 2026-07-17T18:19:20Z
- **Completed:** 2026-07-17T18:24:44Z
- **Tasks:** 2
- **Files modified:** 2 (both new)

## Accomplishments
- `ReportsChartProvider.vue`: single full-width 100%-stacked bar (`flex: seg.minutes` segments in Trägerfarben), legend below sorted descending by Stunden (`"{Träger} — {h} h · {%}%"`), tooltip with Träger/Stunden/Anteil/Einsätze.
- `ReportsChartTrend.vue`: stacked monthly columns grouped via `a.date.slice(0, 7)`, summing `a.hours.minutes` (estimated assignments included, no booked-only restriction), with a `hasEnoughMonths` gate (`toMonth − fromMonth ≥ 2` months) that omits the entire card below 3 months — no placeholder.
- Both components reuse the Plan-01 `useChartTooltip`/`clampTooltipLeft` composable for hover/tap/dismiss and edge-safe tooltip positioning, and the WorktimeChart.vue "nice round number" y-axis tick logic (verbatim, ported to month buckets in the Trend chart).
- Active-element highlighting (opacity-100 active / opacity-40 siblings, `transition-opacity duration-150`) implemented in both, per the UI-SPEC's Component Notes resolution of this "Claude's Discretion" item.

## Task Commits

Each task was committed atomically:

1. **Task 1: ReportsChartProvider.vue anlegen (CHART-03, CHART-05)** - `cd4cdbc` (feat)
2. **Task 2: ReportsChartTrend.vue anlegen (CHART-04, CHART-05)** - `a89e601` (feat)

_No TDD tasks in this plan — both are `type="auto"` UI component builds verified via grep assertions + `npm run build`._

## Files Created/Modified
- `frontend/src/components/ReportsChartProvider.vue` (96 lines) — 100%-Träger-Stapelbalken mit Anteils-Legende und Tooltip.
- `frontend/src/components/ReportsChartTrend.vue` (203 lines) — Gestapelter Monats-Verlauf nach Träger mit <3-Monats-Ausblend-Gate.

Neither component is yet mounted into `ReportsView.vue` — that composition (per D-05 ordering) is Plan 06's responsibility, as noted explicitly in the plan's Task 1 action text ("Mounten steuert Plan 06").

## Decisions Made
- Used `formatHours(minutes) || '0'` as the local `fmtHours` helper in both components rather than reusing `formatHours` directly, per the plan's explicit instruction and the CONTEXT.md-documented pitfall (`formatHours(0)` returns `''`).
- Added a loop guard (`guard < 240`) in `ReportsChartTrend.vue`'s month-bucket builder as a defensive bound — not required by the plan text, but a low-risk safety net against a malformed `fromMonth`/`toMonth` pair producing an unbounded `while` loop. Does not change any documented behavior (ranges in this app are at most a few dozen months).
- Selected DOM elements for tooltip positioning via dedicated marker classes (`chart-provider-bar`, `chart-trend-bars`) rather than reusing WorktimeChart.vue's generic `.flex.items-stretch` selector, to keep the `querySelectorAll` scoped and unambiguous now that multiple chart components exist side by side on the same page.

## Deviations from Plan

None - plan executed exactly as written. The `npm ci` run below was required infrastructure setup (empty `node_modules` in the fresh worktree checkout), not a plan deviation — it reinstalled from the existing, unmodified `package-lock.json`, no new packages were added or changed.

## Issues Encountered
- The worktree's `frontend/node_modules` was not populated (fresh git worktree checkout). Ran `npm ci` (using the existing `package-lock.json`, no dependency changes) before `npm run build` could succeed. `node_modules`/`dist` are already gitignored, confirmed via `git check-ignore`, so this did not affect the commit diff.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- `ReportsChartProvider.vue` and `ReportsChartTrend.vue` are complete, build-clean, and ready to be imported/mounted by Plan 06 alongside `ReportsChartKita.vue` (Plan 02) and `ReportsTable.vue` (Plan 04) in the D-05 order (Träger-Balken → Kita-Chart → Verlauf → Tabelle).
- No blockers. Both components depend only on Plan 01's already-shipped `aggregateReport`/`useChartTooltip` and existing `utils/time.js` — no coordination needed with the parallel Plan 02/04/05 work in this wave.

---
*Phase: 03-auswertung-charts-tabelle-export*
*Completed: 2026-07-17*

## Self-Check: PASSED

- FOUND: frontend/src/components/ReportsChartProvider.vue
- FOUND: frontend/src/components/ReportsChartTrend.vue
- FOUND: cd4cdbc (Task 1 commit)
- FOUND: a89e601 (Task 2 commit)
