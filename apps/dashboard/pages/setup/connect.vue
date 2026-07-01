<script setup lang="ts">
definePageMeta({ layout: 'setup' })
import ConnectionForm, { type ConnectionFormModel } from '~/components/integrations/ConnectionForm.vue'

const { api, restoreAuth, login, tenantId } = useApi()
const router = useRouter()
const testing = ref(false)
const testResult = ref<{ ok: boolean; error?: string } | null>(null)

const form = reactive<ConnectionFormModel>({
  name: 'Lumi Producción',
  type: 'pooled',
  connector_type: 'lumi',
  host: 'pgbouncer',
  port: 6432,
  database_name: 'adminease_prod',
  username: 'adminease_user',
  password: '',
  ssl_mode: 'disable',
  schema_allowlist: 'public',
  network: 'pooled',
  read_only_hint: true,
})

onMounted(async () => {
  restoreAuth()
  if (!tenantId.value) {
    await login('admin@demo.local', 'demo')
  }
})

function payload() {
  return {
    ...form,
    schema_allowlist: form.schema_allowlist.split(',').map((s) => s.trim()).filter(Boolean),
    connector_config: { connection_profile: { network: form.network } },
  }
}

async function testConnection() {
  testing.value = true
  testResult.value = null
  try {
    testResult.value = await api('/data-sources/test', {
      method: 'POST',
      body: JSON.stringify(payload()),
    })
  } catch (e: any) {
    testResult.value = { ok: false, error: e.message }
  } finally {
    testing.value = false
  }
}

async function save() {
  await api('/data-sources', { method: 'POST', body: JSON.stringify(payload()) })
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
    <p class="hint">
      También podés gestionar conexiones en <NuxtLink to="/settings/integrations">Integraciones</NuxtLink>.
      Con Lumi <code>dev-infra.sh</code>: levantá erp-chat con <code>make up-lumi</code> y usá host <code>pgbouncer</code> puerto <code>6432</code>.
    </p>
    <ConnectionForm
      v-model="form"
      :testing="testing"
      :test-result="testResult"
      @test="testConnection"
    >
      <template #actions>
        <button class="btn" @click="save">Guardar y continuar</button>
      </template>
    </ConnectionForm>
  </div>
</template>

<style scoped>
.hint { font-size: 0.9rem; color: #64748b; margin-bottom: 1rem; }
</style>
