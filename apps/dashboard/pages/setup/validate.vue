<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()
const questions = [
  '¿Cuántas ventas hubo este mes?',
  '¿Qué productos tienen bajo stock?',
]
const answers = ref<Record<number, string>>({})

async function runQ(i: number) {
  let session = await api<{ id: string }>('/chat/sessions', { method: 'POST' }).catch(() => null)
  if (!session) {
    await api('/setup/complete', { method: 'POST' })
    session = await api('/chat/sessions', { method: 'POST' })
  }
  const resp = await api<{ answer_text: string }>(`/chat/sessions/${session!.id}/messages`, {
    method: 'POST',
    body: JSON.stringify({ content: questions[i] }),
  })
  answers.value[i] = resp.answer_text
}
</script>

<template>
  <div class="card">
    <h2>Validación golden</h2>
    <div v-for="(q, i) in questions" :key="i" style="margin-bottom:1rem">
      <p><strong>{{ q }}</strong></p>
      <button class="btn btn-secondary" @click="runQ(i)">Probar</button>
      <p v-if="answers[i]" style="font-size:.9rem;color:#334155">{{ answers[i] }}</p>
    </div>
    <button class="btn" @click="router.push('/setup/complete')">Finalizar</button>
  </div>
</template>
