<template>
  <div v-if="hasEnoughMonths" class="bg-white rounded-xl shadow-sm border border-gray-100 p-3 sm:p-4 mb-3">
    <h3 class="text-sm font-semibold text-gray-700 mb-3">Verlauf pro Monat</h3>

    <div ref="container" class="relative">
      <div class="flex">
        <!-- Y-axis labels -->
        <div class="relative shrink-0 pr-1.5 text-[9px] text-gray-400 tabular-nums text-right"
          :style="{ height: chartHeight + 'px', width: '24px' }">
          <span v-for="t in yTicks" :key="t.label"
            class="absolute right-1.5 -translate-y-1/2 leading-none"
            :style="{ top: t.topPct + '%' }">
            {{ t.label }}
          </span>
        </div>

        <!-- Chart area with horizontal grid lines -->
        <div class="flex-1 relative">
          <div v-for="t in yTicks" :key="t.label"
            class="absolute inset-x-0 border-t border-dashed border-gray-100"
            :style="{ top: t.topPct + '%' }" />
          <div class="chart-trend-bars relative flex items-stretch border-l border-b border-gray-200"
            :style="{ height: chartHeight + 'px' }">
            <div v-for="(b, i) in buckets" :key="b.key"
              class="relative flex-1 cursor-default border-r border-gray-100 last:border-r-0 transition-opacity duration-150"
              :class="activeIdx == null || activeIdx === i ? 'opacity-100' : 'opacity-40'"
              @mouseenter="onEnter(i)"
              @mouseleave="onLeave"
              @click.stop="onClick(i)">
              <div class="absolute inset-x-[2px] bottom-0 flex flex-col-reverse"
                :style="{ height: barTotalPct(b) + '%' }">
                <div v-for="seg in b.segments" :key="seg.providerId"
                  class="w-full"
                  :style="{ flex: seg.minutes, backgroundColor: seg.color }" />
              </div>
            </div>
          </div>

          <!-- Month labels -->
          <div class="flex pt-1">
            <div v-for="b in buckets" :key="b.key"
              class="flex-1 text-center text-[9px] tabular-nums text-gray-500">
              {{ b.shortLabel }}
            </div>
          </div>
        </div>
      </div>

      <!-- Tooltip -->
      <div v-if="active && active.totalMin > 0"
        class="absolute z-20 -translate-x-1/2 -translate-y-full pointer-events-none"
        :style="{ left: tooltipLeft + 'px', top: '-6px' }">
        <div class="bg-white border border-gray-200 shadow-lg rounded-lg p-3 text-xs min-w-[200px] max-w-[240px] sm:max-w-[280px]">
          <div class="font-semibold text-gray-800 mb-2">{{ active.label }}</div>
          <div v-for="seg in active.segments" :key="seg.providerId" class="flex items-center gap-1.5 mb-1 last:mb-0">
            <span class="w-2.5 h-2.5 rounded-sm shrink-0" :style="{ backgroundColor: seg.color }" />
            <span class="text-gray-700 truncate">{{ seg.providerName || '–' }}</span>
            <span class="ml-auto text-gray-600 tabular-nums">{{ fmtHours(seg.minutes) }} h</span>
          </div>
          <div class="border-t border-gray-100 mt-2 pt-1.5 flex justify-between font-semibold text-gray-800">
            <span>Total</span>
            <span class="tabular-nums">{{ fmtHours(active.totalMin) }} h</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import dayjs from 'dayjs'
import 'dayjs/locale/de'
import { useChartTooltip, clampTooltipLeft } from '../composables/useChartTooltip'
import { formatHours } from '../utils/time'

dayjs.locale('de')

const props = defineProps({
  items: { type: Array, default: () => [] },     // considered assignments (already enriched + filtered)
  kitas: { type: Array, default: () => [] },
  providers: { type: Array, default: () => [] },
  fromMonth: { type: String, required: true },   // YYYY-MM
  toMonth: { type: String, required: true },     // YYYY-MM
})

