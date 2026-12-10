import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

function normalizeAdminBase(raw: string | undefined): string {
  const fallback = '/z-ops-k7m2/'
  let base = (raw || fallback).trim() || fallback
  if (!base.startsWith('/')) base = '/' + base
  if (!base.endsWith('/')) base += '/'
  return base
}

// Admin Desk — secret UI base path (not the public /admin guess).
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const base = normalizeAdminBase(env.VITE_ADMIN_BASE)

  return {
    base,
    plugins: [vue()],
    server: { port: 5175 },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@zolido/types': fileURLToPath(new URL('../../packages/types/src/index.ts', import.meta.url)),
        '@zolido/api-client': fileURLToPath(new URL('../../packages/api-client/src/index.ts', import.meta.url)),
        '@zolido/shared': fileURLToPath(new URL('../../packages/shared/src/index.ts', import.meta.url)),
      },
    },
  }
})
