<template>
  <div>
    <CalendarGrid
      :month="currentMonth"
      :assignments="assignments"
      :closures="closures"
      :providers="providers"
      @prev="prevMonth"
      @next="nextMonth"
      @open-assignment="a => $router.push(`/assignments/${a.id}`)"
      @new-assignment="d => { newAssignmentDate = d; editAssignment = null; showForm = true }" />

    <div class="flex items-center justify-between mb-3 flex-wrap gap-2">
      <h3 class="font-semibold text-gray-700">Nächste Einsätze</h3>
      <div class="flex gap-2 flex-wrap">
        <button @click="reload" :disabled="reloading" title="Aktualisieren"
          class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors disabled:opacity-50">
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': reloading }" /> Aktualisieren
        </button>
        <RouterLink to="/history"
          class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors">
          <History class="w-4 h-4" /> Historie
        </RouterLink>
        <RouterLink to="/reports"
          class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors">
          <BarChart3 class="w-4 h-4" /> Auswertung
        </RouterLink>
        <button @click="showClosureForm = true"
          class="flex items-center gap-1 text-sm bg-gray-100 text-gray-600 px-3 py-1.5 rounded-lg hover:bg-gray-200 transition-colors">
          <CalendarOff class="w-4 h-4" /> Abwesenheit
        </button>
        <button @click="showRecurringForm = true"
          class="flex items-center gap-1 text-sm bg-purple-50 text-purple-700 px-3 py-1.5 rounded-lg hover:bg-purple-100 transition-colors">
          <Repeat class="w-4 h-4" /> Fixe Einsätze
        </button>
        <button @click="editAssignment = null; newAssignmentDate = ''; showForm = true"
          class="flex items-center gap-1 text-sm bg-brand-500 text-white px-3 py-1.5 rounded-lg hover:bg-brand-600 transition-colors">
          <Plus class="w-4 h-4" /> Einsatz
        </button>
      </div>
    </div>

    <UpcomingList :assignments="upcomingAssignments" :providers="providers"
      @edit="a => { editAssignment = a; showForm = true }"
      @open-detail="a => $router.push(`/assignments/${a.id}`)"
      @bulk-delete="bulkDelete" />

    <VacationList :vacations="upcomingVacations" @remove="removeClosure" />

    <AssignmentForm v-if="showForm" :assignment="editAssignment" :initial-date="editAssignment ? '' : newAssignmentDate"
      @close="showForm = false; newAssignmentDate = ''" @saved="onSaved" @deleted="onSaved" />
    <ClosureForm v-if="showClosureForm" @close="showClosureForm = false" @saved="onClosureSaved" />
    <RecurringForm v-if="showRecurringForm" @close="showRecurringForm = false" @saved="load" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Plus, CalendarOff, Repeat, History, BarChart3, RefreshCw } from 'lucide-vue-next'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { assignmentsApi, providersApi, closuresApi } from '../api'
import AssignmentForm from '../components/AssignmentForm.vue'
import ClosureForm from '../components/ClosureForm.vue'
import RecurringForm from '../components/RecurringForm.vue'
import CalendarGrid from '../components/CalendarGrid.vue'
import UpcomingList from '../components/UpcomingList.vue'
import VacationList from '../components/VacationList.vue'

const router = useRouter()
const route = useRoute()

const assignments = ref([])
const providers = ref([])
const closures = ref([])
const showForm = ref(false)
const showClosureForm = ref(false)
const showRecurringForm = ref(false)
const editAssignment = ref(null)
const newAssignmentDate = ref('')
const reloading = ref(false)

const monthFromQuery = route.query.month ? dayjs(route.query.month, 'YYYY-MM') : null
const currentMonth = ref((monthFromQuery?.isValid() ? monthFromQuery : dayjs()).startOf('month'))

const setMonth = (m) => {
  currentMonth.value = m
  router.replace({ query: { month: m.format('YYYY-MM') } })
}
const prevMonth = () => setMonth(currentMonth.value.subtract(1, 'month'))
const nextMonth = () => setMonth(currentMonth.value.add(1, 'month'))

const upcomingAssignments = computed(() =>
  assignments.value.filter(a => a.date >= dayjs().format('YYYY-MM-DD'))
)

const bulkDelete = async (ids) => {
  await assignmentsApi.bulkDelete(ids)
  load()
}

const upcomingVacations = computed(() =>
  closures.value
    .filter(c => (c.type === 'springerin' || c.type === 'provider' || c.type === 'kita') &&
      c.date >= dayjs().format('YYYY-MM-DD'))
    .slice(0, 20)
)

const removeClosure = async (c) => {
  if (confirm('Abwesenheit löschen?')) {
    await closuresApi.delete(c.id)
    loadClosures()
  }
}

const loadClosures = async () => {
  const from = currentMonth.value.subtract(1, 'month').format('YYYY-MM-DD')
  const to = dayjs().add(6, 'month').format('YYYY-MM-DD')
  closures.value = await closuresApi.list({ from, to })
}

const load = async () => {
  [assignments.value, providers.value] = await Promise.all([
    assignmentsApi.list(),
    providersApi.list(),
  ])
  await loadClosures()
}

const reload = async () => {
  if (reloading.value) return
  reloading.value = true
  try {
    await load()
  } finally {
    reloading.value = false
  }
}

const onSaved = () => { showForm.value = false; editAssignment.value = null; load() }
const onClosureSaved = () => { showClosureForm.value = false; loadClosures() }

onMounted(() => {
  if (!route.query.month) {
    router.replace({ query: { month: currentMonth.value.format('YYYY-MM') } })
  }
  load()
})
</script>
