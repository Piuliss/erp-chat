<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const router = useRouter()
</script>

<template>
  <div class="card">
    <h1>Configuración inicial</h1>
    <p>Conecta PostgreSQL, mapea el catálogo y valida el chat antes de usar erp-chat en producción.</p>
    <ul>
      <li>Conectar base de datos</li>
      <li>Elegir conector ERP (Lumi o genérico)</li>
      <li>Revisar catálogo semántico</li>
      <li>Probar preguntas golden</li>
    </ul>
    <button class="btn" @click="router.push('/setup/connect')">Comenzar configuración</button>
  </div>
</template>
