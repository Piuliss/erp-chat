<script setup lang="ts">
const { api, config } = useApi()

async function load() {
  charts.value = await api('/saved-charts')
}

async function remove(id: string) {
  if (!confirm('¿Eliminar este gráfico?')) return
  await api(`/saved-charts/${id}`, { method: 'DELETE' })
  await load()
}

function embedSnippet(id: string) {
  const apiUrl = config.public.apiBase || 'http://localhost:8080'
  return `<script src="${apiUrl}/widget/v1/chart/${id}.js" data-chart-id="${id}" data-api-url="${apiUrl}"><\/script>`
}

onMounted(load)
</script>

<template>
  <div class="card">
    <h2>Gráficos guardados</h2>
    <p class="intro">Charts guardados desde el chat analítico. Podés embederlos en sitios externos si están marcados como públicos.</p>
    <ul v-if="charts.length" class="chart-list">
      <li v-for="c in charts" :key="c.id" class="chart-item">
        <div class="chart-head">
          <strong>{{ c.title }}</strong>
          <span class="meta">{{ c.viz_type }} · {{ c.created_at?.slice(0, 10) }}</span>
          <button class="btn btn-secondary" style="font-size:.8rem" @click="remove(c.id)">Eliminar</button>
        </div>
        <ChatVisualization
          readonly
          :visualization="{ type: c.viz_type, spec: c.viz_spec }"
          :data="c.snapshot_data"
        />
        <details v-if="c.is_public" class="embed">
          <summary>Embed</summary>
          <pre>{{ embedSnippet(c.id) }}</pre>
        </details>
      </li>
    </ul>
    <p v-else class="empty">No hay gráficos guardados. Usá «Guardar gráfico» en el chat.</p>
  </div>
</template>

<style scoped>
.intro { color: var(--color-muted); margin-bottom: 1rem; }
.chart-list { list-style: none; padding: 0; margin: 0; display: grid; gap: 1.5rem; }
.chart-head { display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap; margin-bottom: 0.5rem; }
.meta { color: var(--color-muted); font-size: 0.85rem; }
.embed pre { font-size: 0.75rem; background: #1e293b; color: #e2e8f0; padding: 0.75rem; border-radius: 6px; overflow-x: auto; }
.empty { color: var(--color-muted); }
</style>
