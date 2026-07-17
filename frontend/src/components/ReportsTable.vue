<template>
  <div>
    <!-- Markup wird in Task 2 vervollständigt (Handy-Karten + Desktop-Tabelle). -->
  </div>
</template>

<script setup>
import { computed, reactive } from 'vue'
import { ChevronDown, ChevronRight } from 'lucide-vue-next'
import { aggregateReport } from '../utils/reportAggregate'
import { formatHours } from '../utils/time'

const props = defineProps({
  items: { type: Array, default: () => [] },
  kitas: { type: Array, default: () => [] },
  providers: { type: Array, default: () => [] },
})

// Einzige Datenbasis der Tabelle — keine eigene Re-Aggregation. `report.providers`
// ist bereits absteigend nach Stunden sortiert, je Träger `kitas` absteigend nach
// Einsätzen (siehe utils/reportAggregate.js, geteilt mit dem CSV-Export/Plan 05).
const report = computed(() => aggregateReport(props.items))

// Disclosure (D-10): reactive({}) keyed by providerId statt eines
// single-active-index-Refs — mehrere Trägerzeilen dürfen gleichzeitig offen
// sein, initial ist alles zu. Exaktes Muster aus ProvidersView.vue
// (expandedWarnings/toggleWarnings).
const expandedProviders = reactive({})
const toggleProvider = (id) => { expandedProviders[id] = !expandedProviders[id] }

// formatHours(0) liefert '' (dokumentierter Fallstrick in time.js) — für
// Zellen, in denen ein echter Nullwert von einer fehlenden Vergleichsbasis
// unterscheidbar bleiben muss, brauchen wir eine 0-sichere Variante.
const formatHoursSafe = (minutes) => {
  if (!minutes) return '0'
  return formatHours(minutes)
}

// hoursCell: '–' wenn kein Plan/Ist-Vergleich möglich ist (keine gebuchten
// Einsätze in der Gruppe, D-08), sonst 0-sicherer Stundenwert.
const hoursCell = (minutes, hasComparison) => (hasComparison ? formatHoursSafe(minutes) : '–')

// deviationText (D-08/D-12): '–' ohne Vergleichsbasis, sonst Stunden +
// Prozent mit explizitem Vorzeichen — die Aussage muss auch ohne Farbe tragen.
const deviationText = (row) => {
  if (!row.hasComparison) return '–'
  const sign = row.deviationMin < 0 ? '−' : '+'
  const planH = formatHoursSafe(row.planMin)
  const istH = formatHoursSafe(row.istMin)
  const devH = formatHoursSafe(Math.abs(row.deviationMin))
  const percent = row.planMin ? Math.round((Math.abs(row.deviationMin) / row.planMin) * 100) : 0
  return `${planH} h geplant · ${istH} h geleistet · ${sign}${devH} h (${sign}${percent}%)`
}

// deviationClass (D-12): Farbe nur als Verstärkung, nur wenn ein Vergleich
// überhaupt existiert — sonst bleibt die '–'-Zelle neutral.
const deviationClass = (row) => {
  if (!row.hasComparison) return ''
  return row.deviationMin < 0 ? 'text-red-600' : 'text-emerald-600'
}
</script>
