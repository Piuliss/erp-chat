<script setup lang="ts">
const { api } = useApi()
const rows = ref<any[]>([])

onMounted(async () => {
  rows.value = await api('/audit/queries')
})
</script>

<template>
  <div class="card">
    <h2>Auditoría de consultas SQL</h2>
    <table style="width:100%;border-collapse:collapse;font-size:.9rem">
      <thead>
        <tr>
          <th align="left">Fecha</th>
          <th align="left">Ruta</th>
          <th align="left">SQL</th>
          <th align="right">Filas</th>
          <th align="right">ms</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in rows" :key="r.id" style="border-top:1px solid #e2e8f0">
          <td>{{ r.created_at }}</td>
          <td>{{ r.route }}</td>
          <td style="max-width:420px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ r.sql_text }}</td>
          <td align="right">{{ r.row_count }}</td>
          <td align="right">{{ r.latency_ms }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
