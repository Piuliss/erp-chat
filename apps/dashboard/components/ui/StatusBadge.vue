<script setup lang="ts">
const props = defineProps<{
  status: string
}>()

const classes: Record<string, string> = {
  discovered: 'discovered',
  mapped: 'mapped',
  approved: 'approved',
}
</script>

<template>
  <span :class="['status-badge', classes[status] || 'default']">{{ status }}</span>
</template>

<style scoped>
.status-badge {
  display: inline-block;
  padding: 0.15rem 0.55rem;
  border-radius: var(--radius-sm, 6px);
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
}
.discovered { background: #fef3c7; color: #92400e; }
.mapped { background: #dbeafe; color: #1e40af; }
.approved { background: #dcfce7; color: #166534; }
.default { background: #f1f5f9; color: #475569; }
</style>
