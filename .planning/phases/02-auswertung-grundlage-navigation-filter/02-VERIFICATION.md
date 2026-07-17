---
phase: 02-auswertung-grundlage-navigation-filter
verified: 2026-07-17T13:00:00Z
status: passed
score: 14/14 must-haves verified
overrides_applied: 0
---

# Phase 2: Auswertung — Grundlage, Navigation & Filter Verification Report

**Phase Goal:** Die Benutzerin erreicht eine neue Auswertungs-View über Kalender und URL, grenzt den Betrachtungszeitraum sowie Träger/Kita ein, und sieht dafür korrekt berechnete Kennzahlen — inklusive Ausweis, wie viele Einsätze geschätzt statt gebucht sind.

**Verified:** 2026-07-17
**Status:** passed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | NAV-01: Button "Auswertung" neben "Historie" im Kalender-Header führt zu `/reports` | ✓ VERIFIED | `frontend/src/views/CalendarView.vue:20-23` — `<RouterLink to="/reports">` with `BarChart3` icon, neutral styling identical to `/history` link, positioned directly after it. `npm run build` exit 0. Human-verified in Plan 05 Block 1. |
| 2 | NAV-02: `/reports` is directly addressable and the back-arrow returns to where the user came from | ✓ VERIFIED | `frontend/src/router/index.js:7` — route registered between `/history` and `/worktime`, lazy import. `ReportsView.vue:4` — `<button @click="$router.back()">`. Human-verified Block 1. |
| 3 | FILT-01: Zeitraum als Monats-Range (Von/Bis) wählbar | ✓ VERIFIED | `ReportsView.vue:26-41` (Von/Bis `<select>`), `monthOptions` computed (line 256). Auto-correction of interactive out-of-order selection confirmed via `onFromMonthChange`/`onToMonthChange` (lines 244-251). |
| 4 | FILT-02: Zeitraum per Preset (Dieses Jahr/Letzte 12 Monate/Letztes Jahr) wählbar | ✓ VERIFIED | `presets` array + `presetRange()` (lines 185-206), chips rendered lines 12-23, `activePreset === p.key` highlight logic present. |
| 5 | FILT-03: Filter auf einen Träger | ✓ VERIFIED | `providerFilter` ref + `providersInRange` computed (lines 178, 346-349), Row 3 select (line 45-49). |
| 6 | FILT-04: Kita-Auswahl zeigt nur Kitas des gewählten Trägers | ✓ VERIFIED (edge case noted) | `kitasInRange` computed filters by `providerFilter.value && a.provider?.id !== providerFilter.value` (line 358). D-08 cascade confirmed both directions (lines 371-379). **Caveat:** built from `enriched` (all loaded assignments) rather than `consideredAll`, so a Kita whose only assignment in range is future-dated or `status: 'free'` can still appear and lead to an immediate "Keine Treffer" empty state (REVIEW.md WR-01). Narrow edge case; does not break the core filter/cascade behavior. See Anti-Patterns section. |
| 7 | FILT-05: Zeitraum und Filter bleiben in der URL erhalten, Reload/Back stellen den Stand wieder her | ✓ VERIFIED (edge case noted) | `watch([fromMonth, toMonth, activePreset, providerFilter, kitaFilter], ...)` with `router.replace` and `{ immediate: true }` (lines 401-412) — not `router.push`, confirmed. Init-from-URL logic lines 208-224. **Caveat:** the URL-init branch validates `from`/`to` individually via `isValidMonthKey` but never enforces `from <= to` (REVIEW.md WR-02); a hand-crafted URL like `?from=2026-06&to=2026-01` is not self-corrected, unlike every interactive path. Only reachable via manual URL editing — the app itself never writes such a URL. Human-verified reload/back/forward flow (Block 4) passed with app-generated URLs. |
| 8 | FILT-06: Verständliche Leermeldung mit Ausweg, wenn keine Einsätze im Zeitraum liegen | ✓ VERIFIED | Two empty-state variants at `ReportsView.vue:127-145` with precedence rule (`providerFilter || kitaFilter` → Variante B), copy verbatim, CTAs (`applyPreset('last12')` / `resetFilters`) wired to real functions. |
| 9 | CALC-01: Stunden eines gebuchten Einsatzes = Ist-Zeiten minus erfasste Pause | ✓ VERIFIED (edge case noted) | `hours.js:12-18` — `netWorkMinutes(a.actual_start_time, a.actual_break_minutes, a.actual_end_time)`. Node/esbuild harness re-run: `510` minutes / `booked` for full booking — passes. **Caveat:** `hasActual = a.actual_start_time || a.actual_end_time` (OR, not AND) — a partial booking (only one of start/end set) is tagged `source: 'booked'` with `minutes: 0`, silently deflating aggregate totals (REVIEW.md WR-03). This is an explicitly documented, deliberate design decision in `02-01-PLAN.md` ("wird hier absichtlich beibehalten, nicht 'repariert'"), matching pre-existing behavior in `HistoryView.vue`/`WorktimeView.vue`. Not a regression introduced by this phase. |
| 10 | CALC-02: Fehlende Buchung → Planzeiten minus Pflichtpause, als geschätzt markiert | ✓ VERIFIED | `hours.js:19-24`. Harness re-run: 495 min with provider minimum, `estimated` flag — passes. |
| 11 | CALC-03: Ausweis, wie viele Einsätze gebucht vs. geschätzt sind | ✓ VERIFIED | `ReportsView.vue:119-121` — provenance line, `v-if="estimatedCount > 0"`, singular/plural copy, verbatim text. `bookedCount`/`estimatedCount` computeds (lines 330-331). |
| 12 | CALC-04: Einsatz ohne eigenen `provider_id` löst Träger über die Kita auf | ✓ VERIFIED | `provider.js:4-12` — `effectiveProvider`. Harness re-run: kita-fallback resolves to `p1` — passes. `WorktimeView.vue:113` and `ReportsView.vue:294` both consume it identically (byte-for-byte extraction confirmed by code review). |
| 13 | CALC-05: Freie Tage und Zukunfts-Einsätze fließen nicht ein | ✓ VERIFIED | `ReportsView.vue:310` — `a.status !== 'free' && a.date <= today` (confirmed `<=` not `<`). File contains zero occurrences of `actual_start_time`/`actual_end_time` (grep confirmed) — Ist-vs-Plan logic fully delegated to `assignmentHours()`. |
| 14 | TAB-01: Total Stunden, Anzahl Einsätze, Ø Stunden/Einsatz, Anzahl bespielter Kitas sichtbar; vierspaltig auch mobil (D-05/D-06/D-07) | ✓ VERIFIED | `ReportsView.vue:75-118` — `grid grid-cols-4` (no `grid-cols-2` anywhere in file), four tiles with correct labels, D-06 tile-4 swap (`v-if="kitaFilter"` → `sharePercent` / else `kitaCount`) confirmed. 320px fit human-verified and approved in Plan 05 Block 6 (already discharged — not re-flagged here). |

