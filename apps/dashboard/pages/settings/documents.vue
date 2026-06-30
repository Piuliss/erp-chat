<script setup lang="ts">
const { api } = useApi()
const docs = ref<any[]>([])
const title = ref('')
const content = ref('')

async function load() {
  docs.value = await api('/documents')
}

async function upload() {
  if (!title.value || !content.value) return
  await api('/documents', {
    method: 'POST',
    body: JSON.stringify({ title: title.value, content: content.value, tags: [] }),
  })
  title.value = ''
  content.value = ''
  await load()
}

onMounted(load)
</script>

<template>
  <div class="card">
    <h2>Documentos RAG</h2>
    <div style="display:grid;gap:.5rem;margin-bottom:1.5rem">
      <input v-model="title" placeholder="Título" class="input" />
      <textarea v-model="content" placeholder="Contenido (texto o markdown)" rows="6" class="input" />
      <button class="btn" @click="upload">Indexar documento</button>
    </div>
    <ul>
      <li v-for="d in docs" :key="d.id">{{ d.title }} — <em>{{ d.status }}</em></li>
    </ul>
  </div>
</template>

<style scoped>
.input { width:100%; padding:.5rem; border:1px solid #cbd5e1; border-radius:6px; }
</style>
