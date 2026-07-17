<template>
  <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3">
    <h3 class="text-sm font-semibold text-gray-700 mb-3">Nach Träger und Kita</h3>

    <!-- Mobile: cards (< sm). Beide Ebenen als Karten, Einrückung der
         aufgeklappten Kita-Karten über Padding/Border statt Tabellen-Indent
         (D-11). Alle Spalten aus der Desktop-Tabelle erscheinen auch hier. -->
    <div class="sm:hidden divide-y divide-gray-100">
      <div v-for="row in report.providers" :key="row.providerId">
        <button type="button"
          class="w-full text-left py-2.5 hover:bg-gray-50 active:bg-gray-100 transition-colors"
          @click="toggleProvider(row.providerId)">
          <div class="flex items-center gap-2">
            <ChevronDown v-if="expandedProviders[row.providerId]" class="w-4 h-4 text-gray-400 shrink-0" />
            <ChevronRight v-else class="w-4 h-4 text-gray-400 shrink-0" />
            <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: row.providerColor }" />
            <span class="font-semibold text-gray-800 truncate flex-1">{{ row.providerName || '–' }}</span>
            <span class="font-semibold text-gray-800 tabular-nums shrink-0">{{ formatHoursSafe(row.minutes) }} h</span>
          </div>
          <div class="text-xs text-gray-500 mt-1 grid grid-cols-2 gap-x-3 gap-y-0.5 ml-6">
            <span>Einsätze: <span class="tabular-nums text-gray-700">{{ row.count }}</span></span>
            <span>Anteil: <span class="tabular-nums text-gray-700">{{ row.sharePercent }}%</span></span>
            <span>Plan: <span class="tabular-nums text-gray-700">{{ hoursCell(row.planMin, row.hasComparison) }}</span> h</span>
            <span>Ist: <span class="tabular-nums text-gray-700">{{ hoursCell(row.istMin, row.hasComparison) }}</span> h</span>
          </div>
          <div class="text-xs mt-1 ml-6 tabular-nums" :class="deviationClass(row)">{{ deviationText(row) }}</div>
        </button>

        <div v-if="expandedProviders[row.providerId]" class="pl-4 border-l-2 border-gray-100 ml-3 mb-2">
          <div v-for="k in row.kitas" :key="k.kitaId" class="py-2 border-t border-gray-50 first:border-t-0">
            <div class="flex items-center gap-2">
              <span class="font-medium text-gray-700 truncate flex-1">{{ k.kitaName || '–' }}</span>
              <span class="font-medium text-gray-800 tabular-nums shrink-0">{{ formatHoursSafe(k.minutes) }} h</span>
            </div>
            <div class="text-xs text-gray-500 mt-1 grid grid-cols-2 gap-x-3 gap-y-0.5">
              <span>Einsätze: <span class="tabular-nums text-gray-700">{{ k.count }}</span></span>
              <span>Ø h/Einsatz: <span class="tabular-nums text-gray-700">{{ formatHoursSafe(k.avgMin) }}</span></span>
              <span>Plan: <span class="tabular-nums text-gray-700">{{ hoursCell(k.planMin, k.hasComparison) }}</span> h</span>
              <span>Ist: <span class="tabular-nums text-gray-700">{{ hoursCell(k.istMin, k.hasComparison) }}</span> h</span>
            </div>
            <div class="text-xs mt-1 tabular-nums" :class="deviationClass(k)">{{ deviationText(k) }}</div>
          </div>
        </div>
      </div>

      <!-- Grand-Total: exakt eine Zeile über alle sichtbaren Träger. -->
      <div class="py-2.5 bg-gray-50 -mx-3 px-3 mt-1">
        <div class="flex items-center gap-2">
          <span class="font-semibold text-gray-700 flex-1">Gesamt</span>
          <span class="font-semibold text-gray-800 tabular-nums">{{ formatHoursSafe(report.totals.minutes) }} h</span>
        </div>
        <div class="text-xs text-gray-500 mt-1 grid grid-cols-2 gap-x-3 gap-y-0.5">
          <span>Einsätze: <span class="tabular-nums text-gray-700">{{ report.totals.count }}</span></span>
          <span>Anteil: <span class="tabular-nums text-gray-700">100%</span></span>
          <span>Plan: <span class="tabular-nums text-gray-700">{{ hoursCell(report.totals.planMin, report.totals.hasComparison) }}</span> h</span>
          <span>Ist: <span class="tabular-nums text-gray-700">{{ hoursCell(report.totals.istMin, report.totals.hasComparison) }}</span> h</span>
        </div>
        <div class="text-xs mt-1 tabular-nums" :class="deviationClass(report.totals)">{{ deviationText(report.totals) }}</div>
      </div>
    </div>

    <!-- Tablet+ (≥ sm): full table. -->
    <table class="hidden sm:table w-full text-sm">
      <thead class="bg-gray-50 text-gray-500 text-xs uppercase">
        <tr>
          <th class="text-left px-3 py-2 font-medium w-6"></th>
          <th class="text-left px-3 py-2 font-medium">Träger</th>
          <th class="text-right px-3 py-2 font-medium whitespace-nowrap">Einsätze</th>
          <th class="text-right px-3 py-2 font-medium whitespace-nowrap">Stunden</th>
          <th class="text-right px-3 py-2 font-medium whitespace-nowrap">Anteil</th>
          <th class="text-right px-3 py-2 font-medium whitespace-nowrap">Plan (h)</th>
          <th class="text-right px-3 py-2 font-medium whitespace-nowrap">Ist (h)</th>
          <th class="text-left px-3 py-2 font-medium whitespace-nowrap">Abweichung</th>
        </tr>
      </thead>
      <tbody>
        <template v-for="row in report.providers" :key="row.providerId">
          <tr class="border-t border-gray-100 hover:bg-gray-50 cursor-pointer" @click="toggleProvider(row.providerId)">
            <td class="px-3 py-2">
              <ChevronDown v-if="expandedProviders[row.providerId]" class="w-4 h-4 text-gray-400" />
              <ChevronRight v-else class="w-4 h-4 text-gray-400" />
            </td>
            <td class="px-3 py-2">
              <div class="flex items-center gap-2">
                <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: row.providerColor }" />
                <span class="font-semibold text-gray-800 truncate">{{ row.providerName || '–' }}</span>
              </div>
            </td>
            <td class="px-3 py-2 text-right tabular-nums">{{ row.count }}</td>
            <td class="px-3 py-2 text-right tabular-nums font-medium text-gray-800">{{ formatHoursSafe(row.minutes) }}</td>
            <td class="px-3 py-2 text-right tabular-nums">{{ row.sharePercent }}%</td>
            <td class="px-3 py-2 text-right tabular-nums">{{ hoursCell(row.planMin, row.hasComparison) }}</td>
            <td class="px-3 py-2 text-right tabular-nums">{{ hoursCell(row.istMin, row.hasComparison) }}</td>
            <td class="px-3 py-2 tabular-nums whitespace-nowrap" :class="deviationClass(row)">{{ deviationText(row) }}</td>
          </tr>
          <template v-if="expandedProviders[row.providerId]">
            <tr v-for="k in row.kitas" :key="k.kitaId" class="border-t border-gray-50 bg-gray-50/40">
              <td class="px-3 py-2"></td>
              <td class="px-3 py-2 pl-8 text-gray-600 truncate">{{ k.kitaName || '–' }}</td>
              <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ k.count }}</td>
              <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ formatHoursSafe(k.minutes) }}</td>
              <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ formatHoursSafe(k.avgMin) }}</td>
              <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ hoursCell(k.planMin, k.hasComparison) }}</td>
              <td class="px-3 py-2 text-right tabular-nums text-gray-600">{{ hoursCell(k.istMin, k.hasComparison) }}</td>
              <td class="px-3 py-2 tabular-nums whitespace-nowrap" :class="deviationClass(k)">{{ deviationText(k) }}</td>
            </tr>
          </template>
        </template>
      </tbody>
      <tfoot class="bg-gray-50 text-gray-700 border-t-2 border-gray-200">
        <tr>
          <td class="px-3 py-2 font-medium" colspan="2">Gesamt</td>
          <td class="px-3 py-2 text-right font-medium tabular-nums">{{ report.totals.count }}</td>
          <td class="px-3 py-2 text-right font-medium tabular-nums">{{ formatHoursSafe(report.totals.minutes) }}</td>
          <td class="px-3 py-2 text-right font-medium tabular-nums">100%</td>
          <td class="px-3 py-2 text-right font-medium tabular-nums">{{ hoursCell(report.totals.planMin, report.totals.hasComparison) }}</td>
          <td class="px-3 py-2 text-right font-medium tabular-nums">{{ hoursCell(report.totals.istMin, report.totals.hasComparison) }}</td>
          <td class="px-3 py-2 font-medium tabular-nums whitespace-nowrap" :class="deviationClass(report.totals)">{{ deviationText(report.totals) }}</td>
        </tr>
      </tfoot>
    </table>

    <p class="text-xs text-gray-500 mt-2">Plan/Ist-Vergleich berücksichtigt nur gebuchte Einsätze.</p>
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
