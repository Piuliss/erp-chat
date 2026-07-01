<script setup lang="ts">
const { api } = useApi()
const keys = ref<any[]>([])
const name = ref('')
const scopes = ref<string[]>(['datasource:write', 'catalog:write'])
const network = ref('docker')
const createdSecret = ref('')

const availableScopes = [
  { id: 'integration:token', label: 'Emitir tokens de chat (Lumi)' },
  { id: 'integration:events', label: 'Sincronizar catálogo / eventos' },
  { id: 'datasource:read', label: 'Leer data sources PG' },
  { id: 'datasource:write', label: 'Registrar data sources PG (Docker/VPN)' },
  { id: 'catalog:read', label: 'Leer catálogo' },
  { id: 'catalog:write', label: 'Sincronizar catálogo desde PG' },
]

async function load() {
  keys.value = await api('/integration-api-keys')
}

function toggleScope(id: string) {
  if (scopes.value.includes(id)) {
    scopes.value = scopes.value.filter((s) => s !== id)
  } else {
    scopes.value = [...scopes.value, id]
  }
}

async function createKey() {
  if (!name.value || scopes.value.length === 0) return
  const res = await api('/integration-api-keys', {
    method: 'POST',
    body: JSON.stringify({
      name: name.value,
      scopes: scopes.value,
      connection_profile: { network: network.value, notes: 'M2M integration' },
    }),
  })
  createdSecret.value = res.secret
  name.value = ''
  await load()
}

async function revoke(id: string) {
  await api(`/integration-api-keys/${id}/revoke`, { method: 'POST' })
  await load()
}

onMounted(load)
</script>

<template>
  <div class="card">
    <h2>API Keys de integración</h2>
    <p class="hint">
      Claves M2M para servicios externos (Lumi, conectores PG en red Docker/VPN).
      Usa <code>X-API-Key: erp_…</code> o <code>Authorization: Bearer erp_…</code>.
    </p>

    <div v-if="createdSecret" class="secret-box">
      <strong>Guarda esta clave ahora (no se vuelve a mostrar):</strong>
      <code>{{ createdSecret }}</code>
      <button class="btn secondary" @click="createdSecret = ''">Cerrar</button>
    </div>

    <div class="form">
      <input v-model="name" placeholder="Nombre (ej. branch-sync)" class="input" />
      <label>Red de conexión PG</label>
      <select v-model="network" class="input">
        <option value="docker">Docker (hostname de servicio)</option>
        <option value="vpn">VPN (IP privada)</option>
        <option value="public">Pública (no recomendado)</option>
      </select>
      <label>Scopes</label>
      <div class="scopes">
        <label v-for="s in availableScopes" :key="s.id" class="scope">
          <input type="checkbox" :checked="scopes.includes(s.id)" @change="toggleScope(s.id)" />
          {{ s.label }}
        </label>
      </div>
      <button class="btn" @click="createKey">Crear API key</button>
    </div>

    <table class="table">
      <thead>
        <tr>
          <th>Nombre</th>
          <th>Prefijo</th>
          <th>Scopes</th>
          <th>Red</th>
          <th>Último uso</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="k in keys" :key="k.id">
          <td>{{ k.name }}</td>
          <td><code>erp_{{ k.key_prefix }}…</code></td>
          <td>{{ k.scopes?.join(', ') }}</td>
          <td>{{ k.connection_profile?.network || '—' }}</td>
          <td>{{ k.last_used_at || '—' }}</td>
          <td>
            <button v-if="k.is_active" class="btn danger" @click="revoke(k.id)">Revocar</button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.hint { color: #64748b; font-size: 0.9rem; margin-bottom: 1rem; }
.form { display: grid; gap: 0.5rem; margin-bottom: 1.5rem; max-width: 520px; }
.input { width: 100%; padding: 0.5rem; border: 1px solid #cbd5e1; border-radius: 6px; }
.scopes { display: grid; gap: 0.35rem; }
.scope { font-size: 0.9rem; }
.secret-box { background: #fef3c7; border: 1px solid #f59e0b; padding: 1rem; border-radius: 8px; margin-bottom: 1rem; }
.secret-box code { display: block; word-break: break-all; margin: 0.5rem 0; }
.table { width: 100%; border-collapse: collapse; font-size: 0.9rem; }
.table th, .table td { border-bottom: 1px solid #e2e8f0; padding: 0.5rem; text-align: left; }
.btn.danger { background: #dc2626; }
.btn.secondary { background: #64748b; }
</style>
