<script setup lang="ts">
import { Bar, Line, Pie } from 'vue-chartjs'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  LineElement,
  PointElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js'

ChartJS.register(CategoryScale, LinearScale, BarElement, LineElement, PointElement, ArcElement, Title, Tooltip, Legend)

const props = defineProps<{
  visualization?: { type: string; spec?: Record<string, unknown> }
  data?: { columns: string[]; rows: unknown[][] }
  readonly?: boolean
}>()

const chartRef = ref<{ chart?: { toBase64Image: () => string } } | null>(null)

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

const pieData = computed(() => {
  if (!chartData.value) return null
  return {
    labels: chartData.value.labels,
    datasets: [{
      data: chartData.value.datasets[0].data,
      backgroundColor: ['#2563eb', '#7c3aed', '#059669', '#d97706', '#dc2626', '#0891b2'],
    }],
  }
})

function downloadPNG() {
  const chart = chartRef.value?.chart
  if (!chart) return
  const url = chart.toBase64Image()
  const a = document.createElement('a')
  a.href = url
  a.download = 'chart.png'
  a.click()
}
</script>

<template>
  <div class="viz" :class="{ readonly }">
    <div v-if="readonly && chartData" class="viz-actions">
      <button type="button" class="btn btn-secondary" style="font-size:.8rem;padding:.35rem .7rem" @click="downloadPNG">
        Descargar PNG
      </button>
    </div>
    <div v-if="visualization?.type === 'kpi'" class="kpi">
      <strong>{{ visualization.spec?.column }}</strong>
      <div style="font-size:2rem">{{ visualization.spec?.value }}</div>
    </div>
    <Line v-else-if="visualization?.type === 'line' && chartData" ref="chartRef" :data="chartData" />
    <Pie v-else-if="(visualization?.type === 'pie' || visualization?.type === 'donut') && pieData" ref="chartRef" :data="pieData" />
    <Bar v-else-if="(visualization?.type === 'bar' || visualization?.type === 'table') && chartData" ref="chartRef" :data="chartData" />
    <table v-else-if="data" class="fallback-table">
      <thead>
        <tr><th v-for="c in data.columns" :key="c" align="left">{{ c }}</th></tr>
      </thead>
      <tbody>
        <tr v-for="(row, i) in data.rows" :key="i">
          <td v-for="(cell, j) in row" :key="j">{{ cell }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.viz { padding-top: .5rem; }
.viz.readonly { pointer-events: auto; }
.viz-actions { margin-bottom: .5rem; }
.kpi { padding:1rem; background:#f8fafc; border-radius:8px; margin-top:.5rem; }
.fallback-table { width:100%; font-size:.85rem; border-collapse:collapse; }
.fallback-table th, .fallback-table td { padding:.35rem .5rem; border-bottom:1px solid #e2e8f0; }
</style>
