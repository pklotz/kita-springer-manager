# Phase 3: Auswertung — Charts, Tabelle & Export - Pattern Map

**Mapped:** 2026-07-17
**Files analyzed:** 7 (6 code files + 1 doc update)
**Analogs found:** 6 / 6 code files (multiple analogs per file; no code file is analog-less)

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|----------------|
| `frontend/src/components/ReportsChartKita.vue` | component (chart) | transform + request-response (props-driven render) | `frontend/src/components/WorktimeChart.vue` (chart shell/tooltip) + `frontend/src/views/WorktimeView.vue` `groupedItems` (aggregation) | role-match (chart shell exact; aggregation role-match) |
| `frontend/src/components/ReportsChartProvider.vue` | component (chart) | transform + request-response | `frontend/src/components/WorktimeChart.vue` (segment/flex technique) + `frontend/src/views/ProvidersView.vue` (color-dot legend row) | role-match |
| `frontend/src/components/ReportsChartTrend.vue` | component (chart) | transform + request-response | `frontend/src/components/WorktimeChart.vue` | exact (direct structural port: day-bucket → month-bucket) |
| `frontend/src/components/ReportsTable.vue` | component (table) | transform + request-response | `frontend/src/components/WorktimeTable.vue` (two-rendering split, tfoot totals) + `frontend/src/views/ProvidersView.vue` (`expandedWarnings` disclosure-toggle pattern) | role-match |
| `frontend/src/utils/csv.js` | utility | transform + file-I/O (client-side Blob) | `frontend/src/api/index.js` `blobDownload()` (download trigger half only) | partial match (no full CSV analog exists in codebase) |
| `frontend/src/views/ReportsView.vue` | view (controller-equivalent) | CRUD (read) + request-response | itself (Phase 2 code, being extended) + `frontend/src/views/WorktimeView.vue` (PDF-export CTA button pattern) | exact (own prior phase) |
| `frontend/src/utils/hours.js` | utility | transform | itself (one-line fix, `hasActual`) | exact (own prior phase) |

Not classified as a pattern-mappable code file: `.planning/REQUIREMENTS.md` (doc update per D-02, no code analog applicable).

## Pattern Assignments

### `frontend/src/components/ReportsChartKita.vue` (component/chart, transform+render)

**Primary analog:** `frontend/src/components/WorktimeChart.vue` (235 lines) — chart shell, tooltip, hover/tap/clamp mechanics.
**Secondary analog:** `frontend/src/views/WorktimeView.vue` lines 151-168 — group-by-key aggregation idiom.

**Imports pattern** (`WorktimeChart.vue` lines 82-84):
```js
import { ref, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import dayjs from 'dayjs'
import { netWorkMinutes } from '../utils/time'
```
For this component, swap in `effectiveProvider` and `assignmentHours` per CONTEXT.md's Integration Points (all Träger lookups MUST go through `effectiveProvider`, never `a.provider_id` directly — CALC-04 pitfall):
```js
import { effectiveProvider } from '../utils/provider'
```
Props follow the same shape as `WorktimeChart.vue` (lines 86-89) — pass already-enriched, already-filtered `considered` items down from `ReportsView.vue`, don't refetch or re-filter inside the chart:
```js
const props = defineProps({
  items: { type: Array, default: () => [] },   // considered assignments (already enriched + filtered)
  kitas: { type: Array, default: () => [] },
  providers: { type: Array, default: () => [] },
})
```

**Aggregation pattern** (group-by-key, `WorktimeView.vue` lines 151-168 — copy this idiom, group by `kita_id` instead of `provider_id`):
```js
const groupedItems = computed(() => {
  const groups = new Map()
  for (const a of filteredItems.value) {
    const pid = a.provider?.id || ''
    if (!groups.has(pid)) {
      groups.set(pid, {
        providerId: pid,
        providerName: a.provider?.name || '',
        providerColor: a.provider?.color_hex || '',
        items: [],
      })
    }
    groups.get(pid).items.push(a)
  }
  return Array.from(groups.values()).sort((a, b) =>
    (a.providerName || 'zz').localeCompare(b.providerName || 'zz'),
  )
})
```
Adapt: key = `a.kita_id`, carry `kitaName`, resolve bar color via `effectiveProvider(a, kitas, providers)?.color_hex`, sum `a.hours.minutes` and count items, then sort **descending by count** (per D-02, tie-break descending by minutes then `localeCompare` — per UI-SPEC Component Notes).

