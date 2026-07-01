<script setup lang="ts">
const { api, login, restoreAuth, tenantId } = useApi()
const router = useRouter()
const email = ref('admin@demo.local')
const messages = ref<any[]>([])
const input = ref('')
const sessionId = ref<string | null>(null)
const loading = ref(false)
const saveTitle = ref('')
const showSave = ref(false)
const lastChartPayload = ref<any>(null)

onMounted(async () => {
  restoreAuth()
  if (!tenantId.value) {
    await login(email.value, 'demo')
  }
  try {
    const st = await api<{ onboarding: { setup_complete: boolean }; next_route: string }>('/setup/status')
    if (!st.onboarding.setup_complete) {
      router.push(st.next_route || '/setup/welcome')
      return
    }
    const sess = await api<{ id: string }>('/chat/sessions', { method: 'POST' })
    sessionId.value = sess.id
    messages.value = await api(`/chat/sessions/${sess.id}/messages`)
  } catch {
    router.push('/login')
  }
})

async function send() {
  if (!input.value.trim() || !sessionId.value) return
  loading.value = true
  messages.value.push({ role: 'user', content: input.value })
  const q = input.value
  input.value = ''
  try {
    const resp = await api<any>(`/chat/sessions/${sessionId.value}/messages`, {
      method: 'POST',
      body: JSON.stringify({ content: q }),
    })
    messages.value.push({
      role: 'assistant',
      content: resp.answer_text,
      route: resp.route,
      sql: resp.sql,
      data: resp.data,
      visualization: resp.visualization,
    })
    if (resp.data && resp.visualization) {
      lastChartPayload.value = {
        sql_text: resp.sql?.generated || '',
        viz_type: resp.visualization.type || 'table',
        viz_spec: resp.visualization.spec || {},
        snapshot_data: resp.data,
      }
      saveTitle.value = q.slice(0, 80)
      showSave.value = true
    }
  } finally {
    loading.value = false
  }
}

async function saveChart() {
  if (!lastChartPayload.value || !saveTitle.value.trim()) return
  await api('/saved-charts', {
    method: 'POST',
    body: JSON.stringify({ title: saveTitle.value, ...lastChartPayload.value }),
  })
  showSave.value = false
}
</script>

<template>
  <div class="card chat">
    <h2>Chat analítico</h2>
    <p v-if="messages.length > 2" class="context-hint">Usando contexto de la sesión para follow-ups.</p>
    <div class="msgs">
      <div v-for="(m, i) in messages" :key="i" :class="['msg', m.role]">
        <small>{{ m.role }} <span v-if="m.route">· {{ m.route }}</span></small>
        <p>{{ m.content }}</p>
        <ChatVisualization v-if="m.data" :data="m.data" :visualization="m.visualization" />
        <pre v-if="m.sql?.generated" class="sql">{{ m.sql.generated }}</pre>
      </div>
    </div>
    <div v-if="showSave" class="save-bar">
      <input v-model="saveTitle" placeholder="Título del gráfico" />
      <button type="button" class="btn" @click="saveChart">Guardar gráfico</button>
      <button type="button" class="btn btn-secondary" @click="showSave = false">Cerrar</button>
    </div>
    <form @submit.prevent="send">
      <input v-model="input" placeholder="Pregunta sobre tus datos..." :disabled="loading" />
      <button class="btn" type="submit" :disabled="loading">Enviar</button>
    </form>
  </div>
</template>

<style scoped>
.chat { display: flex; flex-direction: column; min-height: 70vh; }
.context-hint { font-size: 0.85rem; color: var(--color-muted); margin: 0 0 0.5rem; }
.msgs { flex: 1; overflow-y: auto; margin-bottom: 1rem; }
.msg { margin-bottom: .75rem; padding: .75rem; border-radius: 8px; }
.msg.user { background: #dbeafe; }
.msg.assistant { background: #f1f5f9; }
.sql { font-size: .75rem; background: #1e293b; color: #e2e8f0; padding: .5rem; border-radius: 6px; overflow-x: auto; }
.save-bar { display: flex; gap: .5rem; margin-bottom: .75rem; flex-wrap: wrap; align-items: center; }
.save-bar input { margin: 0; flex: 1; min-width: 200px; }
form { display: flex; gap: .5rem; }
form input { margin: 0; flex: 1; }
</style>
