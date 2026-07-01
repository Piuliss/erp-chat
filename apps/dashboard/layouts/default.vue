<template>
  <div class="layout">
    <header v-if="!isSetupLayout">
      <strong>erp-chat</strong>
      <nav>
        <NuxtLink to="/chat">Chat</NuxtLink>
        <NuxtLink to="/setup/welcome">Setup</NuxtLink>
        <NuxtLink to="/settings/catalog">Catálogo</NuxtLink>
        <NuxtLink to="/settings/integrations">Integraciones</NuxtLink>
        <NuxtLink to="/settings/charts">Gráficos</NuxtLink>
        <NuxtLink to="/settings/documents">Documentos</NuxtLink>
        <NuxtLink to="/settings/audit">Auditoría</NuxtLink>
        <NuxtLink to="/settings/api-keys">API Keys</NuxtLink>
        <NuxtLink to="/settings/widget">Widget</NuxtLink>
      </nav>
    </header>
    <main><slot /></main>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const isSetupLayout = computed(() => route.path.startsWith('/setup'))
</script>

<style scoped>
.layout { min-height: 100vh; }
header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 1rem 1.5rem; background: #fff; border-bottom: 1px solid #e2e8f0;
}
nav { display: flex; gap: 1rem; }
main { padding: 1.5rem; max-width: 1100px; margin: 0 auto; }
</style>