**Bar rendering pattern** (`WorktimeChart.vue` lines 32-37 — same flex-segment technique, but here one bar per Kita instead of one segment per provider within a day):
```html
<div class="absolute inset-x-[2px] bottom-0 flex flex-col-reverse"
  :style="{ height: barTotalPct(d) + '%' }">
  <div v-for="seg in d.segments" :key="seg.providerId"
    class="w-full"
    :style="{ flex: seg.netMin, backgroundColor: seg.color }" />
</div>
```
For CHART-01/02 (per UI-SPEC), invert to a **horizontal** bar-per-row list (bar length = Einsätze count, not minutes) — this is a new layout shape not present in `WorktimeChart.vue` (which is vertical/per-day); reuse only the `:style="{ backgroundColor: ... }"` coloring idiom and the tooltip/hover mechanics below, not the vertical flex-column structure.

**Tooltip + hover/tap pattern** (`WorktimeChart.vue` lines 91-97, 189-234 — copy verbatim, this is the D-06 "Bestandsmuster" the user explicitly requires):
```js
const hoveredIdx = ref(null)
const stickyIdx = ref(null)
const tooltipLeft = ref(0)
const activeIdx = computed(() => stickyIdx.value ?? hoveredIdx.value)

const onEnter = (i) => {
  if (stickyIdx.value !== null) return
  hoveredIdx.value = i
}
const onLeave = () => {
  if (stickyIdx.value !== null) return
  hoveredIdx.value = null
}
const onClick = (i) => {
  stickyIdx.value = stickyIdx.value === i ? null : i
  hoveredIdx.value = stickyIdx.value
}
const onDocClick = (e) => {
  if (!container.value || !container.value.contains(e.target)) {
    stickyIdx.value = null
    hoveredIdx.value = null
  }
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
```
Template hookup (`WorktimeChart.vue` lines 29-31):
```html
@mouseenter="onEnter(i)"
@mouseleave="onLeave"
@click.stop="onClick(i)"
```

**Tooltip positioning + D-07 clamp fix** (`WorktimeChart.vue` lines 199-208 — base pattern; **must be modified, not copied as-is**, per D-07/UI-SPEC "Tooltip clamping"):
```js
const positionTooltip = async () => {
  if (activeIdx.value == null || !container.value) return
  await nextTick()
  const cols = container.value.querySelectorAll('.flex.items-stretch > div')
  const col = cols[activeIdx.value]
  if (!col) return
  const colRect = col.getBoundingClientRect()
  const containerRect = container.value.getBoundingClientRect()
  tooltipLeft.value = colRect.left - containerRect.left + colRect.width / 2
}
```
New contract to add on top of this (UI-SPEC): clamp the computed `tooltipLeft` into `[8, containerWidth - tooltipWidth - 8]` measured against `container.value.getBoundingClientRect().width`, and switch `max-w-[280px]` → `max-w-[240px]` below the `sm` breakpoint. This clamp logic is **new** (no existing analog) — implement once and reuse identically across all three chart components (see Shared Patterns below).

**Tooltip markup pattern** (`WorktimeChart.vue` lines 52-76 — copy structure, change fields to Kita-chart fields: Kita name, Träger name + dot, Einsätze, Stunden):
```html
<div v-if="active && active.totalNetMin > 0"
  class="absolute z-20 -translate-x-1/2 -translate-y-full pointer-events-none"
  :style="{ left: tooltipLeft + 'px', top: '-6px' }">
  <div class="bg-white border border-gray-200 shadow-lg rounded-lg p-3 text-xs min-w-[200px] max-w-[280px]">
    <div class="font-semibold text-gray-800 mb-2">{{ active.label }}</div>
    <div class="flex items-center gap-1.5 mb-0.5">
      <span class="w-2.5 h-2.5 rounded-sm" :style="{ backgroundColor: seg.color }" />
      <span class="font-medium text-gray-700 truncate">{{ seg.providerName || '–' }}</span>
      <span class="ml-auto text-gray-600 font-medium tabular-nums">{{ formatStd(seg.netMin) }}</span>
    </div>
  </div>
</div>
```

