<template>
  <div>
    <div class="flex items-center gap-3 mb-6">
      <button @click="$router.back()" class="p-2 rounded-lg hover:bg-gray-200 transition-colors">
        <ArrowLeft class="w-5 h-5" />
      </button>
      <h2 class="text-xl font-semibold">Auswertung</h2>
    </div>

    <!-- Filterleiste folgt in Plan 03 -->
    <!-- Kennzahlen-Kopfzeile und Leerzustand folgen in Plan 04 -->
  </div>
</template>

<script setup>
import { ArrowLeft } from 'lucide-vue-next'
</script>
