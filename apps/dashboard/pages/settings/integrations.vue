<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const step = ref(Number(route.query.step) || 1)
const dataSources = ref<Array<{ id: string; name: string }>>([])
const activeSourceId = ref('')
const editing = ref(false)
const testing = ref(false)
const syncing = ref(false)
const savingMap = ref(false)
const testResult = ref<{ ok: boolean; error?: string } | null>(null)
const syncResult = ref<{ synced?: number } | null>(null)
const entities = ref<any[]>([])
const selectedEntityId = ref('')
const selectedEntity = ref<any>(null)
const mapMsg = ref('')

const wizardSteps = [
  { number: 1, label: 'Conexión' },
  { number: 2, label: 'Discovery' },
  { number: 3, label: 'Mapeo' },
]

const form = reactive({
  name: 'PostgreSQL producción',
  type: 'direct',
  connector_type: 'generic_pg',
  host: 'host.docker.internal',
  port: 5432,
  database_name: 'erpchat',
  username: 'erpchat',
  password: '',
  ssl_mode: 'disable',
  schema_allowlist: 'public',
  network: 'docker',
  read_only_hint: true,
})

function payload() {
  const schemas = form.schema_allowlist.split(',').map((s) => s.trim()).filter(Boolean)
  return {
    name: form.name,
    type: form.type,
    connector_type: form.connector_type,
    host: form.host,
    port: form.port,
    database_name: form.database_name,
    username: form.username,
    password: form.password,
    ssl_mode: form.ssl_mode,
    schema_allowlist: schemas,
    connector_config: {
      connection_profile: { network: form.network },
      read_only_hint: form.read_only_hint,
    },
  }
}

const entityStats = computed(() => {
  const mapped = entities.value.filter((e) => e.status === 'mapped' || e.status === 'approved').length
  return { total: entities.value.length, mapped, discovered: entities.value.length - mapped }
})

async function loadSources() {
  dataSources.value = await api('/data-sources')
  if (dataSources.value.length && !activeSourceId.value) {
    activeSourceId.value = dataSources.value[0].id
  }
}

async function loadEntities() {
  entities.value = await api('/catalog/entities')
}

async function loadEntityDetail(id: string) {
  if (!id) {
    selectedEntity.value = null
    return
  }
  selectedEntity.value = await api(`/catalog/entities/${id}`)
}

watch(selectedEntityId, (id) => loadEntityDetail(id))
watch(activeSourceId, (id) => {
  editing.value = !!id
})

onMounted(async () => {
  await loadSources()
  await loadEntities()
})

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

async function saveConnection() {
  if (editing.value && activeSourceId.value) {
    await api(`/data-sources/${activeSourceId.value}`, {
      method: 'PATCH',
      body: JSON.stringify(payload()),
    })
  } else {
    const res = await api<{ id: string }>('/data-sources', {
      method: 'POST',
      body: JSON.stringify(payload()),
    })
    activeSourceId.value = res.id
  }
  await loadSources()
  step.value = 2
}

async function syncCatalog() {
  if (!activeSourceId.value) return
  syncing.value = true
  syncResult.value = null
  try {
    syncResult.value = await api(`/data-sources/${activeSourceId.value}/catalog/sync`, { method: 'POST' })
    await loadEntities()
    step.value = 3
  } catch (e: any) {
    syncResult.value = { synced: 0 }
    mapMsg.value = e.message
  } finally {
    syncing.value = false
  }
}

async function approveEntity() {
  if (!selectedEntityId.value) return
  await api('/catalog/approve-batch', {
    method: 'POST',
    body: JSON.stringify({ entity_ids: [selectedEntityId.value] }),
  })
  mapMsg.value = 'Entidad aprobada.'
  await loadEntities()
  await loadEntityDetail(selectedEntityId.value)
}

function parseColumns(raw: unknown) {
  if (!raw) return []
  if (typeof raw === 'string') {
    try {
      return parseColumns(JSON.parse(raw))
    } catch {
      return []
    }
  }
  if (!Array.isArray(raw)) return []
  return raw.map((c: any) => ({
    name: c.name || '',
    data_type: c.data_type || c.dataType || '',
    verbose_name: c.verbose_name || '',
    business_name: c.business_name || c.verbose_name || c.name,
    description: c.description || c.help_text || '',
    include_in_queries: c.include_in_queries !== false,
  }))
}

