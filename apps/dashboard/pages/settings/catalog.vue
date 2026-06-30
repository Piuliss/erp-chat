<script setup lang="ts">
const { api } = useApi()
const entities = ref<any[]>([])
onMounted(async () => { entities.value = await api('/catalog/entities') })
</script>

<template>
  <div class="card">
    <h2>Catálogo de datos</h2>
    <table>
      <thead><tr><th>Tabla</th><th>Descripción</th><th>Estado</th></tr></thead>
      <tbody>
        <tr v-for="e in entities" :key="e.id">
          <td>{{ e.schema_name }}.{{ e.table_name }}</td>
          <td>{{ e.description }}</td>
          <td>{{ e.status }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
table { width: 100%; border-collapse: collapse; }
th, td { border-bottom: 1px solid #e2e8f0; padding: .5rem; text-align: left; }
</style>
