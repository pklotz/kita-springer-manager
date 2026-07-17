<template>
  <div v-if="providerSegments.length" class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3">
    <h3 class="text-sm font-semibold text-gray-700 mb-3">Stunden pro Träger</h3>

    <div ref="container" class="relative">
      <!-- Full-width 100% stacked bar, one segment per Träger -->
      <div class="chart-provider-bar flex w-full h-6 rounded overflow-hidden">
        <div v-for="(seg, i) in providerSegments" :key="seg.providerId"
          class="cursor-default transition-opacity duration-150"
          :class="activeIdx == null || activeIdx === i ? 'opacity-100' : 'opacity-40'"
          :style="{ flex: seg.minutes, backgroundColor: seg.providerColor || '#9ca3af' }"
          @mouseenter="onEnter(i)"
          @mouseleave="onLeave"
          @click.stop="onClick(i)" />
      </div>

      <!-- Legend below the bar, same order as segments (descending Stunden) -->
      <ul class="mt-3 space-y-1 text-sm text-gray-700">
        <li v-for="seg in providerSegments" :key="seg.providerId" class="flex items-center gap-1.5">
          <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: seg.providerColor || '#9ca3af' }" />
          <span class="truncate tabular-nums">
            {{ seg.providerName || '–' }} — {{ fmtHours(seg.minutes) }} h · {{ seg.sharePercent }}%
          </span>
        </li>
      </ul>

      <!-- Tooltip -->
      <div v-if="active"
        class="absolute z-20 -translate-x-1/2 -translate-y-full pointer-events-none"
        :style="{ left: tooltipLeft + 'px', top: '-6px' }">
        <div class="bg-white border border-gray-200 shadow-lg rounded-lg p-3 text-xs min-w-[200px] max-w-[240px] sm:max-w-[280px]">
          <div class="flex items-center gap-1.5 mb-2">
            <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: active.providerColor || '#9ca3af' }" />
            <span class="font-semibold text-gray-800 truncate">{{ active.providerName || '–' }}</span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-gray-500">Stunden</span>
            <span class="tabular-nums font-semibold text-gray-700">{{ fmtHours(active.minutes) }} h</span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-gray-500">Anteil</span>
            <span class="tabular-nums font-semibold text-gray-700">{{ active.sharePercent }}%</span>
          </div>
          <div class="flex justify-between gap-2">
            <span class="text-gray-500">Einsätze</span>
            <span class="tabular-nums font-semibold text-gray-700">{{ active.count }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { aggregateReport } from '../utils/reportAggregate'
import { useChartTooltip, clampTooltipLeft } from '../composables/useChartTooltip'
import { formatHours } from '../utils/time'

const props = defineProps({
  items: { type: Array, default: () => [] },     // considered assignments (already enriched + filtered)
  kitas: { type: Array, default: () => [] },
  providers: { type: Array, default: () => [] },
})

const container = ref(null)
const { activeIdx, tooltipLeft, onEnter, onLeave, onClick } = useChartTooltip(container)

// aggregateReport already sorts providers descending by minutes — this is
// exactly the segment order (= legend order) required by D-03/UI-SPEC.
const providerSegments = computed(() => aggregateReport(props.items).providers)

const active = computed(() => {
  if (activeIdx.value == null) return null
  return providerSegments.value[activeIdx.value] || null
})

// fmtHours: formatHours(0) returns '' — fall back to '0' so a genuine zero
// never renders as a blank legend/tooltip value.
const fmtHours = (minutes) => formatHours(minutes) || '0'

const positionTooltip = async () => {
  if (activeIdx.value == null || !container.value) return
  await nextTick()
  const segs = container.value.querySelectorAll('.chart-provider-bar > div')
  const el = segs[activeIdx.value]
  if (!el) return
  const elRect = el.getBoundingClientRect()
  const containerRect = container.value.getBoundingClientRect()
  const rawLeft = elRect.left - containerRect.left + elRect.width / 2
  tooltipLeft.value = clampTooltipLeft(rawLeft, containerRect.width)
}

watch(activeIdx, positionTooltip)
watch(() => props.items, positionTooltip)
</script>
