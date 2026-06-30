<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const metrics = ref<any[]>([])
const loading = ref(false)

onMounted(async () => {
  metrics.value = await api('/catalog/metrics')
  if (metrics.value.length === 0) {
    await api('/catalog/metrics/seed', { method: 'POST' })
    metrics.value = await api('/catalog/metrics')
  }
})

async function cont() {
  loading.value = true
  try {
    await api('/catalog/metrics/seed', { method: 'POST' })
    router.push('/setup/validate')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card">
    <h2>KPIs predefinidos</h2>
    <p>Métricas del conector Lumi listas para el chat (sin LLM generativo).</p>
    <ul>
      <li v-for="m in metrics" :key="m.id">
        <strong>{{ m.name }}</strong> — {{ m.description }}
        <pre style="font-size:.75rem;background:#f1f5f9;padding:.25rem .5rem">{{ m.sql_template }}</pre>
      </li>
    </ul>
    <button class="btn" :disabled="loading || metrics.length === 0" @click="cont">Continuar</button>
  </div>
</template>
