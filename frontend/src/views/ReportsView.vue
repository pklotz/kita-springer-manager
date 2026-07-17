<template>
  <div>
    <div class="flex items-center gap-3 mb-6">
      <button @click="$router.back()" class="p-2 rounded-lg hover:bg-gray-200 transition-colors">
        <ArrowLeft class="w-5 h-5" />
      </button>
      <h2 class="text-xl font-semibold">Auswertung</h2>
    </div>

    <div class="bg-white rounded-xl border border-gray-100 shadow-sm p-3 mb-3 space-y-3">
      <!-- Row 1: preset chips -->
      <div class="flex flex-wrap gap-2">
        <button v-for="p in presets" :key="p.key" type="button" @click="applyPreset(p.key)"
          :class="[
            'px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
            activePreset === p.key
              ? 'bg-brand-500 text-white border-brand-500'
              : 'bg-gray-100 text-gray-600 border-gray-200 hover:bg-gray-200',
          ]"
          :aria-pressed="activePreset === p.key">
          {{ p.label }}
        </button>
      </div>

      <!-- Row 2: Von / Bis month selects -->
      <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
        <div class="flex items-center gap-1.5">
          <label class="text-sm text-gray-500">Von</label>
          <select v-model="fromMonth" @change="onFromMonthChange"
            class="min-w-[8.5rem] rounded-lg border border-gray-200 px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500">
            <option v-for="m in monthOptions" :key="m.key" :value="m.key">{{ m.label }}</option>
          </select>
        </div>
        <div class="flex items-center gap-1.5">
          <label class="text-sm text-gray-500">Bis</label>
          <select v-model="toMonth" @change="onToMonthChange"
            class="min-w-[8.5rem] rounded-lg border border-gray-200 px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500">
            <option v-for="m in monthOptions" :key="m.key" :value="m.key">{{ m.label }}</option>
          </select>
        </div>
      </div>

      <!-- Row 3: Träger / Kita selects -->
      <div class="flex gap-2 flex-wrap">
        <select v-model="providerFilter" @change="onProviderFilterChange"
          class="flex-1 min-w-[10ch] rounded-lg border border-gray-200 px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500">
          <option value="">Alle Träger</option>
          <option v-for="p in providersInRange" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <select v-model="kitaFilter"
          class="flex-1 min-w-[10ch] rounded-lg border border-gray-200 px-2 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-brand-500">
          <option value="">Alle Kitas</option>
          <option v-for="k in kitasInRange" :key="k.id" :value="k.id">{{ k.name }}</option>
        </select>
      </div>
    </div>

    <!-- Initialer Ladezustand (UI-SPEC §5.1) — dieselbe grid-cols-4-Form wie
         die späteren Kennzahlen-Kacheln, mit animate-pulse statt Zahlen. -->
    <div v-if="initialLoading" class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3">
      <div class="grid grid-cols-4 gap-2">
        <div v-for="i in 4" :key="i" class="flex flex-col items-center sm:items-start gap-1 px-1 sm:px-3">
          <div class="h-2.5 w-10 bg-gray-100 rounded animate-pulse"></div>
          <div class="h-4 sm:h-7 w-12 bg-gray-100 rounded animate-pulse"></div>
        </div>
      </div>
    </div>

    <!-- Kennzahlen-Kopfzeile (D-05, TAB-01) — grid-cols-4 bleibt in jedem
         Zustand vierspaltig (D-07), nur Schriftgrösse/Padding/Gap/Trenner
         sind responsiv. refetching dimmt nur diese Card, nie die Filterleiste. -->
    <div v-else-if="considered.length > 0"
      class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3"
      :class="refetching ? 'opacity-50 pointer-events-none transition-opacity duration-150' : ''">
      <div class="grid grid-cols-4 gap-2 sm:divide-x sm:divide-gray-100">
        <div class="flex flex-col items-center sm:items-start text-center sm:text-left px-1 sm:px-3 min-w-0">
          <div class="text-[10px] sm:text-xs text-gray-500 truncate w-full">
            <span class="sm:hidden">Stunden</span><span class="hidden sm:inline">Total Stunden</span>
          </div>
          <div class="text-sm sm:text-2xl font-bold text-gray-800 tabular-nums truncate w-full">
            {{ formatHours(totalMin) || 0 }}<span class="text-[9px] sm:text-sm font-normal text-gray-400 ml-0.5">h</span>
          </div>
        </div>
        <div class="flex flex-col items-center sm:items-start text-center sm:text-left px-1 sm:px-3 min-w-0">
          <div class="text-[10px] sm:text-xs text-gray-500 truncate w-full">
            <span class="sm:hidden">Einsätze</span><span class="hidden sm:inline">Anzahl Einsätze</span>
          </div>
          <div class="text-sm sm:text-2xl font-bold text-gray-800 tabular-nums truncate w-full">
            {{ totalCount }}
          </div>
        </div>
        <div class="flex flex-col items-center sm:items-start text-center sm:text-left px-1 sm:px-3 min-w-0">
          <div class="text-[10px] sm:text-xs text-gray-500 truncate w-full">
            <span class="sm:hidden">Ø/Einsatz</span><span class="hidden sm:inline">Ø Stunden/Einsatz</span>
          </div>
          <div class="text-sm sm:text-2xl font-bold text-gray-800 tabular-nums truncate w-full">
            {{ formatHours(avgMin) || 0 }}<span class="text-[9px] sm:text-sm font-normal text-gray-400 ml-0.5">h</span>
          </div>
        </div>
        <div class="flex flex-col items-center sm:items-start text-center sm:text-left px-1 sm:px-3 min-w-0">
          <template v-if="kitaFilter">
            <div class="text-[10px] sm:text-xs text-gray-500 truncate w-full">
              <span class="sm:hidden">Anteil</span><span class="hidden sm:inline">Anteil am Volumen</span>
            </div>
            <div class="text-sm sm:text-2xl font-bold text-gray-800 tabular-nums truncate w-full">
              {{ sharePercent }}
            </div>
          </template>
          <template v-else>
            <div class="text-[10px] sm:text-xs text-gray-500 truncate w-full">
              <span class="sm:hidden">Kitas</span><span class="hidden sm:inline">Bespielte Kitas</span>
            </div>
            <div class="text-sm sm:text-2xl font-bold text-gray-800 tabular-nums truncate w-full">
              {{ kitaCount }}
            </div>
          </template>
        </div>
      </div>
      <p v-if="estimatedCount > 0" class="text-xs text-gray-500 border-t border-gray-100 mt-2 pt-2">
        {{ bookedCount }} von {{ totalCount }} {{ totalCount === 1 ? 'Einsatz' : 'Einsätzen' }} gebucht · {{ estimatedCount }} aus Planzeiten geschätzt
      </p>
    </div>

    <!-- Leerzustand (FILT-06, D-10): Präzedenzregel — ist providerFilter ODER
         kitaFilter gesetzt, gilt IMMER Variante B, auch wenn der ungefilterte
         Zeitraum ebenfalls leer wäre. Die Filterleiste bleibt immer sichtbar. -->
    <div v-else class="text-center py-12 sm:py-16"
      :class="refetching ? 'opacity-50 pointer-events-none transition-opacity duration-150' : ''">
      <template v-if="providerFilter || kitaFilter">
        <p class="text-sm font-semibold text-gray-600 mb-1">Keine Treffer für diese Filter</p>
        <p class="text-sm text-gray-400 mb-4">Für {{ filterLabel }} liegen im gewählten Zeitraum keine Einsätze vor.</p>
        <button type="button" @click="resetFilters"
          class="text-sm font-medium text-brand-500 hover:text-brand-600 underline underline-offset-2">
          Filter zurücksetzen
        </button>
      </template>
      <template v-else>
        <p class="text-sm font-semibold text-gray-600 mb-1">Keine Einsätze in diesem Zeitraum</p>
        <p class="text-sm text-gray-400 mb-4">Für {{ rangeLabel }} sind keine Einsätze erfasst.</p>
        <button type="button" @click="applyPreset('last12')"
          class="text-sm font-medium text-brand-500 hover:text-brand-600 underline underline-offset-2">
          Letzte 12 Monate anzeigen
        </button>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'