**Score:** 14/14 truths verified (3 carry documented, non-blocking edge-case caveats — see Anti-Patterns Found)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `frontend/src/utils/provider.js` | `effectiveProvider(a, kitas, providers)`, pure function, no Vue import | ✓ VERIFIED | Exists, exports `effectiveProvider`, no `vue` import, 5/5 harness assertions pass. |
| `frontend/src/utils/hours.js` | `assignmentHours(a) -> { minutes, source }` | ✓ VERIFIED | Exists, imports only from `./time`, no re-export of `formatHours`/`formatHm`/`legalMinBreakMinutes`/`breakMinutes`, does not import `provider.js`. |
| `frontend/src/views/ReportsView.vue` | Full page: header, filter bar, KPI tiles, provenance line, two empty states | ✓ VERIFIED | 456 lines, contains `kitasInRange`, `estimatedCount`, all required markup and logic; well above `min_lines` thresholds from Plans 03 (120) and 04 (200). |
| `frontend/src/router/index.js` | `/reports` route, lazy | ✓ VERIFIED | Route present between `/history` and `/worktime`. |
| `frontend/src/views/CalendarView.vue` | Nav button to `/reports` | ✓ VERIFIED | `RouterLink to="/reports"` with `BarChart3` icon present. |
| `frontend/src/views/WorktimeView.vue` | Consumes `effectiveProvider` via import, no behavior change | ✓ VERIFIED | Inline definition removed, import added, single call site updated (`WorktimeView.vue:74,113`). |

### Key Link Verification

