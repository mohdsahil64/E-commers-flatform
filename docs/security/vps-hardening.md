# VPS security hardening (no Cloudflare)

ZOLIDO’s app-layer protections blunt scripted abuse. On a bare VPS you still
need nginx in front of the Go API for TLS, real client IPs, and request-rate
shielding. Full volumetric DDoS still needs an edge CDN later; this doc covers
what you can do on the VPS today.

## 1. Install nginx configs

```bash
sudo cp infrastructure/nginx/zolido-proxy-params.conf /etc/nginx/zolido-proxy-params.conf
sudo cp infrastructure/nginx/zolido.conf /etc/nginx/sites-available/zolido
sudo ln -sf /etc/nginx/sites-available/zolido /etc/nginx/sites-enabled/zolido
# Edit server_name + ssl_certificate paths, then:
sudo nginx -t && sudo systemctl reload nginx
```

Bind the Go API to localhost only in production (`APP` behind nginx), e.g.
firewall: allow 80/443 public, **do not** expose `:8080` to the internet.

## 2. Production env checklist

```bash
APP_ENV=production
JWT_ACCESS_SECRET=<long random>
JWT_REFRESH_SECRET=<different long random>
PAYMENT_PROVIDER=razorpay
PAYMENT_KEY_ID=rzp_live_...
PAYMENT_KEY_SECRET=...
PAYMENT_WEBHOOK_SECRET=...
SMS_PROVIDER=apihome          # never leave log in production
SMS_API_KEY=...
SHIPPING_WEBHOOK_TOKEN=...    # required if courier webhooks are used
CORS_ALLOWED_ORIGINS=https://zolido.in,https://seller.zolido.in,https://admin.zolido.in
SENTRY_DSN=...
```

The API **refuses to boot** in production with mock payments, default JWT
secrets, missing Razorpay keys, or an unknown `PAYMENT_PROVIDER`.

## 3. What the code already enforces

| Threat | Mitigation |
|--------|------------|
| Fake / free “paid” orders | No mock in prod; unknown providers panic; verify scoped to customer |
| Price tampering | Checkout recomputes from `seller_listings.selling_price` |
| Coupon over-redeem | `FOR UPDATE` + conditional `used_count` bump |
| OTP login bypass (`123456`) | Dev code only when `SMS_PROVIDER=log` **and** not production |
| SMS bombing | 45s per-destination cooldown + auth IP limiter |
| Inventory hold via unpaid orders | Auto-expire `pending_payment` after 30 minutes |
| Blocked user keeps browsing | Live `AccountStatusGuard` on customer/seller |
| Light request floods | nginx `limit_req` + Fiber IP/user limiters |
| Clickjacking / MIME sniff | Security headers on API + nginx |

## 4. Optional next steps

- Fail2ban on nginx 429/401 bursts
- `ufw` default deny + allow 22/80/443 only
- Move tokens to HttpOnly cookies (larger change; needs CSRF)
- Cloudflare free plan later for real DDoS absorption