import dayjs from 'dayjs'
import 'dayjs/locale/de'
import { assignmentsApi, providersApi, kitasApi } from '../api'
import { effectiveProvider } from '../utils/provider'
import { assignmentHours } from '../utils/hours'
import { formatHours } from '../utils/time'

dayjs.locale('de')

const route = useRoute()
const router = useRouter()

// Befüllt erst in Task 2 (Range-scoped Daten-Laden) — hier bereits deklariert,
// damit monthOptions (unten) ohne ReferenceError auswerten kann.
const assignments = ref([])
const providers = ref([])
const kitas = ref([])

// UI-SPEC §5: initialLoading trägt das einmalige Skeleton beim ersten Mount,
// refetching dimmt (in Plan 04) den Kennzahlen-Bereich bei jedem weiteren
// Range-/Filter-Wechsel — die Filterleiste selbst ist nie gedimmt.
const initialLoading = ref(true)
const refetching = ref(false)

// Persist Träger-/Kita-Filter in der URL wie in HistoryView.vue.
const providerFilter = ref(route.query.provider || '')
const kitaFilter = ref(route.query.kita || '')

const PRESET_KEYS = ['thisYear', 'last12', 'lastYear']
const MONTH_RE = /^\d{4}-\d{2}$/
const isValidMonthKey = (v) => typeof v === 'string' && MONTH_RE.test(v) && dayjs(v + '-01').isValid()