| From | To | Via | Status | Details |
|------|-----|-----|--------|---------|
| `hours.js` | `time.js` | import of `netWorkMinutes`/`diffMinutes`/`requiredBreakMinutes` | ✓ WIRED | `import { netWorkMinutes, diffMinutes, requiredBreakMinutes } from './time'` (line 1). |
| `WorktimeView.vue` | `provider.js` | import replaces inline def | ✓ WIRED | `import { effectiveProvider } from '../utils/provider'` (line 74), one call site (line 113). |
| `CalendarView.vue` | `/reports` | `RouterLink` | ✓ WIRED | Confirmed adjacent to `/history` link. |
| `router/index.js` | `ReportsView.vue` | lazy import | ✓ WIRED | Confirmed, resolves in `npm run build`. |
| `ReportsView.vue` | `assignmentsApi.list(from, to)` | range-scoped fetch | ✓ WIRED | `loadAssignments()` (lines 425-434), called from `onMounted` and range `watch` (line 452). |
| `ReportsView.vue` | `utils/provider.js` | `effectiveProvider` for enrichment | ✓ WIRED | `enriched` computed (lines 291-296). |
| `ReportsView.vue` | URL query | `router.replace` in a `watch` | ✓ WIRED | Lines 401-412, `{ immediate: true }`, not `router.push`. |
| `ReportsView.vue` | `utils/hours.js` | `assignmentHours` per considered assignment | ✓ WIRED | `consideredAll` computed maps `.map(a => ({ ...a, hours: assignmentHours(a) }))` (line 311), computed exactly once per assignment. |
| `ReportsView.vue` | `utils/time.js` | `formatHours` for tile display | ✓ WIRED | Lines 81, 97, with correct `|| 0` fallback for the `formatHours(0) === ''` pitfall. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|---------------------|--------|
| `ReportsView.vue` KPI tiles | `considered` → `totalMin`/`totalCount`/`avgMin`/`kitaCount` | `assignmentsApi.list(from,to)` → `GET /api/assignments` → `store.ListAssignments` (real SQL query, `internal/store/assignments.go:30`) | Yes | ✓ FLOWING |
| `ReportsView.vue` provider/kita filters | `providers`/`kitas` refs | `providersApi.list()`/`kitasApi.list()` → real DB-backed endpoints | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| CALC-01 (booked, full times) | esbuild + node harness, `assignmentHours({actual_start_time:'08:00',actual_break_minutes:30,actual_end_time:'17:00'})` | `510`/`booked` | ✓ PASS |
| CALC-02 (estimated, provider minimum) | same harness, `assignmentHours({start_time:'08:00',end_time:'17:00',provider:{min_break_minutes:45}})` | `495`/`estimated` | ✓ PASS |
| CALC-04 (kita fallback) | same harness, `effectiveProvider({provider_id:'',kita_id:'k1'}, [...], [...])` | `p1` | ✓ PASS |
| Frontend build | `cd frontend && npm run build` | exit 0, `ReportsView-*.js` chunk emitted | ✓ PASS |
| Backend regression (untouched) | `go test ./...` | all packages pass/no test files, no failures | ✓ PASS |
| No dependency added | `git diff --stat frontend/package.json frontend/package-lock.json` | empty diff | ✓ PASS |
| No backend file touched | `git status --porcelain -- '*.go'` | empty | ✓ PASS |

### Probe Execution

Not applicable — this phase has no `scripts/*/tests/probe-*.sh` probes; verification is via the Node/esbuild harnesses embedded in the plans (executed above) and `npm run build`/`go test ./...`.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|--------------|--------|----------|
| NAV-01 | 02-02 | Button neben "Historie" | ✓ SATISFIED | `CalendarView.vue:20-23` |
| NAV-02 | 02-02 | `/reports` direkt + Back-Button | ✓ SATISFIED | `router/index.js:7`, `ReportsView.vue:4` |
| FILT-01 | 02-03 | Monats-Range Von/Bis | ✓ SATISFIED | `ReportsView.vue:26-41` |
| FILT-02 | 02-03 | Preset-Chips | ✓ SATISFIED | `ReportsView.vue:12-23,185-206` |
| FILT-03 | 02-03 | Träger-Filter | ✓ SATISFIED | `ReportsView.vue:45-49` |
| FILT-04 | 02-03 | Kita-Filter scoped auf Träger | ✓ SATISFIED (edge case, WR-01) | `ReportsView.vue:354-364` |
| FILT-05 | 02-03 | URL-Persistenz | ✓ SATISFIED (edge case, WR-02) | `ReportsView.vue:401-412` |
| FILT-06 | 02-04 | Leermeldung mit Ausweg | ✓ SATISFIED | `ReportsView.vue:127-145` |
| CALC-01 | 02-01 | Ist-Zeiten minus Pause | ✓ SATISFIED (edge case, WR-03) | `hours.js:12-18` |
| CALC-02 | 02-01 | Planzeiten-Fallback | ✓ SATISFIED | `hours.js:19-24` |
| CALC-03 | 02-04 | Herkunfts-Ausweis | ✓ SATISFIED | `ReportsView.vue:119-121` |
| CALC-04 | 02-01 | Kita→Träger-Fallback | ✓ SATISFIED | `provider.js:4-12` |
| CALC-05 | 02-04 | Freie Tage/Zukunft ausgeschlossen | ✓ SATISFIED | `ReportsView.vue:310` |
| TAB-01 | 02-04 | Vier Kennzahlen-Kacheln | ✓ SATISFIED | `ReportsView.vue:75-118` |

