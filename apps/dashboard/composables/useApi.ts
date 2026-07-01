export function useApi() {
  const config = useRuntimeConfig()
  const token = useState<string | null>('auth_token', () => null)
  const tenantId = useState<string | null>('tenant_id', () => null)

  async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string> || {}),
    }
    if (token.value) headers.Authorization = `Bearer ${token.value}`
    if (tenantId.value && !token.value) {
      headers['X-Dev-Tenant-ID'] = tenantId.value
      headers['X-Dev-Role'] = 'tenant_admin'
    }
    const res = await fetch(`${config.public.apiBase}/api/v1${path}`, { ...options, headers })
    if (!res.ok) {
      const text = await res.text()
      throw new Error(text || res.statusText)
    }
    return res.json() as Promise<T>
  }

  async function login(email: string, tidOrSlug: string, password?: string) {
    const body: Record<string, string> = { email, role: 'tenant_admin' }
    if (tidOrSlug.includes('-') && tidOrSlug.length > 30) body.tenant_id = tidOrSlug
    else body.tenant_slug = tidOrSlug
    if (password) body.password = password
    const data = await api<{ access_token: string }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(body),
    })
    token.value = data.access_token
    tenantId.value = tidOrSlug
    if (import.meta.client) {
      localStorage.setItem('auth_token', data.access_token)
      localStorage.setItem('tenant_id', tidOrSlug)
    }
  }

  function restoreAuth() {
    if (import.meta.client) {
      token.value = localStorage.getItem('auth_token')
      tenantId.value = localStorage.getItem('tenant_id')
    }
  }

  return { api, login, token, tenantId, restoreAuth, config }
}
