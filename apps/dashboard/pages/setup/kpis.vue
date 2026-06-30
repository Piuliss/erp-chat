<script setup lang="ts">
definePageMeta({ layout: 'setup' })
const router = useRouter()
</script>

<template>
  <div class="card">
    <h2>KPIs</h2>
    <p>MVP: KPIs predefinidos para Lumi (daily_sales, low_stock) se cargan con el conector.</p>
    <button class="btn" @click="router.push('/setup/validate')">Continuar</button>
  </div>
</template>
