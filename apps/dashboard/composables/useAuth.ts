export function useAuth() {
  const accessToken = useState<string | null>('access_token', () => null)
  const refreshToken = useState<string | null>('refresh_token', () => null)
  const userEmail = useState<string | null>('user_email', () => null)
  const tenantId = useState<string | null>('tenant_id', () => null)

  const config = useRuntimeConfig()
  const isAuthenticated = computed(() => !!accessToken.value || !!tenantId.value)

  function loadFromStorage() {
    if (!import.meta.client) return
    accessToken.value = localStorage.getItem('access_token')
    refreshToken.value = localStorage.getItem('refresh_token')
    userEmail.value = localStorage.getItem('user_email')
    tenantId.value = localStorage.getItem('tenant_id')
  }

  async function login(email: string, password: string) {
    const res = await fetch(`${config.public.apiUrl}/api/v1/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password, tenant_id: tenantId.value }),
    })
    if (!res.ok) {
      const err = await res.json().catch(() => ({}))
      throw new Error(err.error || 'Login failed')
    }
    const data = await res.json()
    accessToken.value = data.access_token
    refreshToken.value = data.refresh_token || null
    userEmail.value = email
    if (data.tenant_id) tenantId.value = data.tenant_id
    if (import.meta.client) {
      localStorage.setItem('access_token', data.access_token)
      if (data.refresh_token) localStorage.setItem('refresh_token', data.refresh_token)
      localStorage.setItem('user_email', email)
      if (tenantId.value) localStorage.setItem('tenant_id', tenantId.value)
    }
  }

  function logout() {
    accessToken.value = null
    refreshToken.value = null
    userEmail.value = null
    tenantId.value = null
    if (import.meta.client) {
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user_email')
      localStorage.removeItem('tenant_id')
    }
    navigateTo('/login')
  }

  onMounted(loadFromStorage)

  return { accessToken, refreshToken, userEmail, tenantId, isAuthenticated, login, logout, loadFromStorage }
}

export function useApi() {
  const config = useRuntimeConfig()
  const { accessToken, tenantId } = useAuth()

  async function apiFetch<T>(path: string, options: RequestInit = {}): Promise<T> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string> | undefined),
    }
    if (accessToken.value) headers.Authorization = `Bearer ${accessToken.value}`
    if (tenantId.value) {
      headers['X-Tenant-ID'] = tenantId.value
      headers['X-Dev-Tenant-ID'] = tenantId.value
    }

    const res = await fetch(`${config.public.apiUrl}${path}`, { ...options, headers })
    if (!res.ok) {
      const err = await res.json().catch(() => ({ error: res.statusText }))
      throw new Error(err.error || 'API error')
    }
    return res.json() as Promise<T>
  }

  return { apiFetch }
}
