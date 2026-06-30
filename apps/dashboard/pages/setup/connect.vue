<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const form = reactive({
  name: 'Lumi Producción',
  connector_type: 'lumi',
  host: 'host.docker.internal',
  port: 5432,
  database_name: 'adminease',
  username: 'postgres',
  password: 'postgres',
  ssl_mode: 'disable',
  schema_allowlist: 'public,lumi_analytics',
})
const testing = ref(false)
const testResult = ref<{ ok: boolean; error?: string } | null>(null)

async function testConnection() {
  testing.value = true
  testResult.value = null
  try {
    testResult.value = await api('/data-sources/test', {
      method: 'POST',
      body: JSON.stringify({ ...form, schema_allowlist: form.schema_allowlist.split(',').map(s => s.trim()) }),
    })
  } catch (e: any) {
    testResult.value = { ok: false, error: e.message }
  } finally {
    testing.value = false
  }
}

async function save() {
  const { id } = await api<{ id: string }>('/data-sources', {
    method: 'POST',
    body: JSON.stringify({ ...form, schema_allowlist: form.schema_allowlist.split(',').map(s => s.trim()) }),
  })
  await api('/setup/status', {
    method: 'PATCH',
    body: JSON.stringify({ current_step: 'connector', steps: { connect: { done: true } } }),
  })
  router.push('/setup/connector')
}
</script>

<template>
  <div class="card">
    <h2>Conectar PostgreSQL</h2>
    <label>Nombre</label><input v-model="form.name" />
    <label>Host</label><input v-model="form.host" />
    <label>Puerto</label><input v-model.number="form.port" type="number" />
    <label>Base de datos</label><input v-model="form.database_name" />
    <label>Usuario</label><input v-model="form.username" />
    <label>Password</label><input v-model="form.password" type="password" />
    <label>Schemas (comma-separated)</label><input v-model="form.schema_allowlist" />
    <div style="display:flex;gap:.5rem;margin-top:1rem">
      <button class="btn btn-secondary" :disabled="testing" @click="testConnection">Probar conexión</button>
      <button class="btn" @click="save">Guardar y continuar</button>
    </div>
    <p v-if="testResult" :style="{ color: testResult.ok ? 'green' : 'crimson' }">
      {{ testResult.ok ? 'Conexión OK' : testResult.error }}
    </p>
  </div>
</template>