All 14 requirement IDs declared for this phase in ROADMAP.md and across the five plans' frontmatter are accounted for. No orphaned requirements found (cross-checked against `.planning/REQUIREMENTS.md` "Zeitraum & Filter"/"Stundenlogik"/"Tabelle & Kennzahlen"/"Navigation & Einstieg" sections — CHART-*, TAB-02…05, EXP-01 are explicitly Phase 3, not claimed here).

Note: `.planning/REQUIREMENTS.md` checkbox/traceability-table status is stale (shows `Pending` for most Phase-2 IDs, `[x]` only for FILT-01…05) relative to `ROADMAP.md`, which already marks Phase 2 `[x]` completed. This is a documentation bookkeeping gap, not a code gap — the orchestrator updates these centrally at phase close. Flagging for the record; does not affect this verification's status.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `frontend/src/views/ReportsView.vue` | 346-364 | `providersInRange`/`kitasInRange` derive from `enriched` (unfiltered) instead of `consideredAll` — can list a Kita/Träger whose only assignment in range is future-dated or `status: 'free'`, leading to a guaranteed "Keine Treffer" dead end (REVIEW.md WR-01) | ⚠️ Warning | Narrow UX rough edge; does not corrupt KPI numbers (KPIs still built from `considered`). Recommend follow-up per REVIEW.md fix suggestion. |
| `frontend/src/views/ReportsView.vue` | 214-224 | URL-init branch validates `from`/`to` individually but never enforces `from <= to` (REVIEW.md WR-02) | ⚠️ Warning | Only reachable via a hand-crafted/malformed URL; the app itself never writes an inverted range. Recommend follow-up per REVIEW.md fix suggestion. |
| `frontend/src/utils/hours.js` | 12 | `hasActual = a.actual_start_time \|\| a.actual_end_time` (OR) tags a partial booking as `booked` with `minutes: 0`, deflating totals/`bookedCount` (REVIEW.md WR-03) | ⚠️ Warning | Explicitly documented as a deliberate, inherited-semantics decision in `02-01-PLAN.md`; matches existing `HistoryView.vue`/`WorktimeView.vue` behavior, not a phase regression. Recommend follow-up per REVIEW.md fix suggestion if stricter provenance accuracy becomes a priority. |
| `frontend/src/views/ReportsView.vue` | 182-183 | `isValidMonthKey` accepts semantically invalid months (`13`, `00`) due to dayjs rollover (REVIEW.md IN-01) | ℹ️ Info | Degrades gracefully (empty result, no crash); cosmetic. |
| `frontend/src/views/ReportsView.vue` | 452-455 | `loadAssignments()` called without `await`/`.catch()` in the range-change watcher (REVIEW.md IN-02) | ℹ️ Info | `refetching` still resets correctly via `finally`; only a console-noise/robustness concern. |

No debt markers (`TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER`) found in any file touched by this phase. No stub returns, no hardcoded empty data flowing to rendering, no `v-html` usage.

### Human Verification Required

None outstanding. Plan 02-05's blocking `checkpoint:human-verify` (Task 2) was already executed and approved by the user against real data, covering all seven verification blocks including the mandatory 320px viewport check (D-07: four KPI tiles in one row, no wrap, no horizontal scrollbar). This gate is discharged and is not re-requested here.

### Gaps Summary

No blocking gaps. The phase goal — a reachable `/reports` view with working range/Träger/Kita filtering, correctly computed and URL-persisted, that discloses booked-vs-estimated Einsätze — is achieved and backed by passing build, backend tests, and re-executed harness assertions for CALC-01/02/04.

Three narrow, non-blocking correctness edge cases were identified by the prior code review (WR-01, WR-02, WR-03) and independently confirmed against the current code in this verification. None of them defeat the literal requirement text they touch (FILT-04/D-09, FILT-05/D-04, CALC-01/CALC-03 respectively) under normal usage — all three require either unusual data entry (partial time booking), a data window edge case (future-dated/free-status-only assignment as the sole occupant of a filter option), or a hand-crafted URL that the app itself never produces. They are recommended as follow-up work, not phase-blocking defects.

---

_Verified: 2026-07-17_
_Verifier: Claude (gsd-verifier)_
