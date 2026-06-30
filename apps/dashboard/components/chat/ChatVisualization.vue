<script setup lang="ts">
import { Bar, Line } from 'vue-chartjs'
import { Chart as ChartJS, CategoryScale, LinearScale, BarElement, LineElement, PointElement, Title, Tooltip, Legend } from 'chart.js'

ChartJS.register(CategoryScale, LinearScale, BarElement, LineElement, PointElement, Title, Tooltip, Legend)

const props = defineProps<{
  visualization?: { type: string; spec?: Record<string, unknown> }
  data?: { columns: string[]; rows: unknown[][] }
}>()

const chartData = computed(() => {
  if (!props.data?.columns?.length || !props.data.rows?.length) return null
  const dim = String(props.visualization?.spec?.dimension || props.data.columns[0])
  const measure = String(props.visualization?.spec?.measure || props.data.columns[props.data.columns.length - 1])
  const di = props.data.columns.indexOf(dim)
  const mi = props.data.columns.indexOf(measure)
  if (di < 0 || mi < 0) return null
  return {
    labels: props.data.rows.map((r) => String(r[di])),
    datasets: [{ label: measure, data: props.data.rows.map((r) => Number(r[mi]) || 0), backgroundColor: '#2563eb' }],
  }
})
</script>

<template>
  <div v-if="visualization?.type === 'kpi'" class="kpi">
    <strong>{{ visualization.spec?.column }}</strong>
    <div style="font-size:2rem">{{ visualization.spec?.value }}</div>
  </div>
  <Line v-else-if="visualization?.type === 'line' && chartData" :data="chartData" />
  <Bar v-else-if="(visualization?.type === 'bar' || visualization?.type === 'table') && chartData" :data="chartData" />
  <table v-else-if="data" style="width:100%;font-size:.85rem;border-collapse:collapse">
    <thead>
      <tr><th v-for="c in data.columns" :key="c" align="left">{{ c }}</th></tr>
    </thead>
    <tbody>
      <tr v-for="(row, i) in data.rows" :key="i">
        <td v-for="(cell, j) in row" :key="j">{{ cell }}</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.kpi { padding:1rem; background:#f8fafc; border-radius:8px; margin-top:.5rem; }
</style>
