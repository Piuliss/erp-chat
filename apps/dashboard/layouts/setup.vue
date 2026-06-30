<template>
  <div class="setup-layout">
    <SetupStepper :step="currentStep" />
    <main><slot /></main>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const stepMap: Record<string, string> = {
  welcome: 'welcome', connect: 'connect', connector: 'connector',
  discovery: 'discovery', catalog: 'catalog_review', kpis: 'kpis',
  validate: 'golden_test', complete: 'complete',
}
const currentStep = computed(() => {
  const seg = route.path.split('/').pop() || 'welcome'
  return stepMap[seg] || 'welcome'
})
</script>

<style scoped>
.setup-layout { max-width: 900px; margin: 0 auto; padding: 2rem 1rem; }
main { margin-top: 1.5rem; }
</style>
