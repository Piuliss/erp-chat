<script setup lang="ts">
const { login, tenantId } = useApi()
const router = useRouter()
const email = ref('admin@demo.local')

async function submit() {
  await login(email.value, 'demo')
  router.push('/setup/welcome')
}
</script>

<template>
  <div class="card" style="max-width:400px;margin:4rem auto">
    <h2>Ingresar</h2>
    <label>Email</label>
    <input v-model="email" />
    <p style="font-size:.85rem;color:#64748b">Tenant demo pre-seeded</p>
    <button class="btn" @click="submit">Entrar</button>
  </div>
</template>
