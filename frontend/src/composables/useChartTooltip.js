import { ref, computed, onMounted, onBeforeUnmount } from 'vue'

// useChartTooltip kapselt die Hover/Tap-State-Maschine (D-06) und das
// Rand-Clamping (D-07), die alle drei Auswertungs-Charts identisch
// brauchen. `containerRef` ist ein Vue-Template-Ref auf das relative
// Chart-Container-Div; ein dokumentweiter Click-Listener schliesst den
// Tooltip, sobald ausserhalb des Containers geklickt wird.
//
// Chart-spezifisches DOM-Querying (welches Balken/Segment/Monat aktiv ist)
// bleibt Sache der jeweiligen Chart-Komponente — dieses Composable kennt nur
// Indizes, keine Chart-Struktur.
export function useChartTooltip(containerRef) {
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
    if (!containerRef.value || !containerRef.value.contains(e.target)) {
      stickyIdx.value = null
      hoveredIdx.value = null
    }
  }

  onMounted(() => document.addEventListener('click', onDocClick))
  onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

  return {
    hoveredIdx,
    stickyIdx,
    activeIdx,
    tooltipLeft,
    onEnter,
    onLeave,
    onClick,
    clampTooltipLeft,
  }
}

// clampTooltipLeft ist der D-07-Kern: begrenzt eine roh berechnete
// Zentrums-Position (relativ zum Chart-Container) auf [8, containerWidth -
// tooltipWidth - 8], gemessen am Chart-Container, nicht am Viewport.
// tooltipWidth folgt der Breakpoint-Regel aus UI-SPEC/PATTERNS: 240px unter
// 640px Viewport-Breite, sonst 280px.
export function clampTooltipLeft(rawCenterLeft, containerWidth) {
  const tooltipWidth = window.innerWidth < 640 ? 240 : 280
  return Math.max(8, Math.min(rawCenterLeft, containerWidth - tooltipWidth - 8))
}