const presets = [
  { key: 'thisYear', label: 'Dieses Jahr' },
  { key: 'last12', label: 'Letzte 12 Monate' },
  { key: 'lastYear', label: 'Letztes Jahr' },
]

const presetRange = (key) => {
  if (key === 'thisYear') {
    return { from: dayjs().startOf('year').format('YYYY-MM'), to: dayjs().format('YYYY-MM') }
  }
  if (key === 'last12') {
    // 11 = inklusive aktueller Monat ergibt 12 Monate.
    return { from: dayjs().subtract(11, 'month').format('YYYY-MM'), to: dayjs().format('YYYY-MM') }
  }
  if (key === 'lastYear') {
    return {
      from: dayjs().subtract(1, 'year').startOf('year').format('YYYY-MM'),
      to: dayjs().subtract(1, 'year').endOf('year').format('YYYY-MM'),
    }
  }
  return null
}

// Init aus der URL (FILT-05), mit Whitelist-/Format-Validierung (T-02-05) —
// ungültige oder fremde Werte fallen auf den D-02-Default ("Dieses Jahr") zurück.
const activePresetFromQuery = PRESET_KEYS.includes(route.query.preset) ? route.query.preset : null
const fromValid = isValidMonthKey(route.query.from)
const toValid = isValidMonthKey(route.query.to)

let initFrom, initTo, initPreset
if (fromValid && toValid) {
  initFrom = route.query.from
  initTo = route.query.to
  initPreset = activePresetFromQuery
} else {
  initPreset = activePresetFromQuery || 'thisYear'
  const r = presetRange(initPreset)
  initFrom = r.from
  initTo = r.to
}

const fromMonth = ref(initFrom)
const toMonth = ref(initTo)
const activePreset = ref(initPreset)

// Wird auch vom Empty-State-CTA (Plan 04, Variante A: "Letzte 12 Monate
// anzeigen") aufgerufen — Signatur (ein Preset-Key) ist deshalb bindend.
const applyPreset = (key) => {
  activePreset.value = key
  const r = presetRange(key)
  fromMonth.value = r.from
  toMonth.value = r.to
}

// Zwei dedizierte Change-Handler statt eines generischen watch, damit bei
// einer ungültigen Range (Bis vor Von) immer der zuletzt bediente Select
// stehen bleibt (D-04). Feuern nur bei echter Benutzerinteraktion mit dem
// <select> (nativer change-Event) — programmatisches Setzen via applyPreset
// löst hier nichts aus.
const onFromMonthChange = () => {
  activePreset.value = null
  if (toMonth.value < fromMonth.value) toMonth.value = fromMonth.value
}
const onToMonthChange = () => {
  activePreset.value = null
  if (toMonth.value < fromMonth.value) fromMonth.value = toMonth.value
}

// D-04 (Claude's Discretion): Untergrenze = kleinster Wert aus Januar
// (aktuelles Jahr − 2), dem aktuell gesetzten fromMonth und dem frühesten
// geladenen Monat (letzterer trägt erst nach Task 2 etwas bei).
const monthOptions = computed(() => {
  const currentMonthKey = dayjs().format('YYYY-MM')
  // Jahr direkt um zwei verringert (nicht per dayjs-subtract-Aufruf auf
  // Jahresebene) — dient nur der Select-Untergrenze (D-04), nicht dem
  // API-Lade-Fenster (D-03 bleibt exakt range-genau, siehe loadAssignments).
  const yearMinus2Jan = dayjs().year(dayjs().year() - 2).startOf('year').format('YYYY-MM')
  let earliestLoaded = null
  for (const a of assignments.value) {
    const key = a.date.slice(0, 7)
    if (earliestLoaded === null || key < earliestLoaded) earliestLoaded = key
  }
  const candidates = [yearMinus2Jan, fromMonth.value, earliestLoaded].filter(Boolean)
  const lowerBound = candidates.reduce((min, v) => (v < min ? v : min), candidates[0])

  const options = []
  let cursor = currentMonthKey
  while (cursor >= lowerBound) {
    options.push({ key: cursor, label: dayjs(cursor + '-01').format('MMMM YYYY') })
    cursor = dayjs(cursor + '-01').subtract(1, 'month').format('YYYY-MM')
  }
  return options
})

