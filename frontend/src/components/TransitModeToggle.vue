<template>
  <div class="flex flex-wrap gap-2">
    <button
      v-for="m in modes"
      :key="m.value"
      type="button"
      @click="toggle(m.value)"
      :class="[
        'px-3 py-1.5 rounded-full text-sm font-medium border transition-colors',
        isSelected(m.value)
          ? 'bg-brand-500 text-white border-brand-500'
          : 'bg-gray-100 text-gray-600 border-gray-200 hover:bg-gray-200',
      ]"
      :aria-pressed="isSelected(m.value)"
    >
      {{ m.label }}
    </button>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
})
const emit = defineEmits(['update:modelValue'])

// Mode tokens match the backend (internal/transit/modes.go).
const modes = [
  { value: 'bus', label: 'Bus' },
  { value: 'tram', label: 'Tram' },
  { value: 's-bahn', label: 'S-Bahn' },
  { value: 'zug', label: 'Zug' },
]

const selected = computed(() => props.modelValue || [])

const isSelected = (value) => selected.value.includes(value)

const toggle = (value) => {
  // Never mutate the prop — emit a fresh array.
  const next = isSelected(value)
    ? selected.value.filter((v) => v !== value)
    : [...selected.value, value]
  emit('update:modelValue', next)
}
</script>
