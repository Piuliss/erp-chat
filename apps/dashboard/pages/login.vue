<script setup lang="ts">
const { login, tenantId } = useApi()
const router = useRouter()
const email = ref('admin@demo.local')
const tenantSlug = ref('demo')
const password = ref('')
const error = ref('')
const loading = ref(false)
const isDevBypass = ref(true)

onMounted(() => {
  // En dev el API acepta email + tenant sin password (DEV_AUTH_BYPASS=true).
  isDevBypass.value = true
})

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await login(email.value, tenantSlug.value, password.value || undefined)
    router.push('/setup/welcome')
  } catch (e: any) {
    error.value = e.message || 'No se pudo ingresar'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="card login-card">
    <h2>Ingresar a erp-chat</h2>
    <label>Email</label>
    <input v-model="email" type="email" autocomplete="username" />
    <label>Tenant (slug)</label>
    <input v-model="tenantSlug" placeholder="demo" />
    <label>Contraseña</label>
    <input v-model="password" type="password" autocomplete="current-password" :placeholder="isDevBypass ? 'Opcional en desarrollo' : 'Requerida'" />
    <p v-if="isDevBypass" class="hint">
      Modo desarrollo: con <code>DEV_AUTH_BYPASS=true</code> basta email + tenant. En producción se valida vía GoTrue.
    </p>
    <p v-if="error" class="err">{{ error }}</p>
    <button class="btn" :disabled="loading" @click="submit">{{ loading ? 'Entrando…' : 'Entrar' }}</button>
  </div>
</template>

<style scoped>
.login-card { max-width: 400px; margin: 4rem auto; }
.hint { font-size: 0.85rem; color: var(--color-muted, #64748b); }
.hint code { font-size: 0.8rem; }
.err { color: #dc2626; font-size: 0.9rem; }
</style>
