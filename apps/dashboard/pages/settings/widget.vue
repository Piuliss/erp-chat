<script setup lang="ts">
const { api } = useApi()
const widgets = ref<any[]>([{ public_key: 'wk_demo', name: 'Demo Widget' }])
const origins = ref('*\nhttp://localhost:5173')
const primary = ref('#2563eb')

onMounted(async () => {
  try {
    const cfg = await api<any>('/widget/config?widget_id=wk_demo')
    if (cfg.theme?.primary) primary.value = cfg.theme.primary
  } catch { /* demo widget */ }
})

async function save() {
  alert('MVP: edita theme en product-db.widgets o vía API admin (próximo sprint).')
}
</script>

<template>
  <div class="card">
    <h2>Widget embebible</h2>
    <p>Distribuye el chat en sitios externos con el loader script.</p>
    <label>Color primario</label>
    <input v-model="primary" type="color" />
    <label>Orígenes permitidos (uno por línea)</label>
    <textarea v-model="origins" rows="4" />
    <pre class="snippet">&lt;script src="http://localhost:8080/widget/v1/loader.js"
  data-widget-id="wk_demo"
  data-api-url="http://localhost:8080"
  data-app-url="http://localhost:3001"&gt;&lt;/script&gt;</pre>
    <button class="btn" @click="save">Guardar</button>
  </div>
</template>

<style scoped>
.snippet { background: #1e293b; color: #e2e8f0; padding: 1rem; border-radius: 8px; font-size: .8rem; overflow-x: auto; }
textarea { width: 100%; font-family: monospace; }
</style>
