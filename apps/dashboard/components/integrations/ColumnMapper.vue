<script setup lang="ts">
export type ColumnRow = {
  name: string
  data_type?: string
  verbose_name?: string
  business_name?: string
  description?: string
  include_in_queries?: boolean
}

const props = defineProps<{
  entityId: string
  entityLabel: string
  businessName: string
  description: string
  module: string
  columns: ColumnRow[]
  saving?: boolean
}>()

const emit = defineEmits<{
  save: [payload: {
    business_name: string
    description: string
    module: string
    columns: ColumnRow[]
  }]
}>()

const localBusiness = ref(props.businessName)
const localDesc = ref(props.description)
const localModule = ref(props.module)
const localCols = ref<ColumnRow[]>([])

watch(
  () => [props.entityId, props.columns, props.businessName, props.description, props.module],
  () => {
    localBusiness.value = props.businessName
    localDesc.value = props.description
    localModule.value = props.module
    localCols.value = (props.columns || []).map((c) => ({
      ...c,
      business_name: c.business_name || c.verbose_name || c.name,
      include_in_queries: c.include_in_queries !== false,
    }))
  },
  { immediate: true }
)

function submit() {
  emit('save', {
    business_name: localBusiness.value,
    description: localDesc.value,
    module: localModule.value,
    columns: localCols.value,
  })
}
</script>

<template>
  <div v-if="entityId" class="mapper card-inner">
    <h3>{{ entityLabel }}</h3>

    <div class="grid-2">
      <div>
        <label>Nombre de negocio</label>
        <input v-model="localBusiness" />
      </div>
      <div>
        <label>Módulo</label>
        <input v-model="localModule" placeholder="sales, stock…" />
      </div>
    </div>
    <label>Descripción</label>
    <textarea v-model="localDesc" rows="2" />

    <h4>Columnas</h4>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Columna</th>
            <th>Tipo</th>
            <th>Nombre negocio</th>
            <th>Descripción</th>
            <th>En consultas</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(col, i) in localCols" :key="col.name">
            <td><code>{{ col.name }}</code></td>
            <td>{{ col.data_type || '—' }}</td>
            <td><input v-model="localCols[i].business_name" class="compact" /></td>
            <td><input v-model="localCols[i].description" class="compact" /></td>
            <td class="center">
              <input v-model="localCols[i].include_in_queries" type="checkbox" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <button class="btn" :disabled="saving" @click="submit">
      {{ saving ? 'Guardando…' : 'Guardar mapeo' }}
    </button>
  </div>
  <p v-else class="hint">Seleccioná una entidad de la lista para mapear columnas.</p>
</template>

<style scoped>
.card-inner { background: #f8fafc; border-radius: 10px; padding: 1rem; margin-top: 1rem; }
.grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; }
h3 { margin: 0 0 1rem; }
h4 { margin: 1.25rem 0 0.5rem; font-size: 0.95rem; }
.table-wrap { overflow-x: auto; margin-bottom: 1rem; }
table { width: 100%; border-collapse: collapse; font-size: 0.85rem; }
th, td { border-bottom: 1px solid #e2e8f0; padding: 0.45rem; text-align: left; }
.compact { margin: 0; padding: 0.35rem 0.5rem; font-size: 0.85rem; }
.center { text-align: center; }
.hint { color: #64748b; }
</style>
