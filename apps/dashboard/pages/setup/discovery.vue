<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const syncing = ref(false)
const result = ref<{ synced?: number } | null>(null)

onMounted(async () => {
  syncing.value = true
  try {
    const sources = await api<Array<{ id: string }>>('/data-sources')
    if (sources.length) {
      result.value = await api(`/data-sources/${sources[0].id}/catalog/sync`, { method: 'POST' })
    }
    await api('/setup/status', {
      method: 'PATCH',
      body: JSON.stringify({ current_step: 'catalog_review', steps: { discovery: { done: true } } }),
    })
  } catch (e) {
    console.error(e)
  } finally {
    syncing.value = false
  }
})

function next() { router.push('/setup/catalog') }
</script>

<template>
  <div class="card">
    <h2>Discovery y mapeo</h2>
    <p v-if="syncing">Sincronizando catálogo...</p>
    <p v-else-if="result">Entidades sincronizadas: {{ result.synced ?? 0 }}</p>
    <button class="btn" :disabled="syncing" @click="next">Revisar catálogo</button>
  </div>
</template>