**Card wrapper + title pattern** (`WorktimeChart.vue` lines 1-3):
```html
<div class="bg-white rounded-xl shadow-sm border border-gray-100 p-4 mb-4">
  <h3 class="text-sm font-semibold text-gray-700 mb-3">Stunden pro Tag</h3>
```
Per UI-SPEC's spacing exceptions, use `p-3 sm:p-4 mb-3` (not `p-4 mb-4`) to match the Phase 2 KPI card rhythm; title text is `"Einsätze pro Kita"` (Copywriting Contract).

---

### `frontend/src/components/ReportsChartProvider.vue` (component/chart, transform+render)

**Primary analog:** `frontend/src/components/WorktimeChart.vue` — segment/flex coloring technique (lines 32-37), reused for a single 100%-wide bar instead of per-day bars.
**Secondary analog:** `frontend/src/views/ProvidersView.vue` lines 21-27 — color-dot + name legend row idiom (no dedicated "legend" component exists anywhere in the codebase; this is the closest analog for a color-coded list row).

**Segment technique, adapted to one full-width bar** (`WorktimeChart.vue` lines 32-37, same `flex: <value>` + `backgroundColor` idiom, but here `seg` = one Träger, not one provider-within-a-day):
```html
<div class="flex w-full h-6 rounded overflow-hidden">
  <div v-for="seg in segments" :key="seg.providerId"
    :style="{ flex: seg.minutes, backgroundColor: seg.color }"
    @mouseenter="onEnter(seg.providerId)" @mouseleave="onLeave" @click.stop="onClick(seg.providerId)" />
</div>
```

