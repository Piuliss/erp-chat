<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const { api } = useApi()
const router = useRouter()

onMounted(async () => {
  await api('/setup/complete', { method: 'POST' })
})

function goChat() { router.push('/chat') }
</script>

<template>
  <div class="card">
    <h2>¡Setup completo!</h2>
    <p>El chat analítico está habilitado para este tenant.</p>
    <button class="btn" @click="goChat">Ir al chat</button>
  </div>
</template>
