<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const questions = ref<any[]>([])
const answers = ref<Record<string, string>>({})
const sessionId = ref<string | null>(null)
const score = ref(0)
const loading = ref(false)

onMounted(async () => {
  questions.value = await api('/setup/golden-test/questions?connector=lumi')
  const sc = await api<{ score_pct: number }>('/setup/golden-test/score?connector=lumi')
  score.value = sc.score_pct || 0
})

async function runQ(q: { id: string; question: string }) {
  if (!sessionId.value) {
    const session = await api<{ id: string }>('/chat/sessions', { method: 'POST' })
    sessionId.value = session.id
  }
  const resp = await api<{ answer_text: string }>(`/chat/sessions/${sessionId.value}/messages`, {
    method: 'POST',
    body: JSON.stringify({ content: q.question }),
  })
  answers.value[q.id] = resp.answer_text
}

async function rate(q: { id: string }, useful: boolean) {
  const sc = await api<{ score_pct: number }>('/setup/golden-test/rate', {
    method: 'POST',
    body: JSON.stringify({ question_id: q.id, useful, connector: 'lumi' }),
  })
  score.value = sc.score_pct
}

const canFinish = computed(() => score.value >= 70)
</script>

<template>
  <div class="card">
    <h2>Validación golden</h2>
    <p>Score: <strong>{{ score.toFixed(0) }}%</strong> (mínimo 70%)</p>
    <div v-for="q in questions" :key="q.id" style="margin-bottom:1rem;border-bottom:1px solid #e2e8f0;padding-bottom:.75rem">
      <p><strong>{{ q.question }}</strong></p>
      <button class="btn btn-secondary" @click="runQ(q)">Probar</button>
      <button class="btn btn-secondary" style="margin-left:.5rem" @click="rate(q, true)">Útil</button>
      <button class="btn btn-secondary" style="margin-left:.25rem" @click="rate(q, false)">No útil</button>
      <p v-if="answers[q.id]" style="font-size:.9rem;color:#334155;margin-top:.5rem">{{ answers[q.id] }}</p>
    </div>
    <button class="btn" :disabled="!canFinish" @click="router.push('/setup/complete')">Finalizar</button>
  </div>
</template>
