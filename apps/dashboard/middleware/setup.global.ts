export default defineNuxtRouteMiddleware(async (to) => {
  if (to.path.startsWith('/setup') || to.path === '/login') return
  const { api, tenantId, restoreAuth } = useApi()
  restoreAuth()
  if (!tenantId.value) return
  try {
    const st = await api<{ onboarding: { setup_complete: boolean }; next_route: string }>('/setup/status')
    if (!st.onboarding.setup_complete && !to.path.startsWith('/setup')) {
      return navigateTo(st.next_route || '/setup/welcome')
    }
  } catch {
    // ignore
  }
})
