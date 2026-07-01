<script setup lang="ts">
defineProps<{
  steps: Array<{ label: string; number: number }>
  current: number
}>()

const emit = defineEmits<{ select: [number] }>()
</script>

<template>
  <nav class="wizard-steps">
    <button
      v-for="s in steps"
      :key="s.number"
      type="button"
      :class="{ active: current === s.number }"
      @click="emit('select', s.number)"
    >
      {{ s.number }}. {{ s.label }}
    </button>
  </nav>
</template>

<style scoped>
.wizard-steps { display: flex; gap: 0.5rem; margin-bottom: 1.5rem; flex-wrap: wrap; }
.wizard-steps button {
  border: 1px solid var(--color-border, #cbd5e1);
  background: #fff;
  padding: 0.45rem 0.9rem;
  border-radius: var(--radius-pill, 999px);
  cursor: pointer;
  font-size: 0.9rem;
}
.wizard-steps button.active {
  background: var(--color-primary, #2563eb);
  color: #fff;
  border-color: var(--color-primary, #2563eb);
}
</style>
