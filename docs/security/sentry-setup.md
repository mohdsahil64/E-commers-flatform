# Sentry setup (free account)

ZOLIDO reports crashes and unexpected 500s to Sentry when a DSN is configured.
With an empty DSN the app behaves exactly as before (no network calls to Sentry).

## 1. Create a free Sentry account

1. Open https://sentry.io/signup/ and create an account (Developer plan is free).
2. Create an organization (e.g. `zolido`).
3. Create **two** projects (recommended):
   - `zolido-api` — platform **Go**
   - `zolido-web` — platform **Vue**
4. Copy each project's **DSN** from *Settings → Client Keys (DSN)*.

## 2. Backend (Go API)

In `.env` / `.env.production` on the VPS:

```bash
SENTRY_DSN=https://xxxx@o0.ingest.sentry.io/yyyy
SENTRY_TRACES_SAMPLE_RATE=0.1
APP_ENV=production
```

Restart the API. On boot you should see `sentry enabled` in the logs.
Without `SENTRY_DSN`, logs show `sentry disabled (SENTRY_DSN empty)`.

What gets reported:

- Panics (with stack + request path/method/request id)
- Unexpected 500 responses from the central error handler
- Client always still sees a generic `"Something went wrong"` message

## 3. Frontends (customer / seller / admin)

In each app `.env` / production env:

```bash
VITE_SENTRY_DSN=https://xxxx@o0.ingest.sentry.io/zzzz
VITE_APP_ENV=production
```

You can reuse one Vue project DSN for all three portals — events are tagged with
`portal=customer|seller|admin`.

Rebuild / redeploy the SPAs after setting the env vars (`VITE_*` are baked in at
build time).

What gets reported:

- Vue render / lifecycle errors
- Unhandled promise rejections
- Axios 5xx / network failures (via `onHttpError`)
- Session Replay **only on errors** (masks text, blocks media)

## 4. Verify

1. Temporarily throw in a Vue component or hit a broken API route.
2. Open Sentry → Issues — you should see the event within ~30s with stack,
   portal tag, environment, and (for API) request id / path.

## 5. Quota tips (free tier)

- Keep `SENTRY_TRACES_SAMPLE_RATE` / frontend `tracesSampleRate` at `0.1` or lower.
- Replay is error-only (`replaysSessionSampleRate: 0`).
- Filter bot noise in Sentry *Inbound Filters* if needed.
