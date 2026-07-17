---
phase: 02-auswertung-grundlage-navigation-filter
reviewed: 2026-07-17T10:19:01Z
depth: standard
files_reviewed: 4
files_reviewed_list:
  - frontend/src/utils/hours.js
  - frontend/src/utils/provider.js
  - frontend/src/views/ReportsView.vue
  - frontend/src/views/WorktimeView.vue
findings:
  critical: 0
  warning: 3
  info: 2
  total: 5
status: issues_found
---

# Phase 2: Code Review Report

**Reviewed:** 2026-07-17T10:19:01Z
**Depth:** standard
**Files Reviewed:** 4
**Status:** issues_found

## Summary

Reviewed the new Auswertung feature (`ReportsView.vue`, `utils/hours.js`, `utils/provider.js`) and the mechanical extraction change in `WorktimeView.vue`.

The four load-bearing invariants called out for this phase all hold:
1. `ReportsView.vue` uses `a.date <= today` (line 310), not strict `<` — today's Einsätze are correctly included.
2. `ReportsView.vue` never references `actual_start_time`/`actual_end_time` directly; that logic is fully delegated to `assignmentHours()`.
3. URL sync uses `router.replace` in both `ReportsView.vue` and `WorktimeView.vue`.
4. `effectiveProvider` in `provider.js` is a byte-for-byte behavioral match of the function it replaced in `WorktimeView.vue` (params passed in place of closures) — confirmed against the diff.

No critical/blocking issues were found. Three warnings were found, all touching the "Träger/Kita cascade" and "aggregation correctness" areas the task asked me to scrutinize: the filter dropdowns can offer Träger/Kitas that yield a guaranteed-empty result when selected (implementation diverges from its own documented intent), the initial URL-derived Von/Bis range skips the order-enforcement the rest of the UI guarantees, and `assignmentHours` silently mislabels partial actual-time bookings as fully "booked" with 0 minutes in the aggregate KPIs (a regression in visibility versus the row-level tables elsewhere in the app, even though the underlying ambiguity is pre-existing).

## Warnings

### WR-01: Träger-/Kita-Filter listen entries that always produce an empty "considered" result

**File:** `frontend/src/views/ReportsView.vue:346-364`
**Issue:** `providersInRange` and `kitasInRange` are built from `enriched.value` (line 291), which is *all* fetched assignments for the loaded range with no status/date filtering applied. `consideredAll` (line 308-312), which actually drives the KPI tiles, additionally excludes `status === 'free'` and future-dated (`a.date > today`) entries.

The code comments claim these selects mirror the WorktimeView pattern ("Muster providersInMonth aus WorktimeView.vue" / "nur Träger mit Einsätzen im geladenen Zeitraum"), but in `WorktimeView.vue` `providersInMonth` is derived from `itemsOfMonth` → `recorded`, which *does* apply the status/date filter (see `WorktimeView.vue:106-113`). `ReportsView.vue` does not replicate that filter for its own selects, so the comment and the implementation disagree.

Concretely: the default preset ("Dieses Jahr") loads through the end of the current month, i.e. it includes future-dated Einsätze scheduled later this month. Any Träger or Kita whose *only* presence in the loaded window is a future-dated or `status: 'free'` entry will still appear as a selectable option in the dropdown, but selecting it always lands on the "Keine Treffer für diese Filter" empty state (FILT-06 Variante B) — a dead-end filter choice that looks valid in the picker.

**Fix:** Build both computeds from `consideredAll.value` instead of `enriched.value`, matching the `WorktimeView.vue` pattern the comment claims to follow:
```js
const providersInRange = computed(() => {
  const ids = new Set(consideredAll.value.map(a => a.provider?.id).filter(Boolean))
  return providers.value.filter(p => ids.has(p.id))
})

const kitasInRange = computed(() => {
  const seen = new Map()
  for (const a of consideredAll.value) {
    if (!a.kita?.name || !a.kita_id) continue
    if (providerFilter.value && a.provider?.id !== providerFilter.value) continue
    if (!seen.has(a.kita_id)) seen.set(a.kita_id, { id: a.kita_id, name: a.kita.name })
  }
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name))
})
```

### WR-02: Von/Bis order is not enforced when initialized from URL query params

**File:** `frontend/src/views/ReportsView.vue:210-224`
**Issue:** `onFromMonthChange`/`onToMonthChange` (lines 244-251) guarantee `toMonth >= fromMonth` for every user-driven change, and the code has an explicit design note (D-04) about this invariant. However, the initial-load-from-URL branch (`fromValid && toValid` at line 215) only validates each of `from`/`to` individually via `isValidMonthKey` (format + dayjs validity) — it never checks `from <= to`. A URL such as `?from=2026-06&to=2026-01` passes validation and is assigned verbatim to `fromMonth`/`toMonth`.

