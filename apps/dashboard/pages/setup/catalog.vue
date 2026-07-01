<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const entities = ref<any[]>([])
const selected = ref<string[]>([])

onMounted(load)
async function load() {
  entities.value = await api('/catalog/entities')
}

async function approveSelected() {
  await api('/catalog/approve-batch', {
    method: 'POST',
    body: JSON.stringify({ ids: selected.value }),
  })
  await load()
}

function toggle(id: string) {
  if (selected.value.includes(id)) selected.value = selected.value.filter(x => x !== id)
  else selected.value.push(id)
}
</script>

<template>
  <div class="card">
    <h2>Revisar catálogo</h2>
    <p>Aprobá al menos 10 entidades para habilitar el chat.</p>
    <table>
      <thead><tr><th></th><th>Tabla</th><th>Negocio</th><th>Módulo</th><th>Estado</th></tr></thead>
      <tbody>
        <tr v-for="e in entities" :key="e.id">
          <td><input type="checkbox" :checked="selected.includes(e.id)" @change="toggle(e.id)" /></td>
          <td>{{ e.schema_name }}.{{ e.table_name }}</td>
          <td>{{ e.business_name }}</td>
          <td>{{ e.module }}</td>
          <td>{{ e.status }}</td>
        </tr>
      </tbody>
    </table>
    <div style="margin-top:1rem;display:flex;gap:.5rem;flex-wrap:wrap">
      <button class="btn btn-secondary" @click="approveSelected">Aprobar seleccionadas</button>
      <NuxtLink class="btn btn-secondary" to="/settings/integrations?step=3">Mapear columnas</NuxtLink>
      <button class="btn" @click="router.push('/setup/kpis')">Siguiente</button>
    </div>
  </div>
</template>

<style scoped>
table { width: 100%; border-collapse: collapse; font-size: .9rem; }
th, td { border-bottom: 1px solid #e2e8f0; padding: .5rem; text-align: left; }
</style>
