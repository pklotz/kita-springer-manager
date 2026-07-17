# Phase 2: Auswertung — Grundlage, Navigation & Filter - Pattern Map

**Mapped:** 2026-07-16
**Files analyzed:** 6 (3 new, 3 modified)
**Analogs found:** 6 / 6 (KPI tile grid has no exact analog — composed from 3 partial analogs, see "No Analog Found")

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|-----------------|---------------|
| `frontend/src/views/ReportsView.vue` | view (component) | request-response | `frontend/src/views/HistoryView.vue` | exact (filter+URL-sync+empty-state view) |
| `frontend/src/utils/hours.js` | utility | transform | `frontend/src/utils/time.js` | exact (pure-function utility module) |
| `frontend/src/utils/provider.js` | utility | transform | `frontend/src/views/WorktimeView.vue` (lines 88-98) | exact (source of the extraction) |
| `frontend/src/router/index.js` | route config | request-response | itself (existing route table) | exact |
| `frontend/src/views/CalendarView.vue` (modify) | component | request-response | itself (existing `/history` RouterLink, lines 16-19) | exact |
| `frontend/src/views/WorktimeView.vue` (modify) | view | request-response | itself (inline `effectiveProvider`, lines 88-98) | exact — becomes an import site |

## Pattern Assignments

### `frontend/src/views/ReportsView.vue` (view, request-response)

**Primary analog:** `frontend/src/views/HistoryView.vue`
**Secondary analog:** `frontend/src/views/WorktimeView.vue` (month-select + provider-filter + data-augmentation pattern)

**Imports pattern** (`HistoryView.vue` lines 97-109):
```javascript
import { ref, computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, ArrowRight, Clock, Search } from 'lucide-vue-next'
import dayjs from 'dayjs'
import 'dayjs/locale/de'
import { assignmentsApi } from '../api'
import {
  diffMinutes, formatHours, formatHm, netWorkMinutes, breakMinutes,
  grossWorkMinutes, requiredBreakMinutes,
} from '../utils/time'
import AssignmentForm from '../components/AssignmentForm.vue'

dayjs.locale('de')
```
For `ReportsView.vue`, swap the icon imports for `ArrowLeft, BarChart3` (per UI-SPEC §1/§8 — `BarChart3` is used on the Calendar nav button, `ArrowLeft` on the Reports header), add `providersApi, kitasApi` alongside `assignmentsApi`, and import from the two new util modules instead of `time.js` icons/helpers directly:
```javascript
import { assignmentsApi, providersApi, kitasApi } from '../api'
import { formatHours } from '../utils/time'
import { assignmentHours } from '../utils/hours'
import { effectiveProvider } from '../utils/provider'
```

**Header pattern** (`HistoryView.vue` lines 3-8, byte-identical to UI-SPEC §1):
```html
<div class="flex items-center gap-3 mb-6">
  <button @click="$router.back()" class="p-2 rounded-lg hover:bg-gray-200 transition-colors">
    <ArrowLeft class="w-5 h-5" />
  </button>
  <h2 class="text-xl font-semibold">Historie</h2>
</div>
```
Copy verbatim, replace title text `Historie` → `Auswertung`.

**URL query-param filter sync pattern** (`HistoryView.vue` lines 119-133 — this is THE canonical example the task asked to locate):
```javascript
// Persist filters in URL so $router.back() from a detail page restores them.
const providerFilter = ref(route.query.provider || '')
const kitaFilter = ref(route.query.kita || '')
const query = ref(route.query.q || '')

watch([providerFilter, kitaFilter, query], ([provider, kita, q]) => {
  router.replace({
    query: {
      ...route.query,
      provider: provider || undefined,
      kita: kita || undefined,
      q: q || undefined,
    },
  })
})
```
`ReportsView.vue` extends this with `fromMonth`, `toMonth`, and `activePreset` in the same `watch` array — `undefined` values are dropped from the query string by `vue-router`, which is why `provider: provider || undefined` (not `''`) is the idiom to copy. A second precedent for month-in-URL specifically is `WorktimeView.vue` lines 84-111 and `CalendarView.vue` lines 74-80 (`route.query.month` read on init via `dayjs(...).isValid()` guard, `router.replace({ query: { month: ... } })` on change) — use `CalendarView.vue`'s `isValid()` guard style if validating month-string query params defensively.