async function saveMapping(payload: any) {
  if (!selectedEntityId.value) return
  savingMap.value = true
  mapMsg.value = ''
  try {
    await api(`/catalog/entities/${selectedEntityId.value}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    })
    mapMsg.value = 'Mapeo guardado.'
    await loadEntities()
    await loadEntityDetail(selectedEntityId.value)
  } catch (e: any) {
    mapMsg.value = e.message
  } finally {
    savingMap.value = false
  }
}

const entityLabel = computed(() => {
  const e = selectedEntity.value
  return e ? `${e.schema_name}.${e.table_name}` : ''
})
</script>

<template>
  <div class="integrations-page">
    <div class="card">
      <h2>Integraciones de datos</h2>
      <p class="intro">
        Conectá PostgreSQL (red Docker, VPN o pooler PgBouncer), probá la conexión, sincronizá el catálogo y mapeá columnas para el chat NL.
      </p>

      <UiWizardSteps :steps="wizardSteps" :current="step" @select="step = $event" />

      <section v-show="step === 1">
        <ConnectionForm
          v-model="form"
          :testing="testing"
          :test-result="testResult"
          @test="testConnection"
        >
          <template #actions>
            <button class="btn" @click="saveConnection">
              {{ editing ? 'Actualizar conexión' : 'Guardar y continuar' }}
            </button>
          </template>
        </ConnectionForm>
        <div v-if="dataSources.length" class="existing">
          <label>Conexión activa para sync</label>
          <select v-model="activeSourceId">
            <option v-for="ds in dataSources" :key="ds.id" :value="ds.id">{{ ds.name }}</option>
          </select>
        </div>
      </section>

      <section v-show="step === 2">
        <p>Data source activo: <code>{{ activeSourceId || 'ninguno' }}</code></p>
        <button class="btn" :disabled="!activeSourceId || syncing" @click="syncCatalog">
          {{ syncing ? 'Sincronizando…' : 'Sincronizar catálogo desde PG' }}
        </button>
        <p v-if="syncResult" class="ok-msg">Entidades sincronizadas: {{ syncResult.synced ?? 0 }}</p>
        <p v-if="entities.length" class="stats">
          Catálogo: {{ entityStats.mapped }} mapeadas / {{ entityStats.total }} descubiertas
        </p>
        <button v-if="entities.length" class="btn btn-secondary" style="margin-top:1rem" @click="step = 3">
          Ir a mapeo de columnas
        </button>
      </section>

      <section v-show="step === 3">
        <div class="map-layout">
          <aside>
            <label>Entidad</label>
            <select v-model="selectedEntityId" class="entity-select">
              <option value="">— elegir —</option>
              <option v-for="e in entities" :key="e.id" :value="e.id">
                {{ e.schema_name }}.{{ e.table_name }}
              </option>
            </select>
            <UiStatusBadge v-if="selectedEntity" :status="selectedEntity.status" />
            <p class="hint">{{ entities.length }} entidades · {{ entityStats.mapped }} mapeadas</p>
          </aside>
          <div class="map-panel">
            <ColumnMapper
              :entity-id="selectedEntityId"
              :entity-label="entityLabel"
              :business-name="selectedEntity?.business_name || ''"
              :description="selectedEntity?.description || ''"
              :module="selectedEntity?.module || ''"
              :columns="parseColumns(selectedEntity?.columns)"
              :saving="savingMap"
              @save="saveMapping"
            />
            <button
              v-if="selectedEntityId && selectedEntity?.status !== 'approved'"
              class="btn btn-secondary"
              style="margin-top:.75rem"
              @click="approveEntity"
            >
              Aprobar entidad
            </button>
            <p v-if="mapMsg" class="map-msg">{{ mapMsg }}</p>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.intro { color: var(--color-muted); margin-bottom: 1.25rem; }
.existing { margin-top: 1.5rem; font-size: 0.9rem; color: #475569; }
.ok-msg { color: #15803d; margin-top: 0.75rem; }
.stats { color: var(--color-muted); font-size: 0.9rem; }
.map-layout { display: grid; grid-template-columns: 220px 1fr; gap: 1rem; }
.entity-select { margin-bottom: 0.5rem; }
.map-msg { margin-top: 0.75rem; font-size: 0.9rem; }
.hint { font-size: 0.85rem; color: var(--color-muted); }
@media (max-width: 768px) {
  .map-layout { grid-template-columns: 1fr; }
}
</style>