Downstream, `dateRange()` (line 417-420) would then request `from=2026-06-01, to=2026-01-31`, which the backend (`store.ListAssignments`, `date >= from AND date <= to`) silently returns as an empty set. The user sees a plain "no assignments" empty state with no indication that the range itself is inverted, unlike every other entry point into `fromMonth`/`toMonth` in this file, which self-corrects.

**Fix:** Apply the same ordering guarantee on the URL-derived branch:
```js
if (fromValid && toValid) {
  initFrom = route.query.from
  initTo = route.query.to
  if (initTo < initFrom) [initFrom, initTo] = [initTo, initFrom]
  initPreset = activePresetFromQuery
} else {
  ...
}
```

### WR-03: Partial actual-time bookings are silently counted as "booked" with 0 minutes in the aggregate KPIs

**File:** `frontend/src/utils/hours.js:12-18`
**Issue:** `hasActual = a.actual_start_time || a.actual_end_time` treats an assignment as "booked" as soon as *either* actual field is set. If only one is set (e.g. a Springerin recorded a start time but not yet an end time for today — nothing in the UI or the backend `validateAssignment` prevents saving that combination; see `internal/api/handlers/validate.go:34-43`, which validates each time field independently with no cross-field check), `netWorkMinutes(start, break, end)` (`utils/time.js:34-37`) returns `0` because one of `start`/`end` is falsy.

The result: this assignment is tagged `source: 'booked'` and contributes `0` minutes to `totalMin`/`avgMin`, and is counted in `bookedCount` for the provenance line ("X von Y Einsätzen gebucht"). This silently deflates the average and misrepresents the provenance claim — the KPI tile has no way to surface that this entry is actually incomplete, unlike `WorktimeTable.vue`, where the same partial data is visible per-row (raw Ist columns render `–` for the missing field) so a human reviewing the table notices the gap. In the new aggregate dashboard this incompleteness becomes invisible.

**Fix:** Only treat an assignment as "booked" when both actual times are present; otherwise fall back to the Planzeiten estimate (or flag a distinct `partial` source so the caller can decide whether to include it):
```js
export function assignmentHours(a) {
  const hasActual = a.actual_start_time && a.actual_end_time
  if (hasActual) {
    return {
      minutes: netWorkMinutes(a.actual_start_time, a.actual_break_minutes, a.actual_end_time),
      source: 'booked',
    }
  }
  const gross = diffMinutes(a.start_time, a.end_time)
  const required = requiredBreakMinutes(gross, a.provider?.min_break_minutes || 0)
  return {
    minutes: Math.max(0, gross - required),
    source: 'estimated',
  }
}
```

## Info

### IN-01: Month-key validation accepts semantically invalid months (13, 00) due to dayjs's lenient rollover parsing

**File:** `frontend/src/views/ReportsView.vue:182-183`
**Issue:** `isValidMonthKey` checks the `YYYY-MM` shape via `MONTH_RE` and then confirms with `dayjs(v + '-01').isValid()`. `dayjs` does not reject out-of-range months; it silently rolls them over (`dayjs('2026-13-01')` → valid, becomes `2027-01-01`; `dayjs('2026-00-01')` → valid, becomes `2025-12-01`). A crafted URL like `?from=2026-13&to=2026-13` therefore passes validation and the *raw* string `"2026-13"` (not the normalized date) is stored in `fromMonth`/`toMonth`. This doesn't crash anything (the backend range query degrades to an empty result, same as WR-02), but the `<select>` bound to that value won't match any rendered `<option>`, so the UI silently shows no active selection while internally holding a nonsensical value.
**Fix:** Tighten the regex to reject months outside 01–12: `/^\d{4}-(0[1-9]|1[0-2])$/`.

### IN-02: `loadAssignments()` called without awaiting/catching in the range-change watcher

**File:** `frontend/src/views/ReportsView.vue:452-455`
**Issue:** `watch([fromMonth, toMonth], () => { refetching.value = true; loadAssignments() })` calls the async `loadAssignments` without `await` or `.catch(...)`. `loadAssignments`'s own `try { ... } finally { ... }` (lines 425-434) has no `catch`, so if `assignmentsApi.list` ever rejects past the axios error interceptor, the rejection propagates as an unhandled promise rejection at this call site (the `refetching` flag is still reset correctly via `finally`, so this is a console-noise/robustness issue, not a functional break).
**Fix:** `loadAssignments().catch(() => {})` or give `loadAssignments` its own catch block that surfaces a toast, for consistency with the rest of the file's careful last-request-wins handling.

---

_Reviewed: 2026-07-17T10:19:01Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
