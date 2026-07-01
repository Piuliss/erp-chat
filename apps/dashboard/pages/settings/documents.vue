<script setup lang="ts">
const { api, config, token, restoreAuth } = useApi()
const docs = ref<any[]>([])
const title = ref('')
const content = ref('')
const csvFile = ref<File | null>(null)
const uploading = ref(false)
const reindexing = ref(false)
const msg = ref('')

onMounted(() => {
  restoreAuth()
  load()
})

async function load() {
  docs.value = await api('/documents')
}

async function uploadText() {
  if (!title.value || !content.value) return
  await api('/documents', {
    method: 'POST',
    body: JSON.stringify({ title: title.value, content: content.value, tags: [] }),
  })
  title.value = ''
  content.value = ''
  await load()
}

async function uploadCSV() {
  if (!csvFile.value) return
  uploading.value = true
  msg.value = ''
  try {
    const fd = new FormData()
    fd.append('file', csvFile.value)
    if (title.value) fd.append('title', title.value)
    const headers: Record<string, string> = {}
    if (token.value) headers.Authorization = `Bearer ${token.value}`
    const res = await fetch(`${config.public.apiBase}/api/v1/documents/upload`, {
      method: 'POST',
      headers,
      body: fd,
    })
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    msg.value = `CSV indexado: ${data.rows} filas`
    csvFile.value = null
    title.value = ''
    await load()
  } catch (e: any) {
    msg.value = e.message
  } finally {
    uploading.value = false
  }
}

async function reindexAll() {
  reindexing.value = true
  msg.value = ''
  try {
    await api('/documents/reindex-all', { method: 'POST' })
    msg.value = 'Re-indexación encolada'
    await load()
  } catch (e: any) {
    msg.value = e.message
  } finally {
    reindexing.value = false
  }
}

function onDrop(e: DragEvent) {
  e.preventDefault()
  const f = e.dataTransfer?.files?.[0]
  if (f && f.name.endsWith('.csv')) csvFile.value = f
}

onMounted(load)
</script>

<template>
  <div class="card">
    <h2>Documentos RAG</h2>
    <div class="section">
      <h3>Texto / Markdown</h3>
      <input v-model="title" placeholder="Título" class="input" />
      <textarea v-model="content" placeholder="Contenido" rows="6" class="input" />
      <button class="btn" @click="uploadText">Indexar documento</button>
    </div>
    <div class="section drop-zone" @dragover.prevent @drop="onDrop">
      <h3>CSV</h3>
      <p class="hint">Arrastrá un .csv o seleccioná archivo. Cada fila se indexa como chunk RAG.</p>
      <input type="file" accept=".csv,text/csv" @change="csvFile = ($event.target as HTMLInputElement).files?.[0] || null" />
      <button class="btn" :disabled="!csvFile || uploading" @click="uploadCSV">
        {{ uploading ? 'Subiendo…' : 'Subir CSV' }}
      </button>
    </div>
    <div class="actions">
      <button class="btn btn-secondary" :disabled="reindexing" @click="reindexAll">
        {{ reindexing ? 'Encolando…' : 'Re-indexar todos' }}
      </button>
    </div>
    <p v-if="msg" class="msg">{{ msg }}</p>
    <ul>
      <li v-for="d in docs" :key="d.id">{{ d.title }} — <em>{{ d.status }}</em></li>
    </ul>
  </div>
</template>

<style scoped>
.input { width:100%; padding:.5rem; border:1px solid var(--color-border); border-radius:var(--radius-sm); }
.section { margin-bottom: 1.5rem; display: grid; gap: 0.5rem; }
.drop-zone { padding: 1rem; border: 2px dashed var(--color-border); border-radius: var(--radius); }
.hint { font-size: 0.85rem; color: var(--color-muted); margin: 0; }
.actions { margin-bottom: 1rem; }
.msg { color: #15803d; font-size: 0.9rem; }
</style>
