/**
 * Shared Sentry bootstrap for the three ZOLIDO Vue portals.
 * When VITE_SENTRY_DSN is empty, init is a no-op (local/dev stays quiet).
 */
import type { App } from 'vue'
import type { Router } from 'vue-router'
import * as Sentry from '@sentry/vue'

export interface SentryPortalOptions {
  app: App
  router: Router
  /** customer | seller | admin — tagged on every event */
  portal: 'customer' | 'seller' | 'admin'
  dsn?: string
  environment?: string
  tracesSampleRate?: number
}

let booted = false

/** initSentry wires Vue + Router error capture. Call once from main.ts before mount. */
export function initSentry(opts: SentryPortalOptions): void {
  const dsn = (opts.dsn ?? '').trim()
  if (!dsn || booted) return
  booted = true

  const environment = opts.environment || import.meta.env.MODE || 'development'
  const tracesSampleRate =
    typeof opts.tracesSampleRate === 'number' ? opts.tracesSampleRate : 0.1

  Sentry.init({
    app: opts.app,
    dsn,
    environment,
    integrations: [
      Sentry.browserTracingIntegration({ router: opts.router }),
      // Session Replay only on errors — keeps free-tier quota usable.
      Sentry.replayIntegration({
        maskAllText: true,
        blockAllMedia: true,
      }),
    ],
    tracesSampleRate,
    replaysSessionSampleRate: 0,
    replaysOnErrorSampleRate: 1.0,
    sendDefaultPii: false,
    beforeSend(event) {
      // Drop noisy cancelled navigations / aborted requests.
      const msg = event.exception?.values?.[0]?.value ?? ''
      if (/NavigationDuplicated|AbortError|Failed to fetch/i.test(msg)) {
        return null
      }
      return event
    },
  })

  Sentry.setTag('portal', opts.portal)

  // Catch anything that escapes Vue's errorHandler.
  window.addEventListener('unhandledrejection', (ev) => {
    Sentry.captureException(ev.reason)
  })
}

/** reportHttpError sends 5xx / network failures from the API client. */
export function reportHttpError(error: unknown, context?: Record<string, unknown>): void {
  if (!booted) return
  Sentry.withScope((scope) => {
    if (context) {
      Object.entries(context).forEach(([k, v]) => scope.setExtra(k, v))
    }
    scope.setLevel('error')
    Sentry.captureException(error)
  })
}

export { Sentry }
