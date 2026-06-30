<template>
  <div class="stepper">
    <div v-for="s in steps" :key="s.id" :class="['step', { active: s.id === step, done: isDone(s.id) }]">
      {{ s.label }}
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{ step: string }>()
const order = ['welcome','connect','connector','discovery','catalog_review','kpis','golden_test','complete']
const steps = [
  { id: 'connect', label: '1. BD' },
  { id: 'connector', label: '2. ERP' },
  { id: 'discovery', label: '3. Discovery' },
  { id: 'catalog_review', label: '4. Catálogo' },
  { id: 'kpis', label: '5. KPIs' },
  { id: 'golden_test', label: '6. Test' },
  { id: 'complete', label: '7. Listo' },
]
function isDone(id: string) {
  return order.indexOf(id) < order.indexOf(props.step)
}
</script>

<style scoped>
.stepper { display: flex; flex-wrap: wrap; gap: .5rem; }
.step {
  padding: .35rem .65rem; border-radius: 999px; font-size: .75rem;
  background: #e2e8f0; color: #64748b;
}
.step.active { background: #2563eb; color: #fff; }
.step.done { background: #22c55e; color: #fff; }
</style>