**Legend row pattern** (`frontend/src/views/ProvidersView.vue` lines 24-27 — color dot + name, copy this exact dot markup):
```html
<span class="w-4 h-4 rounded-full shadow-sm shrink-0" :style="{ backgroundColor: p.color_hex }" />
<span class="font-semibold text-gray-800">{{ p.name }}</span>
```
Adapt size to a smaller dot (`w-2.5 h-2.5 rounded-sm`, matching the tooltip's segment-dot convention in `WorktimeChart.vue` line 60) and format per UI-SPEC: `"{Träger} — {Stunden} h · {Prozent}%"`, sorted descending by Stunden.

**Aggregation:** reuse the same `WorktimeView.vue` group-by-`provider.id` idiom shown above (lines 151-168) — this is a direct fit since the grouping key here genuinely is the provider, unlike the Kita chart. Percent = `Math.round((seg.minutes / totalMinutes) * 100)` — mirror the `sharePercent` rounding pattern already in `ReportsView.vue` lines 336-342 (including the `<1%` edge case if adopted; UI-SPEC does not require it here, plain rounding suffices per the single-Träger 100% note).

**Tooltip/hover/tap mechanics:** identical to `ReportsChartKita.vue` above — same `hoveredIdx`/`stickyIdx`/`onDocClick` block from `WorktimeChart.vue` lines 91-97, 213-234.

---

### `frontend/src/components/ReportsChartTrend.vue` (component/chart, transform+render)

**Primary analog:** `frontend/src/components/WorktimeChart.vue` — this is a near-verbatim structural port; UI-SPEC calls it "direct structural port of `WorktimeChart.vue`'s per-day stacking onto per-month buckets."

**Bucket-building pattern** (`WorktimeChart.vue` lines 99-148 — copy the whole shape, change the iteration axis from days-in-month to months-in-range, and the grouping key from `a.date` to `a.date.slice(0, 7)` per CONTEXT.md's Established Patterns):
```js
const days = computed(() => {
  const start = dayjs(props.month + '-01')
  const daysInMonth = start.daysInMonth()
  const out = []
  for (let i = 0; i < daysInMonth; i++) {
    const d = start.add(i, 'day')
    const iso = d.format('YYYY-MM-DD')
    out.push({ date: iso, day: d.date(), label: d.format('dd, D. MMMM'), segments: [], totalNetMin: 0 })
  }
  const byDate = new Map(out.map(d => [d.date, d]))
  for (const a of props.items) {
    const day = byDate.get(a.date)
    if (!day) continue
    const net = netWorkMinutes(a.actual_start_time, a.actual_break_minutes, a.actual_end_time)
    if (net <= 0) continue
    const pid = a.provider?.id || ''
    let seg = day.segments.find(s => s.providerId === pid)
    if (!seg) {
      seg = { providerId: pid, providerName: a.provider?.name || '–', color: a.provider?.color_hex || '#9ca3af', netMin: 0, kitas: [] }
      day.segments.push(seg)
    }
    seg.netMin += net
    day.totalNetMin += net
  }
  for (const d of out) d.segments.sort((a, b) => a.providerName.localeCompare(b.providerName))
  return out
})
```
Adapt: iterate month keys between `fromMonth` and `toMonth` (already available as strings from `ReportsView.vue`), sum `a.hours.minutes` (not raw `netWorkMinutes`, since trend must include estimated assignments too — this chart has no D-08 booked-only restriction), month label via `dayjs(monthKey + '-01').format('MMMM YYYY')` (matches UI-SPEC's tooltip month-label example "März 2026").

**Y-axis tick pattern** (`WorktimeChart.vue` lines 150-182 — copy verbatim, this "nice round number" tick logic is exactly reusable):
```js
const chartMaxMin = computed(() => {
  const m = maxNetMin.value
  if (m <= 0) return 60
  const h = m / 60
  const niceSteps = [1, 2, 3, 4, 5, 6, 8, 10, 12, 16, 20, 24]
  for (const s of niceSteps) { if (h <= s) return s * 60 }
  return Math.ceil(h) * 60
})
```

**Visibility gate (D-04 — new logic, no analog):** the whole card must not render when the range spans < 3 calendar months. Compute month-diff from `fromMonth`/`toMonth` props (already `YYYY-MM` strings per `ReportsView.vue`'s existing state) — e.g. `dayjs(toMonth + '-01').diff(dayjs(fromMonth + '-01'), 'month') >= 2`. Wrap the entire template root in `<div v-if="hasEnoughMonths">`.

**Tooltip:** month label + per-Träger rows (dot, name, Stunden) + Total row — copy the exact tooltip markup from `WorktimeChart.vue` lines 52-76 (already shown above under the Kita chart), just relabel `active.label` to the month name.

---

### `frontend/src/components/ReportsTable.vue` (component/table, transform+render)

**Primary analog:** `frontend/src/components/WorktimeTable.vue` (124 lines) — the exact TAB-05 two-rendering split (D-11 explicitly cites this file).
**Secondary analog:** `frontend/src/views/ProvidersView.vue` — multi-open disclosure-toggle pattern (D-10 requires independent, simultaneously-open rows — a plain `reactive({})` keyed by id, not a single active-index ref).

**Two-rendering split** (`WorktimeTable.vue` lines 1-3, 32-33 — copy structure exactly):
```html
<!-- Mobile: cards (< sm). Same data, stacked layout — no horizontal scroll. -->
<div class="sm:hidden divide-y divide-gray-100">
  ...
</div>

<!-- Tablet+ (≥ sm): full table. -->
<table class="hidden sm:table w-full text-sm">
```

**Disclosure toggle pattern** (`frontend/src/views/ProvidersView.vue` line 347-348 — this is the exact D-10 shape: multiple independently-open rows, keyed by id, all closed initially):
```js
const expandedWarnings = reactive({})
const toggleWarnings = (id) => { expandedWarnings[id] = !expandedWarnings[id] }
```
Rename to `expandedProviders` / `toggleProvider(providerId)`; template usage per `ProvidersView.vue` lines 69-72:
```html
<button @click="toggleProvider(row.providerId)">
  <ChevronDown v-if="expandedProviders[row.providerId]" class="w-4 h-4" />
  <ChevronRight v-else class="w-4 h-4" />
</button>
```

**Table header + tfoot totals pattern** (`WorktimeTable.vue` lines 34-42, 67-78 — copy the `<thead>`/`<tfoot>` structure, extend the column set per UI-SPEC's Träger-row columns):
```html
<thead class="bg-gray-50 text-gray-500 text-xs uppercase">
  <tr>
    <th class="text-left px-3 py-2 font-medium">Datum</th>
    ...
  </tr>
</thead>
...
<tfoot class="bg-gray-50 text-gray-700 border-t-2 border-gray-200">
  <tr>
    <td class="px-3 py-2 font-medium" colspan="2">{{ totals.count }} Einsätze</td>
    ...
  </tr>
</tfoot>
```

**Row click / hover pattern** (`WorktimeTable.vue` lines 45-47 — same `hover:bg-gray-50` treatment, but click toggles disclosure here instead of navigating):
```html
<tr v-for="a in rows" :key="a.id"
  class="border-t border-gray-100 hover:bg-gray-50 cursor-pointer"
  @click="$router.push(...)">
```

**Aggregation (two-level: Träger → Kita):** build on the `WorktimeView.vue` group-by-provider idiom (lines 151-168) for the Träger level, then a nested group-by-`kita_id` (same idiom, scoped to that Träger's items) for the Kita level, exactly mirroring `ReportsChartKita.vue`'s aggregation above — the two components should compute matching numbers by construction.

**Plan/Ist comparison (D-08/D-09 — no existing analog, new logic):** filter to `a.hours.source === 'booked'` before summing Plan/Ist; Plan = `diffMinutes(a.start_time, a.end_time) - requiredBreakMinutes(...)` per the same formula already used inside `assignmentHours` (`frontend/src/utils/hours.js` lines 19-23) for the estimated branch — reuse `diffMinutes` and `requiredBreakMinutes` from `frontend/src/utils/time.js` directly rather than re-deriving the formula. Ist = `a.hours.minutes` (already the actual net minutes when `source === 'booked'`). Zero-booked-assignments groups render `–` — mirror the existing `–` convention already used for empty cells (`WorktimeTable.vue` line 55, `morningRange(a) || '–'`).

**Deviation color pattern** (per UI-SPEC Color section, `HistoryView.vue` line 67 shows the exact existing token pairing to reuse — note it currently pairs `amber-600`/`emerald-600` for a different "differs" semantic; for TAB-04 use `red-600`/`emerald-600` per the UI-SPEC's explicit color table instead):
```html
:class="deviationMin < 0 ? 'text-red-600' : 'text-emerald-600'"
```

---

### `frontend/src/utils/csv.js` (utility, transform + file-I/O)

**No full analog exists in the codebase** — this is genuinely new (no prior CSV export anywhere in the project). Two partial analogs cover the two halves of the job:

**Download trigger half** (`frontend/src/api/index.js` lines 175-185 — reuse this half verbatim per CONTEXT.md's explicit instruction; **do not** reuse the `api.get(..., responseType: 'blob')` half since the CSV is built client-side):
```js
async function blobDownload(url, filename, params) {
  const r = await api.get(url, { params, responseType: 'blob' })
  const objUrl = URL.createObjectURL(r.data)
  const a = document.createElement('a')
  a.href = objUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(objUrl)
}
```
Adapt for `csv.js`: build a `Blob` directly from a string (`new Blob(['﻿' + csvString], { type: 'text/csv;charset=utf-8' })`) instead of fetching one from `api.get`, then reuse the identical `URL.createObjectURL` / `a.download` / `URL.revokeObjectURL` trigger sequence. Note `blobDownload` itself is **not exported** from `api/index.js` (only the domain API objects `providersApi`, `downloadsApi`, etc. are) — `csv.js` must define its own copy of the trigger sequence, not import it.

**Error handling / toast pattern** (`frontend/src/api/index.js` line 64 and the interceptor at lines 39-66 — same `showToast(msg, 'error')` call convention, but `csv.js` needs its own try/catch since there's no axios interceptor covering client-side Blob construction, per UI-SPEC's Copywriting Contract "Client-side only (no network call)"):
```js
import { showToast } from '../toast'
// ...
try {
  // build CSV string + Blob + trigger download
} catch (err) {
  showToast('Export fehlgeschlagen — bitte erneut versuchen.', 'error')
}
```

**Number formatting (new — no analog, explicit pitfall called out in CONTEXT.md/UI-SPEC):** do **not** reuse `formatHours` from `frontend/src/utils/time.js` for CSV cells — `formatHours(0)` returns `''` (line 13: `if (!minutes) return ''`), which would make a genuine zero indistinguishable from a "no comparison possible" `–` cell. Write a dedicated formatter in `csv.js`:
```js
// csvNumber: always one decimal place, comma as decimal separator, never blank for zero.
function csvNumber(minutes) {
  const hours = minutes / 60
  return hours.toFixed(1).replace('.', ',')
}
```

**Slug helper (new — no analog):** no transliteration/slug utility exists anywhere in the codebase (checked `frontend/src` broadly). Write from scratch per UI-SPEC's exact rule: lowercase, spaces→`-`, strip outside `[a-z0-9-]`, with explicit German umlaut mapping (ä→ae, ö→oe, ü→ue, ß→ss) applied **before** the strip step.

**CSV escaping (new — no analog):** none of the existing Go-side Excel/PDF code (`internal/importer`, `internal/pdf`) is reusable from the frontend; standard RFC 4180-style quoting (`"` doubled, wrap fields containing `;`, `"`, or newline in quotes) must be implemented fresh in `csv.js`. Given the fixed column schema (D-13/UI-SPEC), only the `Träger`/`Kita` name fields realistically need quoting (they may contain characters like `&`); numeric/enum fields never need it.

---

### `frontend/src/views/ReportsView.vue` (view, modified)

**This file already exists from Phase 2** — the "analog" is its own prior code, extended in place, not a different file. Key excerpts already present and to be preserved/extended:

**WR-01 fix location** (lines 346-364, `providersInRange`/`kitasInRange` currently derive from `enriched` — per D-16 these must switch to `consideredAll`):
```js
const providersInRange = computed(() => {
  const ids = new Set(enriched.value.map(a => a.provider?.id).filter(Boolean))
  return providers.value.filter(p => ids.has(p.id))
})
```
Change `enriched.value` → `consideredAll.value` in both `providersInRange` and `kitasInRange` (the latter also iterates `enriched.value` at line 356).

**WR-02 fix location** (lines 210-224 — URL init validates `from`/`to` individually via `isValidMonthKey` but never checks `from <= to`):
```js
const fromValid = isValidMonthKey(route.query.from)
const toValid = isValidMonthKey(route.query.to)
let initFrom, initTo, initPreset
if (fromValid && toValid) {
  initFrom = route.query.from
  initTo = route.query.to
  initPreset = activePresetFromQuery
} else { ... }
```
Add a third condition `route.query.from <= route.query.to` to the `if` (string comparison is safe since both are validated `YYYY-MM`), falling through to the `else` branch (preset default) otherwise — this mirrors the existing `onFromMonthChange`/`onToMonthChange` swap-correction logic already in the file (lines 244-251) which handles the same invariant for live select changes.

**CSV button placement + CTA pattern** (per D-05 "CSV-Button oben in der Filterleiste"; closest existing CTA-button analog is `frontend/src/views/WorktimeView.vue` lines 25-28, the PDF-export button — same brand-500 primary-button + disabled-during-async idiom):
```html
<button v-if="filteredItems.length" @click="downloadPDF" :disabled="downloading"
  class="inline-flex items-center gap-1 text-sm bg-brand-500 text-white px-3 py-2 rounded-lg hover:bg-brand-600 disabled:opacity-60 transition-colors">
  {{ downloading ? '…' : 'PDF' }}
</button>
```
```js
const downloading = ref(false)
const downloadPDF = async () => {
  if (downloading.value) return
  downloading.value = true
  try {
    await downloadsApi.worktimePDF(selectedMonth.value, filterProvider.value || null)
  } finally {
    downloading.value = false
  }
}
```
Adapt: label "CSV exportieren" + `Download` icon (lucide-vue-next, per UI-SPEC), `v-if` condition ties to the same `considered.length > 0 && !initialLoading` visibility rule as the KPI card/charts (UI-SPEC's "Empty result" note), and since CSV generation is synchronous/client-side there's no `disabled` "in-flight" state needed — the try/catch wraps `buildCsv()`/trigger directly (see `csv.js` above).

**Composition point:** new chart/table components mount below the existing KPI card block (after line 122, before the empty-state block at line 124), in the D-05 order: Träger-bar → Kita-chart → Trend → Table. Pass `considered` (already-filtered, already-`hours`-enriched, per lines 308-320) as the shared `items` prop to all four new components — do not re-derive filtering inside them.

---

### `frontend/src/utils/hours.js` (utility, modified — D-09/WR-03)

**Current code** (lines 11-13):
```js
export function assignmentHours(a) {
  const hasActual = a.actual_start_time || a.actual_end_time
  if (hasActual) {
```

**Required change (D-09):** `hasActual` must require **both** start and end, not either:
```js
const hasActual = a.actual_start_time && a.actual_end_time
```
This is a one-line, surgical fix — no analog needed, the surrounding function body (lines 14-25) is unchanged. Note the ripple effect: this makes `ReportsView.vue`'s `bookedCount`/`estimatedCount` computeds (lines 330-331, unchanged code, reused as-is) reclassify half-booked assignments as `estimated`, which is also the exact input TAB-04's Plan/Ist filter (`a.hours.source === 'booked'`) depends on being correct.

---

## Shared Patterns

### Tooltip hover/tap/dismiss (all 3 chart components)
**Source:** `frontend/src/components/WorktimeChart.vue` lines 91-97, 213-234
**Apply to:** `ReportsChartKita.vue`, `ReportsChartProvider.vue`, `ReportsChartTrend.vue`
```js
const hoveredIdx = ref(null)
const stickyIdx = ref(null)
const activeIdx = computed(() => stickyIdx.value ?? hoveredIdx.value)
const onEnter = (i) => { if (stickyIdx.value !== null) return; hoveredIdx.value = i }
const onLeave = () => { if (stickyIdx.value !== null) return; hoveredIdx.value = null }
const onClick = (i) => { stickyIdx.value = stickyIdx.value === i ? null : i; hoveredIdx.value = stickyIdx.value }
const onDocClick = (e) => {
  if (!container.value || !container.value.contains(e.target)) { stickyIdx.value = null; hoveredIdx.value = null }
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
```
Identical in all three; only the index type differs (day-index, provider-id, month-index).

### Tooltip clamping (D-07 — new pattern, write once, reuse in all 3 charts)
**Source:** base positioning logic in `WorktimeChart.vue` lines 199-208 (unclamped — must be extended, not copied verbatim)
**Apply to:** all 3 chart components
```js
const positionTooltip = async () => {
  if (activeIdx.value == null || !container.value) return
  await nextTick()
  const el = /* the active bar/segment/column element */
  if (!el) return
  const elRect = el.getBoundingClientRect()
  const containerRect = container.value.getBoundingClientRect()
  const tooltipWidth = window.innerWidth < 640 ? 240 : 280
  let left = elRect.left - containerRect.left + elRect.width / 2
  left = Math.max(8, Math.min(left, containerRect.width - tooltipWidth - 8))
  tooltipLeft.value = left
}
```
Consider extracting this into a small shared composable (e.g. `frontend/src/composables/useChartTooltip.js`) given it's identical across 3 new files — no such composables directory exists yet in the codebase (checked: `frontend/src/utils/`, `frontend/src/components/`, `frontend/src/views/` are the only src subdirs), so this would be a new but low-risk addition; alternatively, accept the small duplication (3 files) consistent with `WorktimeTable.vue`'s D-11-accepted "row markup exists twice in the template" precedent (CONTEXT.md explicitly accepts this kind of duplication as the cost of the two-rendering pattern).

### Träger color resolution (all charts + table)
**Source:** `frontend/src/utils/provider.js` (12 lines, read in full)
**Apply to:** `ReportsChartKita.vue`, `ReportsChartProvider.vue`, `ReportsChartTrend.vue`, `ReportsTable.vue`
```js
export function effectiveProvider(a, kitas, providers) {
  let pid = a.provider_id
  if (!pid) {
    const kita = kitas.find(k => k.id === a.kita_id)
    pid = kita?.provider_id || ''
  }
  if (!pid) return null
  return providers.find(p => p.id === pid) || null
}
```
Already applied once in `ReportsView.vue`'s `enriched` computed (line 294) — every downstream component receives `a.provider` already resolved via this function and should read `a.provider?.color_hex` directly, never re-derive it or fall back to `a.provider_id`.

### Group-by-key aggregation idiom
**Source:** `frontend/src/views/WorktimeView.vue` lines 151-168
**Apply to:** `ReportsChartKita.vue` (group by kita), `ReportsChartProvider.vue` (group by provider), `ReportsTable.vue` (both levels), `frontend/src/utils/csv.js` (reuses the same grouped output, doesn't recompute)
```js
const grouped = computed(() => {
  const groups = new Map()
  for (const a of items.value) {
    const key = /* a.kita_id or a.provider?.id */
    if (!groups.has(key)) groups.set(key, { /* id, name, color, items: [] */ })
    groups.get(key).items.push(a)
  }
  return Array.from(groups.values())
})
```
Recommendation: compute the Träger→Kita grouped structure **once** in `ReportsView.vue` (or a shared `computed`) and pass it down to `ReportsChartProvider.vue`, `ReportsTable.vue`, and `csv.js`'s builder function, rather than each component re-grouping the same `considered` array independently — keeps the numbers in the three views (chart/table/CSV) guaranteed identical by construction, which matters directly for D-13 ("was man exportiert, ist was man sieht").

### Empty-cell convention
**Source:** `frontend/src/components/WorktimeTable.vue` line 55 (`morningRange(a) || '–'`)
**Apply to:** `ReportsTable.vue` (D-08 no-comparison cells), `frontend/src/utils/csv.js` (same cells in export)
```html
{{ morningRange(a) || '–' }}
```
En-dash (`–`), not hyphen or empty string — UI-SPEC's Copywriting Contract explicitly cites this exact convention for the new "no comparison possible" cells.

### Error toast on client-side failure
**Source:** `frontend/src/api/index.js` line 64 (`showToast(msg, 'error')` call convention) + `frontend/src/toast.js` line 10 (`showToast(message, type = 'error', timeoutMs = 4000)` signature)
**Apply to:** `frontend/src/utils/csv.js` / the CSV button handler in `ReportsView.vue`
```js
import { showToast } from '../toast'
showToast('Export fehlgeschlagen — bitte erneut versuchen.', 'error')
```

### CTA button (primary, brand-500, disabled-while-busy)
**Source:** `frontend/src/views/WorktimeView.vue` lines 25-28, 140-149
**Apply to:** CSV export button in `ReportsView.vue`
```html
<button class="inline-flex items-center gap-1 text-sm bg-brand-500 text-white px-3 py-2 rounded-lg hover:bg-brand-600 disabled:opacity-60 transition-colors">
```

## No Analog Found

Genuinely new logic with no existing codebase precedent (implement fresh, following the UI-SPEC's exact rules — not "no guidance," just "no code to copy"):

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `frontend/src/utils/csv.js` — CSV string building, RFC 4180 escaping, slug/filename generation, `csvNumber` formatter | utility | transform | No CSV export exists anywhere in the project (backend or frontend); closest relatives (`internal/importer` Excel parsing, `internal/pdf` report generation) are Go-side and not portable to a client-side string builder |
| `ReportsTable.vue` — Plan/Ist deviation computation (D-08/D-09 booked-only filter + percent-of-plan) | component (transform) | transform | New business logic; building blocks (`diffMinutes`, `requiredBreakMinutes`, `a.hours.source`) all pre-exist and are reused, but the comparison itself is new |
| `ReportsChartTrend.vue` — `<3 months` visibility gate | component (transform) | transform | D-04's "hide entirely" rule has a spiritual precedent in Phase 2's empty-state suppression (D-10 there) but no directly copyable code |
| Tooltip clamping math (D-07) | shared logic (all 3 charts) | transform | `WorktimeChart.vue`'s existing tooltip is explicitly unclamped and documented in CONTEXT.md as a pitfall to fix, not copy |

## Metadata

**Analog search scope:** `frontend/src/components/`, `frontend/src/views/`, `frontend/src/utils/`, `frontend/src/api/`, `frontend/src/toast.js`
**Files scanned:** `WorktimeChart.vue`, `WorktimeTable.vue`, `ReportsView.vue`, `WorktimeView.vue`, `ProvidersView.vue`, `HistoryView.vue` (color tokens only), `utils/hours.js`, `utils/time.js`, `utils/provider.js`, `api/index.js`, `toast.js`
**Pattern extraction date:** 2026-07-17