// D-04: a "trend" made of fewer than 3 monthly columns says nothing — the
// whole card is omitted (no placeholder) below this threshold.
const hasEnoughMonths = computed(() =>
  dayjs(props.toMonth + '-01').diff(dayjs(props.fromMonth + '-01'), 'month') >= 2,
)

const chartHeight = 110
const container = ref(null)
const { activeIdx, tooltipLeft, onEnter, onLeave, onClick } = useChartTooltip(container)

// fmtHours: formatHours(0) returns '' — fall back to '0' so a genuine zero
// never renders as a blank tooltip value.
const fmtHours = (minutes) => formatHours(minutes) || '0'

const buckets = computed(() => {
  const out = []
  let cursor = props.fromMonth
  let guard = 0
  // Guard bounds the loop even if props are malformed (e.g. toMonth < fromMonth);
  // range is normally ≤ a few dozen months (~250 assignments/year).
  while (cursor <= props.toMonth && guard < 240) {
    out.push({
      key: cursor,
      label: dayjs(cursor + '-01').format('MMMM YYYY'),
      shortLabel: dayjs(cursor + '-01').format('MMM YY'),
      segments: [],
      totalMin: 0,
    })
    cursor = dayjs(cursor + '-01').add(1, 'month').format('YYYY-MM')
    guard++
  }

  const byMonth = new Map(out.map((m) => [m.key, m]))
  for (const a of props.items) {
    const monthKey = a.date ? a.date.slice(0, 7) : ''
    const bucket = byMonth.get(monthKey)
    if (!bucket) continue
    // Trend includes estimated assignments (no D-08 booked-only gate here) —
    // sum a.hours.minutes, not a raw netWorkMinutes recomputation.
    const pid = a.provider?.id || ''
    let seg = bucket.segments.find((s) => s.providerId === pid)
    if (!seg) {
      seg = {
        providerId: pid,
        providerName: a.provider?.name || '–',
        color: a.provider?.color_hex || '#9ca3af',
        minutes: 0,
      }
      bucket.segments.push(seg)
    }
    seg.minutes += a.hours.minutes
    bucket.totalMin += a.hours.minutes
  }
  for (const b of out) {
    b.segments.sort((x, y) => x.providerName.localeCompare(y.providerName))
  }
  return out
})

const active = computed(() => {
  if (activeIdx.value == null) return null
  return buckets.value[activeIdx.value] || null
})

const maxTotalMin = computed(() => Math.max(0, ...buckets.value.map((b) => b.totalMin)))

// "Nice round number" y-axis max — verbatim from WorktimeChart.vue.
const chartMaxMin = computed(() => {
  const m = maxTotalMin.value
  if (m <= 0) return 60
  const h = m / 60
  const niceSteps = [1, 2, 3, 4, 5, 6, 8, 10, 12, 16, 20, 24]
  for (const s of niceSteps) {
    if (h <= s) return s * 60
  }
  return Math.ceil(h) * 60
})

const yTicks = computed(() => {
  const max = chartMaxMin.value
  if (max <= 0) return []
  const h = max / 60
  let step
  if (h <= 4) step = 1
  else if (h <= 8) step = 2
  else if (h <= 12) step = 3
  else step = 4
  const ticks = []
  for (let v = 0; v <= h + 0.0001; v += step) {
    ticks.push({
      label: v === 0 ? '0' : `${v} h`,
      topPct: ((h - v) / h) * 100,
    })
  }
  return ticks
})

const barTotalPct = (b) => {
  if (chartMaxMin.value === 0) return 0
  return (b.totalMin / chartMaxMin.value) * 100
}

const positionTooltip = async () => {
  if (activeIdx.value == null || !container.value) return
  await nextTick()
  const cols = container.value.querySelectorAll('.chart-trend-bars > div')
  const col = cols[activeIdx.value]
  if (!col) return
  const colRect = col.getBoundingClientRect()
  const containerRect = container.value.getBoundingClientRect()
  const rawLeft = colRect.left - containerRect.left + colRect.width / 2
  tooltipLeft.value = clampTooltipLeft(rawLeft, containerRect.width)
}

watch(activeIdx, positionTooltip)
watch(() => props.items, positionTooltip)
</script>