**Filter-list-derived-from-data pattern** (`HistoryView.vue` lines 158-176 — exactly `kitasInHistory`/`providersInHistory`, the D-09 precedent named in context):
```javascript
const providersInHistory = computed(() => {
  const seen = new Map()
  for (const a of pastAssignments.value) {
    if (a.provider?.name && a.provider_id && !seen.has(a.provider_id)) {
      seen.set(a.provider_id, { id: a.provider_id, name: a.provider.name })
    }
  }
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name))
})

const kitasInHistory = computed(() => {
  const seen = new Map()
  for (const a of pastAssignments.value) {
    if (a.kita?.name && a.kita_id && !seen.has(a.kita_id)) {
      seen.set(a.kita_id, { id: a.kita_id, name: a.kita.name })
    }
  }
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name))
})
```
Rename to `kitasInRange` (per UI-SPEC §2 Row 3) and rebuild from `effectiveProvider(a)`-augmented assignments (per CALC-04 fallback — do **not** copy `HistoryView.vue`'s bug of filtering on raw `a.provider_id` only; that bug is explicitly out of scope to fix in `HistoryView.vue` itself, but `ReportsView.vue` must not inherit it — use the `WorktimeView.vue` augmentation pattern below instead).

**Data augmentation + filter pattern** (`WorktimeView.vue` lines 88-98, 117-125, 141-149 — "enrich then filter"):
```javascript
const effectiveProvider = (a) => {
  let pid = a.provider_id
  if (!pid) {
    const kita = kitas.value.find(k => k.id === a.kita_id)
    pid = kita?.provider_id || ''
  }
  if (!pid) return null
  return providers.value.find(p => p.id === pid) || null
}

// Augment each assignment with its effective provider so downstream logic
// (filter, group, break validation) works uniformly.
const recorded = computed(() =>
  assignments.value
    .filter(a => a.status !== 'free' && a.date <= today && (a.actual_start_time || a.actual_end_time))
    .map(a => ({ ...a, provider: effectiveProvider(a) || a.provider || null })),
)

const providersInMonth = computed(() => {
  const ids = new Set(itemsOfMonth.value.map(a => a.provider?.id).filter(Boolean))
  return providers.value.filter(p => ids.has(p.id))
})

const filteredItems = computed(() => {
  if (!filterProvider.value) return itemsOfMonth.value
  return itemsOfMonth.value.filter(a => a.provider?.id === filterProvider.value)
})
```
`ReportsView.vue` imports `effectiveProvider` from the new `utils/provider.js` instead of redefining it inline (that's the entire point of the extraction). The `.filter(...).map(a => ({ ...a, provider: effectiveProvider(a) || a.provider || null }))` shape is the template for building the range-filtered, provider-enriched assignment list that both the KPI computeds and `kitasInRange` read from.

**Data loading pattern** (`WorktimeView.vue` lines 197-209 — `Promise.all` with three endpoints, exactly what CONTEXT.md's "Established Patterns" section calls for):
```javascript
onMounted(async () => {
  [assignments.value, providers.value, kitas.value] = await Promise.all([
    assignmentsApi.list(
      dayjs().subtract(2, 'year').format('YYYY-MM-DD'),
      today,
    ),
    providersApi.list(),
    kitasApi.list(),
  ])
  if (!availableMonths.value.find(m => m.key === selectedMonth.value) && availableMonths.value.length) {
    selectedMonth.value = availableMonths.value[0].key
  }
})
```
Per D-03, `ReportsView.vue` must NOT hardcode the `dayjs().subtract(2, 'year')` window — it re-fetches `assignmentsApi.list(from, to)` with the exact range bounds on every range/filter change (not just on mount). Keep the `Promise.all([assignmentsApi.list(from, to), providersApi.list(), kitasApi.list()])` shape for the initial load, then add a `watch([fromMonth, toMonth], async () => { assignments.value = await assignmentsApi.list(from, to) })` (or equivalent re-fetch function called from both `onMounted` and the range watcher) — see UI-SPEC §5 for the loading-state treatment (`opacity-50 pointer-events-none transition-opacity duration-150` dimming, "last request wins").

**Empty-state pattern** (`HistoryView.vue` line 30-32 / `WorktimeView.vue` lines 32-37 — the `text-center text-gray-400 py-16` convention UI-SPEC §6 explicitly extends):
```html
<div v-if="months.length === 0" class="text-center text-gray-400 py-16">
  {{ pastAssignments.length === 0 ? 'Keine vergangenen Einsätze' : 'Keine Treffer für diese Filter' }}
</div>
```
```html
<!-- WorktimeView.vue two-tier empty state (no data at all vs filtered-empty) -->
<div v-if="!availableMonths.length" class="text-center text-gray-400 py-16">
  Noch keine erfassten Einsätze
</div>
<div v-else-if="!filteredItems.length" class="text-center text-gray-400 py-12">
  Keine Einsätze in diesem Monat{{ filterProvider ? ' für diesen Träger' : '' }}
</div>
```
This is the exact "ternary on which zero-state applies" shape that Variant A vs Variant B (D-10) generalizes — `WorktimeView.vue`'s two-branch `v-if`/`v-else-if` is the closer analog of the two since Phase 2 also has two distinct empty variants with different copy, not just one string swap. UI-SPEC §6 adds a heading + CTA `<button>` on top of this base — no existing analog for the CTA-with-recovery-action part; that is new interaction surface, follow UI-SPEC §6 literally.

**Card container pattern** (used for both filter bar and KPI tile card — `HistoryView.vue` line 10, `WorktimeChart.vue` line 2):
```html
<div class="bg-white rounded-xl border border-gray-100 shadow-sm p-3 mb-3 space-y-2">
```
UI-SPEC §2 uses `space-y-3` instead of `space-y-2` (explicitly deviates from `HistoryView.vue`'s 8px row gap to 12px — documented in UI-SPEC as intentional, not an oversight) — use `space-y-3` for the new filter bar, not `space-y-2`.

---

### `frontend/src/utils/hours.js` (utility, transform)

**Analog:** `frontend/src/utils/time.js` (module style) — this file provides ALL the arithmetic building blocks; `hours.js` is described in CONTEXT.md as "ein dünner Wrapper darüber, keine neue Arithmetik" (a thin wrapper, no new arithmetic).

**Module style pattern** (`time.js` lines 1-18, 33-43 — plain named exports, one-line doc comment per function, no default export, no class):
```javascript
// diffMinutes returns the difference between two HH:MM strings in minutes.
// Handles overnight spans (end < start → +24h). Returns 0 if either value is missing.
export function diffMinutes(start, end) {
  if (!start || !end) return 0
  const [sh, sm] = start.split(':').map(Number)
  const [eh, em] = end.split(':').map(Number)
  let mins = (eh * 60 + em) - (sh * 60 + sm)
  if (mins < 0) mins += 24 * 60
  return mins
}

// netWorkMinutes returns net working time: (end − start) − breakMin.
export function netWorkMinutes(start, breakMin, end) {
  if (!start || !end) return 0
  return Math.max(0, diffMinutes(start, end) - (breakMin || 0))
}

// grossWorkMinutes returns total elapsed time between start and end, regardless
// of break. Used to derive the legal minimum-break threshold.
export function grossWorkMinutes(start, end) {
  return diffMinutes(start, end)
}

// requiredBreakMinutes returns max(legal, provider default) for a given shift.
export function requiredBreakMinutes(grossMin, providerMin = 0) {
  return Math.max(legalMinBreakMinutes(grossMin), providerMin || 0)
}
```
`hours.js` composes these directly — per CONTEXT.md line 84: "`netWorkMinutes(start, break, end)` für den Ist-Fall, `diffMinutes(start, end)` minus `requiredBreakMinutes(grossWorkMinutes(...), provider.min_break_minutes)` für den Plan-Fallback." Expected shape (function name inferred from CALC-01…05 requirements, not locked in CONTEXT.md — reasonable inference from "Stunden pro Einsatz ... mit Herkunfts-Flag"):
```javascript
import { netWorkMinutes, diffMinutes, grossWorkMinutes, requiredBreakMinutes } from './time'

// assignmentHours returns { minutes, source } for one assignment: real
// actual-time net minutes when booked, otherwise a planned-time estimate
// (gross minus required break) with source flagged as estimated.
export function assignmentHours(a) {
  const hasActual = a.actual_start_time || a.actual_end_time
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
The `hasActual` check mirrors `HistoryView.vue` line 137 (`const hasActual = (a) => a.actual_start_time || a.actual_end_time`) — reuse that exact predicate shape.

**Do not duplicate:** `formatHours`, `formatHm`, `legalMinBreakMinutes`, `breakMinutes` stay in `time.js` and are imported where needed, per the "Vorbild und Referenz (nicht ändern)" instruction — `hours.js` must not redefine or re-export them.

---

### `frontend/src/utils/provider.js` (utility, transform)

**Analog:** `frontend/src/views/WorktimeView.vue` lines 88-98 — direct extraction source, named in `CONTEXT.md`'s "Reusable Assets" and `canonical_refs`.

**Source code to extract verbatim** (`WorktimeView.vue` lines 88-98):
```javascript
// Assignment.provider_id is sometimes empty (manual entries); fall back to the
// Kita's provider so grouping/filtering still works.
const effectiveProvider = (a) => {
  let pid = a.provider_id
  if (!pid) {
    const kita = kitas.value.find(k => k.id === a.kita_id)
    pid = kita?.provider_id || ''
  }
  if (!pid) return null
  return providers.value.find(p => p.id === pid) || null
}
```
This is a closure over `kitas.value`/`providers.value` (component refs) — as a standalone module function it must take those as explicit parameters instead of closing over refs. Recommended signature change (keeps call-site behavior identical, matches `closures.js`'s pure-function-with-explicit-args style):
```javascript
// effectiveProvider resolves an assignment's provider: its own provider_id,
// or (for manual entries where provider_id is empty) its Kita's provider_id.
// kitas/providers are plain arrays (unwrap .value at the call site).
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
Call sites become `effectiveProvider(a, kitas.value, providers.value)` in both `WorktimeView.vue` (replacing the inline definition, lines 88-98 deleted, lines 90, 124 call sites updated) and the new `ReportsView.vue`. **Constraint from CONTEXT.md line 68/99: "Verhalten muss identisch bleiben" — do not change the null-fallback semantics (`pid` empty string vs `null` return) when extracting.**

**Module style pattern** (`utils/closures.js` — the other existing tiny single-purpose util module, precedent for a one-function file):
```javascript
export const closureLabel = (c) => {
  if (c.type === 'springerin') return 'Urlaub'
  if (c.type === 'provider') return 'Schliesstag Träger'
  if (c.type === 'kita') return 'Schliesstag Kita'
  return c.type
}
```
Either `export function` (time.js style) or `export const ... = (...) =>` (closures.js style) is acceptable — both exist in the codebase; prefer matching `time.js`'s `export function` since `provider.js` sits alongside it conceptually (both consumed by `ReportsView.vue`/`WorktimeView.vue`).

---

### `frontend/src/router/index.js` (route config)

**Analog:** itself — existing route table, byte-identical pattern for every entry.

**Full current file** (6 lines of routes, all lazy):
```javascript
import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', component: () => import('../views/CalendarView.vue') },
  { path: '/assignments/:id', component: () => import('../views/AssignmentView.vue') },
  { path: '/history', component: () => import('../views/HistoryView.vue') },
  { path: '/worktime', component: () => import('../views/WorktimeView.vue') },
  { path: '/providers', component: () => import('../views/ProvidersView.vue') },
  { path: '/settings', component: () => import('../views/SettingsView.vue') },
]

export default createRouter({
  history: createWebHistory(),
  routes,
})
```
Add one entry, matching the existing style exactly (no meta fields, no name, no guards on any route):
```javascript
{ path: '/reports', component: () => import('../views/ReportsView.vue') },
```
Insertion point: after `/history` (both are "view past data" entries, grouped per UI-SPEC §8's nav-entry ordering rationale), before `/worktime`.

---

### `frontend/src/views/CalendarView.vue` (modify — nav entry)

**Analog:** itself — the existing `/history` `RouterLink` immediately preceding the insertion point.

**Exact insertion site** (lines 16-19, inside the `flex gap-2 flex-wrap` action row at line 15):
```html
<RouterLink to="/history"
  class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors">
  <History class="w-4 h-4" /> Historie
</RouterLink>
```
New sibling to insert directly after it (per UI-SPEC §8 — same neutral styling, deliberately not brand-colored, `BarChart3` icon distinct from `History`):
```html
<RouterLink to="/reports"
  class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors">
  <BarChart3 class="w-4 h-4" /> Auswertung
</RouterLink>
```
**Import change required** (`CalendarView.vue` line 51):
```javascript
import { Plus, CalendarOff, Repeat, History } from 'lucide-vue-next'
```
becomes:
```javascript
import { Plus, CalendarOff, Repeat, History, BarChart3 } from 'lucide-vue-next'
```
No `<script>` logic changes needed beyond the import — this is a static nav link, no new refs/computeds/handlers.

---

### `frontend/src/views/WorktimeView.vue` (modify — consume extracted util)

**Analog:** itself (before/after diff).

**Remove** (lines 88-98, the inline definition being extracted):
```javascript
// Assignment.provider_id is sometimes empty (manual entries); fall back to the
// Kita's provider so grouping/filtering still works.
const effectiveProvider = (a) => {
  let pid = a.provider_id
  if (!pid) {
    const kita = kitas.value.find(k => k.id === a.kita_id)
    pid = kita?.provider_id || ''
  }
  if (!pid) return null
  return providers.value.find(p => p.id === pid) || null
}
```

**Add import** (near line 73, alongside the existing `utils/time` import):
```javascript
import { effectiveProvider } from '../utils/provider'
```

**Update call sites** (lines 90, 124 — both need the explicit `.value` args now that it's a pure function, not a closure):
```javascript
// line 90 was: (nothing — was the definition itself, now deleted)
// line 124 was:
.map(a => ({ ...a, provider: effectiveProvider(a) || a.provider || null })),
// becomes:
.map(a => ({ ...a, provider: effectiveProvider(a, kitas.value, providers.value) || a.provider || null })),
```
This is the one call site inside `recorded` (`WorktimeView.vue` line 124) that must be updated. No other call sites exist in `WorktimeView.vue` — confirmed by reading the full file; `effectiveProvider` is referenced only in its own definition (removed) and this one `.map()`.

---

## Shared Patterns

### URL-query-param filter/navigation state (applies to `ReportsView.vue`)
**Source:** `frontend/src/views/HistoryView.vue` lines 119-133 (filters), `frontend/src/views/CalendarView.vue` lines 74-80 (month, with `isValid()` guard), `frontend/src/views/WorktimeView.vue` lines 84-111 (month + filter + boolean flag combined)
```javascript
const selectedMonth = ref(route.query.month || dayjs().format('YYYY-MM'))
const filterProvider = ref(route.query.provider || '')
watch([selectedMonth, filterProvider, groupByProvider], ([m, provider, group]) => {
  router.replace({
    query: { ...route.query, month: m, provider: provider || undefined, group: group ? '1' : undefined },
  })
})
```
**Apply to:** `ReportsView.vue`'s `fromMonth`, `toMonth`, `activePreset`, `providerFilter`, `kitaFilter` — one combined `watch` array, `router.replace` with `...route.query` spread and `undefined` for empty/default values so they're omitted from the URL.

### Card container styling
**Source:** `frontend/src/views/HistoryView.vue` line 10, `frontend/src/components/WorktimeChart.vue` line 2
```html
<div class="bg-white rounded-xl border border-gray-100 shadow-sm p-3 ...">
```
**Apply to:** filter bar card and KPI tile card in `ReportsView.vue` (UI-SPEC §2, §4 already specify this exact class set).

### Empty-state text convention
**Source:** `frontend/src/views/HistoryView.vue` line 30, `frontend/src/views/WorktimeView.vue` lines 32-37
```html
<div class="text-center text-gray-400 py-16">...</div>
```
**Apply to:** base of both Variant A/B empty states in `ReportsView.vue` (UI-SPEC §6 extends this with heading + CTA button, not a full replacement).

### Data loading via Promise.all in onMounted
**Source:** `frontend/src/views/WorktimeView.vue` lines 197-205
```javascript
onMounted(async () => {
  [assignments.value, providers.value, kitas.value] = await Promise.all([
    assignmentsApi.list(from, to), providersApi.list(), kitasApi.list(),
  ])
})
```
**Apply to:** `ReportsView.vue`'s initial load — all three endpoints needed because provider-fallback resolution requires the Kita list (per CONTEXT.md "Established Patterns").

### Enrich-then-filter/group pattern
**Source:** `frontend/src/views/WorktimeView.vue` lines 117-125, 141-149
```javascript
const recorded = computed(() => assignments.value.filter(...).map(a => ({ ...a, provider: effectiveProvider(...) || a.provider || null })))
const filteredItems = computed(() => !filterProvider.value ? itemsOfMonth.value : itemsOfMonth.value.filter(a => a.provider?.id === filterProvider.value))
```
**Apply to:** `ReportsView.vue`'s core aggregation computed chain — range-filtered assignments → provider-enriched → provider/kita-filtered → KPI reduction. This is the "assignments mit effektivem Provider anreichern, dann filtern/gruppieren" pattern CONTEXT.md explicitly names.

### Pill/chip toggle styling
**Source:** `frontend/src/components/TransitModeToggle.vue` lines 1-19
```html
<button :class="['px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
  isSelected ? 'bg-brand-500 text-white border-brand-500' : 'bg-gray-100 text-gray-600 border-gray-200 hover:bg-gray-200']"
  :aria-pressed="isSelected">
```
**Apply to:** the three preset chips in `ReportsView.vue` Row 1 (UI-SPEC §2/§3 specify byte-for-byte this class set — single-select variant of `TransitModeToggle.vue`'s multi-select toggle).

### German user-facing strings, no i18n layer
**Source:** every view file (`Keine Treffer für diese Filter`, `Alle Träger`, `Alle Kitas`, etc.)
**Apply to:** all new copy in `ReportsView.vue` — verbatim strings are already locked in `02-UI-SPEC.md`'s Copywriting Contract table; no translation/formatting layer to route through.

## No Analog Found

| File/Section | Role | Data Flow | Reason |
|------|------|-----------|--------|
| KPI tile row (`grid-cols-4` 4-tile summary, `ReportsView.vue` §4) | component (inline template section) | transform/aggregate | No existing 4-column KPI/metric-tile grid exists anywhere in the codebase. Nearest partial analogs, each covering one aspect: `WorktimeTable.vue` lines 67-78 (`<tfoot>` totals row — single-row aggregate display, not a tile grid), `WorktimeChart.vue` lines 71-74 (`border-t border-gray-100 mt-2 pt-2` divider-plus-total-row — the exact divider pattern UI-SPEC §7 reuses for the provenance line), and `HistoryView.vue` lines 37-41 (`text-xs text-gray-500` inline metrics text — the closest existing "small aggregate numbers next to each other" precedent, though not a card/grid). UI-SPEC §4 already fully specifies the markup and classes for this section, so no further pattern search is needed — implement directly from the UI-SPEC contract. |
| Loading-state skeleton/dim treatment (`ReportsView.vue` §5) | component (inline template section) | transform | No existing skeleton-placeholder or opacity-dim-on-refetch pattern exists elsewhere in the app (other views show a blank/empty state during load, or don't handle the in-between state distinctly). UI-SPEC §5 fully specifies both the initial-mount skeleton markup and the subsequent-refetch dimming class (`opacity-50 pointer-events-none transition-opacity duration-150`) — implement directly from UI-SPEC, no codebase analog to copy from. |

## Metadata

**Analog search scope:** `frontend/src/views/`, `frontend/src/components/`, `frontend/src/utils/`, `frontend/src/router/`, `frontend/src/api/`
**Files scanned:** `HistoryView.vue`, `WorktimeView.vue`, `CalendarView.vue`, `router/index.js`, `utils/time.js`, `utils/closures.js`, `api/index.js`, `TransitModeToggle.vue`, `WorktimeChart.vue`, `WorktimeTable.vue`
**Pattern extraction date:** 2026-07-16