// Menschenlesbare Range für den Leerzustand Variante A (Plan 04).
const rangeLabel = computed(() => {
  if (activePreset.value === 'thisYear') return dayjs().format('YYYY')
  if (activePreset.value === 'lastYear') return dayjs().subtract(1, 'year').format('YYYY')
  if (fromMonth.value === toMonth.value) return dayjs(fromMonth.value + '-01').format('MMM YYYY')
  return dayjs(fromMonth.value + '-01').format('MMM YYYY') + ' – ' + dayjs(toMonth.value + '-01').format('MMM YYYY')
})

// Assignments mit effektivem Träger anreichern (CALC-04-Fallback über die
// Kita), dann filtern/gruppieren — nicht den provider_id-only-Bug aus
// HistoryView.vue kopieren, der manuelle Einsätze aus dem Träger-Filter
// fallen lässt.
const enriched = computed(() =>
  assignments.value.map(a => ({
    ...a,
    provider: effectiveProvider(a, kitas.value, providers.value) || a.provider || null,
  })),
)

const today = dayjs().format('YYYY-MM-DD')

// CALC-05: freie Tage und Zukunfts-Einsätze fliessen nicht in die Auswertung
// ein. Bewusst `<=`, nicht `<` — heutige Einsätze zählen mit (Unterschied zu
// HistoryView.vue Zeile 154, das den strikten Vergleich nutzt; massgeblich
// ist WorktimeView.vue Zeile 121 mit `<=`). Bewusst OHNE eine Bedingung auf
// Ist-Zeiten: die Auswertung muss ungebuchte Einsätze einschliessen und über
// assignmentHours schätzen (CALC-02/CALC-03), sonst wären beide tot.
// assignmentHours wird hier genau EINMAL pro Einsatz berechnet und als
// `hours` angehängt — alle Kennzahlen-Computeds lesen nur noch `a.hours`.
const consideredAll = computed(() =>
  enriched.value
    .filter(a => a.status !== 'free' && a.date <= today)
    .map(a => ({ ...a, hours: assignmentHours(a) })),
)

// Kachel-Basis: consideredAll zusätzlich mit den aktiven Träger-/Kita-Filtern.
const considered = computed(() => {
  let list = consideredAll.value
  if (providerFilter.value) list = list.filter(a => a.provider?.id === providerFilter.value)
  if (kitaFilter.value) list = list.filter(a => a.kita_id === kitaFilter.value)
  return list
})

// Kennzahlen (D-05, TAB-01).
const totalMin = computed(() => considered.value.reduce((sum, a) => sum + a.hours.minutes, 0))
const totalCount = computed(() => considered.value.length)
const avgMin = computed(() => (totalCount.value ? Math.round(totalMin.value / totalCount.value) : 0))
const kitaCount = computed(() => new Set(considered.value.map(a => a.kita_id).filter(Boolean)).size)

// Herkunft (CALC-03) — bookedCount + estimatedCount === totalCount, da
// assignmentHours immer genau eine der beiden Quellen liefert.
const bookedCount = computed(() => considered.value.filter(a => a.hours.source === 'booked').length)
const estimatedCount = computed(() => considered.value.filter(a => a.hours.source === 'estimated').length)

// Anteil am Gesamtvolumen (D-06): Zähler ist das gefilterte totalMin, Nenner
// ist die Stundensumme über consideredAll OHNE Träger-/Kita-Filter — der
// Nenner hängt allein am Zeitraum, nicht an den aktiven Filtern.
const sharePercent = computed(() => {
  const denominator = consideredAll.value.reduce((sum, a) => sum + a.hours.minutes, 0)
  if (!denominator) return '0%'
  const percent = Math.round((totalMin.value / denominator) * 100)
  if (percent === 0 && totalMin.value > 0) return '<1%'
  return `${percent}%`
})

