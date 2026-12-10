import { ApiClient, localStorageTokenStore, authApi, adminApi } from '@zolido/api-client'
import { reportHttpError } from '@zolido/shared'

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'

/** SPA login URL under the secret desk base (Vite BASE_URL ends with /). */
function adminLoginURL(reason?: string): string {
  const path = `${import.meta.env.BASE_URL}login`
  return reason ? `${path}?reason=${encodeURIComponent(reason)}` : path
}

export const tokenStore = localStorageTokenStore('zolido_admin')

export const api = new ApiClient({
  baseURL,
  store: tokenStore,
  onAuthError: () => {
    if (typeof window !== 'undefined') window.location.assign(adminLoginURL())
  },
  onHttpError: (error) => {
    reportHttpError(error, {
      url: error.config?.url,
      method: error.config?.method,
      status: error.response?.status,
      portal: 'admin',
    })
  },
})

export const auth = authApi(api)
export const admin = adminApi(api)
export const MEDIA_BASE = import.meta.env.VITE_MEDIA_BASE_URL || 'http://localhost:8080/media'

// ── Global loading indicator ────────────────────────────────────────
// Every API request drives the small centered spinner (see RouteLoader.vue):
// visible while any request is in flight, hidden the instant the last one
// settles. Loader store imported lazily so this module doesn't require Pinia
// to be initialised at import time.
import { useLoaderStore } from '@/stores/loader'
function loader() {
  try { return useLoaderStore() } catch { return null }
}
api.http.interceptors.request.use((config) => {
  loader()?.begin()
  return config
})
api.http.interceptors.response.use(
  (res) => { loader()?.end(); return res },
  (err) => { loader()?.end(); return Promise.reject(err) },
)

// If the server says this account has been disabled (or must finish its
// first-login setup), the session is no longer valid even though the token has
// not expired yet — drop it and send the person to the sign-in page.
api.http.interceptors.response.use(undefined, (err) => {
  const code = err?.response?.data?.error?.code
  if (err?.response?.status === 403 && (code === 'account_inactive' || code === 'password_change_required')) {
    tokenStore.clear()
    if (typeof window !== 'undefined' && !window.location.pathname.endsWith('/login')) {
      window.location.assign(adminLoginURL(code))
    }
  }
  return Promise.reject(err)
})
