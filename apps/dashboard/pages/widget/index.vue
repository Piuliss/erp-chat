<script setup lang="ts">
definePageMeta({ layout: false })

const params = new URLSearchParams(location.search)
const apiUrl = params.get('api') || 'http://localhost:8080'
const widgetId = params.get('widget_id') || ''
const token = ref('')
const sessionId = ref<string | null>(null)
const messages = ref<{ role: string; text: string }[]>([])
const input = ref('')
const pageContext = ref<Record<string, unknown>>({})

onMounted(async () => {
  pageContext.value = { url: document.referrer || window.location.href, title: document.title }
  window.addEventListener('message', (ev) => {
    if (ev.data?.type === 'erpchat-page-context') {
      pageContext.value = { ...pageContext.value, ...ev.data.pageContext }
      if (ev.data.erpContext) erpContext.value = ev.data.erpContext
    }
  })
  window.parent.postMessage({ type: 'erpchat-page-context-request' }, '*')
  if (!widgetId) return
  const res = await fetch(`${apiUrl}/api/v1/widget/bootstrap`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Origin: window.location.origin },
    body: JSON.stringify({ widget_id: widgetId }),
  })
  if (!res.ok) return
  const data = await res.json()
  token.value = data.token
  const cfg = await fetch(`${apiUrl}/api/v1/widget/config?widget_id=${encodeURIComponent(widgetId)}`).then(r => r.json()).catch(() => ({}))
  if (cfg.theme?.primary) document.documentElement.style.setProperty('--primary', cfg.theme.primary)
  const sess = await fetch(`${apiUrl}/api/v1/chat/sessions`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token.value}`, 'Content-Type': 'application/json' },
  }).then((r) => r.json())
  sessionId.value = sess.id
})

const erpContext = ref<Record<string, unknown> | null>(null)

async function send() {
  if (!input.value.trim() || !token.value) return
  if (!sessionId.value) {
    const sess = await fetch(`${apiUrl}/api/v1/chat/sessions`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${token.value}`, 'Content-Type': 'application/json' },
    }).then((r) => r.json())
    sessionId.value = sess.id
  }
  messages.value.push({ role: 'user', text: input.value })
  const q = input.value
  input.value = ''
  const resp = await fetch(`${apiUrl}/api/v1/chat/sessions/${sessionId.value}/messages`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token.value}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({ content: q, pageContext: pageContext.value, erpContext: erpContext.value }),
  }).then((r) => r.json())
  messages.value.push({ role: 'assistant', text: resp.answer_text || resp.error || 'Sin respuesta' })
}
</script>

<template>
  <div class="widget">
    <h3>erp-chat</h3>
    <div class="msgs">
      <div v-for="(m, i) in messages" :key="i" :class="m.role">{{ m.text }}</div>
    </div>
    <form @submit.prevent="send">
      <input v-model="input" placeholder="Pregunta sobre tus datos..." />
      <button type="submit">→</button>
    </form>
  </div>
</template>

<style scoped>
.widget { font-family: system-ui, sans-serif; padding: 1rem; height: 100vh; box-sizing: border-box; display: flex; flex-direction: column; }
.msgs { flex: 1; overflow-y: auto; margin: .5rem 0; }
.user { background: #dbeafe; padding: .4rem; border-radius: 6px; margin-bottom: .3rem; }
.assistant { background: #f1f5f9; padding: .4rem; border-radius: 6px; margin-bottom: .3rem; font-size: .9rem; }
form { display: flex; gap: .25rem; }
input { flex: 1; padding: .5rem; border: 1px solid #cbd5e1; border-radius: 6px; }
button { padding: .5rem .8rem; background: #2563eb; color: #fff; border: none; border-radius: 6px; cursor: pointer; }
</style>
