<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const selected = ref('lumi')
const saving = ref(false)

async function continueSetup() {
  saving.value = true
  try {
    await api('/setup/status', {
      method: 'PATCH',
      body: JSON.stringify({
        current_step: 'discovery',
        steps: { connector: { done: true, connector_type: selected.value } },
      }),
    })
    router.push('/setup/discovery')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="card">
    <h2>Elegir conector ERP</h2>
    <div class="cards">
      <div :class="['connector', { sel: selected === 'lumi' }]" @click="selected = 'lumi'">
        <h3>Lumi ERP</h3>
        <p>Mapeo automático ~80%. Recomendado.</p>
      </div>
      <div :class="['connector', { sel: selected === 'generic_pg' }]" @click="selected = 'generic_pg'">
        <h3>PostgreSQL genérico</h3>
        <p>Introspección + enriquecimiento manual.</p>
      </div>
    </div>
    <button class="btn" :disabled="saving" @click="continueSetup">Continuar</button>
  </div>
</template>

<style scoped>
.cards { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; margin: 1rem 0; }
.connector { border: 2px solid #e2e8f0; border-radius: 12px; padding: 1rem; cursor: pointer; }
.connector.sel { border-color: #2563eb; background: #eff6ff; }
</style>
