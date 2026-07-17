<template>
  <div v-if="rows.length" class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3">
    <h3 class="text-sm font-semibold text-gray-700 mb-3">Einsätze pro Kita</h3>

    <div ref="container" class="relative">
      <div class="space-y-2.5">
        <div v-for="(row, i) in rows" :key="row.kitaId"
          data-row
          class="cursor-default transition-opacity duration-150"
          :class="activeIdx === null || activeIdx === i ? 'opacity-100' : 'opacity-40'"
          @mouseenter="onEnter(i)"
          @mouseleave="onLeave"
          @click.stop="onClick(i)">
          <div class="flex h-4 rounded overflow-hidden bg-gray-100">
            <div class="h-full rounded"
              :style="{ width: barWidthPct(row) + '%', backgroundColor: row.providerColor || '#9ca3af' }" />
          </div>
          <div class="mt-0.5 text-xs text-gray-600 truncate">
            {{ row.kitaName }} — <span class="tabular-nums">{{ row.count }}</span> Einsätze ·
            <span class="tabular-nums">{{ hoursLabel(row.minutes) }}</span> h
          </div>
        </div>
      </div>

      <!-- Tooltip -->
      <div v-if="active"
        class="absolute z-20 -translate-x-1/2 -translate-y-full pointer-events-none"
        :style="{ left: tooltipLeft + 'px', top: tooltipTop + 'px' }">
        <div class="bg-white border border-gray-200 shadow-lg rounded-lg p-3 text-xs min-w-[200px] max-w-[240px] sm:max-w-[280px]">
          <div class="font-semibold text-gray-800 mb-2 truncate">{{ active.kitaName }}</div>
          <div class="flex items-center gap-1.5 mb-1.5">
            <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: active.providerColor || '#9ca3af' }" />
            <span class="font-medium text-gray-700 truncate">{{ active.providerName || '–' }}</span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-gray-500">Einsätze</span>
            <span class="tabular-nums font-medium text-gray-700">{{ active.count }}</span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-gray-500">Stunden</span>
            <span class="tabular-nums font-medium text-gray-700">{{ hoursLabel(active.minutes) }} h</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, nextTick, watch } from 'vue'
import { aggregateReport } from '../utils/reportAggregate'
import { useChartTooltip } from '../composables/useChartTooltip'
import { formatHours } from '../utils/time'

// items ist das bereits gefilterte/angereicherte `considered` aus
// ReportsView.vue — hier NICHT neu filtern. kitas/providers werden analog
// WorktimeChart.vue als Props angenommen, auch wenn die Aggregation selbst
// bereits über `.provider`/`.kita` auf jedem Item auskommt (via aggregateReport).
const props = defineProps({
  items: { type: Array, default: () => [] },
  kitas: { type: Array, default: () => [] },
  providers: { type: Array, default: () => [] },
})

const container = ref(null)
const tooltipTop = ref(0)
const { activeIdx, tooltipLeft, onEnter, onLeave, onClick, clampTooltipLeft } = useChartTooltip(container)

// Flatten providers[].kitas (aggregateReport) zu einer trägerübergreifenden
// Liste, absteigend nach Einsätzen sortiert (D-02); Gleichstand absteigend
// nach Stunden, dann alphabetisch.
const rows = computed(() => {
  const { providers: providerGroups } = aggregateReport(props.items)
  const flat = []
  for (const pg of providerGroups) {
    for (const k of pg.kitas) {
      flat.push({
        kitaId: k.kitaId,
        kitaName: k.kitaName,
        count: k.count,
        minutes: k.minutes,
        providerName: pg.providerName,
        providerColor: k.providerColor,
      })
    }
  }
  return flat.sort((a, b) => {
    if (b.count !== a.count) return b.count - a.count
    if (b.minutes !== a.minutes) return b.minutes - a.minutes
    return a.kitaName.localeCompare(b.kitaName)
  })
})

const maxCount = computed(() => Math.max(1, ...rows.value.map((r) => r.count)))

const barWidthPct = (row) => (row.count / maxCount.value) * 100

// formatHours(0) liefert '' — im Chart mit Fallback auf '0' behandeln.
const hoursLabel = (minutes) => formatHours(minutes) || '0'

const active = computed(() => {
  if (activeIdx.value == null) return null
  return rows.value[activeIdx.value] || null
})

const positionTooltip = async () => {
  if (activeIdx.value == null || !container.value) return
  await nextTick()
  const els = container.value.querySelectorAll('[data-row]')
  const el = els[activeIdx.value]
  if (!el) return
  const elRect = el.getBoundingClientRect()
  const containerRect = container.value.getBoundingClientRect()
  const rawCenterLeft = elRect.left - containerRect.left + elRect.width / 2
  tooltipLeft.value = clampTooltipLeft(rawCenterLeft, containerRect.width)
  tooltipTop.value = elRect.top - containerRect.top - 6
}

watch(activeIdx, positionTooltip)
watch(() => props.items, positionTooltip)
</script>
