/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>
  export default component
}

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL: string
  readonly VITE_MEDIA_BASE_URL: string
  readonly VITE_SENTRY_DSN?: string
  readonly VITE_APP_ENV?: string
  /** Secret Admin Desk base path, e.g. /z-ops-k7m2/ (Vite also exposes BASE_URL). */
  readonly VITE_ADMIN_BASE?: string
  readonly BASE_URL: string
}
interface ImportMeta {
  readonly env: ImportMetaEnv
}