// Träger-Select: nur Träger mit Einsätzen im geladenen Zeitraum (Muster
// providersInMonth aus WorktimeView.vue).
const providersInRange = computed(() => {
  const ids = new Set(enriched.value.map(a => a.provider?.id).filter(Boolean))
  return providers.value.filter(p => ids.has(p.id))
})

// Kita-Select (D-09, FILT-04): nur Kitas mit mindestens einem Einsatz im
// Zeitraum, bei gesetztem providerFilter zusätzlich auf dessen Träger
// beschränkt. Ändert sich mit Range und Träger-Filter.
const kitasInRange = computed(() => {
  const seen = new Map()
  for (const a of enriched.value) {
    if (!a.kita?.name || !a.kita_id) continue
    if (providerFilter.value && a.provider?.id !== providerFilter.value) continue
    if (!seen.has(a.kita_id)) {
      seen.set(a.kita_id, { id: a.kita_id, name: a.kita.name })
    }
  }
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name))
})

// D-08-Kaskade, beide Richtungen entkoppelt damit sie sich nicht gegenseitig
// auslösen: der Kita-Reset läuft nur im Change-Handler des Träger-Selects
// (echte Benutzeraktion), das Träger-Nachziehen läuft in einem watch auf
// kitaFilter, der bei leerem Wert (auch beim programmatischen Reset) sofort
// zurückkehrt.
const onProviderFilterChange = () => {
  kitaFilter.value = ''
}

watch(kitaFilter, (kitaId) => {
  if (!kitaId) return
  const kita = kitas.value.find(k => k.id === kitaId)
  if (kita?.provider_id) providerFilter.value = kita.provider_id
})

// Leerzustand Variante B (FILT-06, D-10): benennt die aktiven Filter mit
// ihren Klartext-Namen für die Body-Copy "Für {filterLabel} liegen …".
const filterLabel = computed(() => {
  const providerName = providerFilter.value
    ? providers.value.find(p => p.id === providerFilter.value)?.name || ''
    : ''
  const kitaName = kitaFilter.value
    ? kitas.value.find(k => k.id === kitaFilter.value)?.name || ''
    : ''
  if (providerName && kitaName) return `${providerName} · ${kitaName}`
  return providerName || kitaName
})

// Leerzustand-CTA Variante B: setzt ausschliesslich die Träger-/Kita-Filter
// zurück — Zeitraum und Chip-Zustand bleiben unangetastet (UI-SPEC §6).
const resetFilters = () => {
  providerFilter.value = ''
  kitaFilter.value = ''
}

watch([fromMonth, toMonth, activePreset, providerFilter, kitaFilter], ([from, to, preset, provider, kita]) => {
  router.replace({
    query: {
      ...route.query,
      from,
      to,
      preset: preset || undefined,
      provider: provider || undefined,
      kita: kita || undefined,
    },
  })
}, { immediate: true })

// D-03: exakt die Range-Grenzen laden, kein pauschales Fenster. Der Bis-Monat
// muss vollständig enthalten sein — toMonth + '-01' würde den Rest des
// Monats abschneiden.
const dateRange = () => ({
  from: fromMonth.value + '-01',
  to: dayjs(toMonth.value + '-01').endOf('month').format('YYYY-MM-DD'),
})

// Last-request-wins: jeder Fetch merkt sich seinen reqId vor dem await und
// schreibt das Ergebnis nur, wenn er noch der aktuellste ist (T-02-08).
let reqId = 0
const loadAssignments = async () => {
  const { from, to } = dateRange()
  const id = ++reqId
  try {
    const data = await assignmentsApi.list(from, to)
    if (id === reqId) assignments.value = data
  } finally {
    if (id === reqId) refetching.value = false
  }
}

onMounted(async () => {
  try {
    const [, providersData, kitasData] = await Promise.all([
      loadAssignments(),
      providersApi.list(),
      kitasApi.list(),
    ])
    providers.value = providersData
    kitas.value = kitasData
  } finally {
    initialLoading.value = false
  }
})

// Nachladen bei Range-Wechsel: NUR assignments, providers/kitas ändern sich
// nicht mit der Range (kein erneuter Fetch, D-03).
watch([fromMonth, toMonth], () => {
  refetching.value = true
  loadAssignments()
})
</script>
