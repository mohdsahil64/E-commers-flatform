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
let sentryEnvironment = 'development'

/** True when the browser never reached the API (offline / API not running). */
function isConnectivityFailure(error: unknown): boolean {
  const err = error as {
    message?: string
    code?: string
    name?: string
    response?: unknown
  } | null
  if (!err || err.response) return false
  const code = String(err.code || '')
  const msg = String(err.message || '')
  return (
    code === 'ERR_NETWORK' ||
    code === 'ECONNABORTED' ||
    /Network Error|Failed to fetch|Load failed|networkerror/i.test(msg)
  )
}

function isDevEnvironment(env = sentryEnvironment): boolean {
  return env === 'development' || env === 'dev' || import.meta.env.DEV === true
}

/** initSentry wires Vue + Router error capture. Call once from main.ts before mount. */
export function initSentry(opts: SentryPortalOptions): void {
  const dsn = (opts.dsn ?? '').trim()
  if (!dsn || booted) return
  booted = true

  sentryEnvironment = opts.environment || import.meta.env.MODE || 'development'
  const tracesSampleRate =
    typeof opts.tracesSampleRate === 'number' ? opts.tracesSampleRate : 0.1

  Sentry.init({
    app: opts.app,
    dsn,
    environment: sentryEnvironment,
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
      // Local DSN + API-down floods Sentry with Axios "Network Error" — keep
      // production connectivity signals, drop them in development.
      if (
        isDevEnvironment(event.environment || sentryEnvironment) &&
        /Network Error/i.test(msg)
      ) {
        return null
      }
      return event
    },
  })

  Sentry.setTag('portal', opts.portal)

  // Catch anything that escapes Vue's errorHandler.
  window.addEventListener('unhandledrejection', (ev) => {
    if (isDevEnvironment() && isConnectivityFailure(ev.reason)) return
    Sentry.captureException(ev.reason)
  })
}

/** reportHttpError sends 5xx / network failures from the API client. */
export function reportHttpError(error: unknown, context?: Record<string, unknown>): void {
  if (!booted) return
  // Home and other screens already degrade when the API is unreachable; reporting
  // every local "backend not running" hit only burns quota (see E-COMMERS-FLATFORM-2).
  if (isDevEnvironment() && isConnectivityFailure(error)) return
  Sentry.withScope((scope) => {
    if (context) {
      Object.entries(context).forEach(([k, v]) => scope.setExtra(k, v))
    }
    scope.setLevel('error')
    Sentry.captureException(error)
  })
}

export { Sentry }
