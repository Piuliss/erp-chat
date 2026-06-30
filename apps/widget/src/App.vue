<script setup lang="ts">
import { ref, onMounted } from 'vue'

const params = new URLSearchParams(location.search)
const apiUrl = params.get('api') || 'http://localhost:8080'
const widgetId = params.get('widget_id') || ''
const token = ref('')
const messages = ref<{ role: string; text: string }[]>([])
const input = ref('')
const pageContext = ref<Record<string, unknown>>({})

onMounted(async () => {
  window.addEventListener('message', (ev) => {
    if (ev.data?.type === 'erpchat-page-context-request') {
      pageContext.value = {
        url: window.location.href,
        title: document.title,
        selection: window.getSelection()?.toString() || '',
      }
    }
    if (ev.data?.type === 'erpchat-page-context') {
      if (ev.data.pageContext) pageContext.value = ev.data.pageContext
      if (ev.data.erpContext) (pageContext.value as Record<string, unknown>).erpContext = ev.data.erpContext
    }
  })
  if (widgetId) {
    const res = await fetch(`${apiUrl}/api/v1/widget/bootstrap`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Origin: location.origin },
      body: JSON.stringify({ widget_id: widgetId }),
    })
    const data = await res.json()
    token.value = data.token
  }
})

async function send() {
  if (!input.value.trim()) return
  messages.value.push({ role: 'user', text: input.value })
  const q = input.value
  input.value = ''
  const sess = await fetch(`${apiUrl}/api/v1/chat/sessions`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token.value}`, 'Content-Type': 'application/json' },
  }).then(r => r.json())
  const resp = await fetch(`${apiUrl}/api/v1/chat/sessions/${sess.id}/messages`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token.value}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({ content: q, pageContext: pageContext.value, erpContext: (pageContext.value as Record<string, unknown>).erpContext }),
  }).then(r => r.json())
  messages.value.push({ role: 'assistant', text: resp.answer_text })
}
</script>

<template>
  <div class="widget">
    <h3>erp-chat</h3>
    <div class="msgs">
      <div v-for="(m, i) in messages" :key="i" :class="m.role">{{ m.text }}</div>
    </div>
    <form @submit.prevent="send">
      <input v-model="input" placeholder="Pregunta..." />
      <button type="submit">→</button>
    </form>
  </div>
</template>

<style scoped>
.widget { font-family: system-ui, sans-serif; padding: 1rem; max-width: 360px; }
.msgs { max-height: 240px; overflow-y: auto; margin: .5rem 0; }
.user { background: #dbeafe; padding: .4rem; border-radius: 6px; margin-bottom: .3rem; }
.assistant { background: #f1f5f9; padding: .4rem; border-radius: 6px; margin-bottom: .3rem; }
form { display: flex; gap: .25rem; }
input { flex: 1; padding: .4rem; border: 1px solid #cbd5e1; border-radius: 6px; }
button { padding: .4rem .8rem; }
</style>
