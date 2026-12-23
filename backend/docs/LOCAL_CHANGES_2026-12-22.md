# ZOLIDO shared backend – local change register
Date: 2026-12-22
Purpose: Track changes made directly in the VPS backend source so they can be included in the next developer source ZIP.

## Platform Fee and free delivery
- Added admin commerce settings endpoints:
  - GET /api/v1/admin/settings/commerce
  - PUT /api/v1/admin/settings/commerce
- Added permission protection for commerce settings (settings.manage).
- Added platform_fee_amount setting (INR; validation range ₹0–₹5,000; max 2 decimal places).
- Added migration 0035_platform_fee (up/down) to add orders.platform_fee_total and initialize platform_fee_amount.
- Extended customer cart response with platform_fee and updated grand_total.
- Extended checkout preview calculation/response to include platform fee.
- Persisted platform_fee_total on order creation and included the fee in order totals.
- Added platform fee to order/invoice data output.
- Delivery fee remains ₹0 (FREE).

## Files touched (backend)
- internal/platformsettings/handler.go (new)
- internal/router/register_modules.go
- migrations/0035_platform_fee.up.sql (new)
- migrations/0035_platform_fee.down.sql (new)
- internal/cart/handler.go
- internal/orders/preview.go
- internal/orders/service.go
- internal/orders/types.go
- internal/orders/repository.go
- internal/orders/handler.go
- internal/labelpdf/invoice.go

## Deployment / verification notes
- Backend binary was rebuilt and deployed to /www/wwwroot/carlitos/backend/zolido-api.
- Previous binary backup: zolido-api.pre-platform-fee-final-20261222.
- zolido-api.service restarted and reported active.
- /health and /health/ready returned HTTP 200; readiness reported DB and Redis true.
- Admin commerce endpoint unauthenticated check returned expected HTTP 401 (authentication required). Authenticated Admin save/read-back and live customer checkout/payment verification are still pending.
- This file is a change register, not a substitute for checking the complete source diff or migration status before packaging the developer ZIP.

## Packaging rule
When preparing the developer handoff ZIP, include the full backend source tree and this register. Exclude .env, credentials, private keys, production database dumps, logs, runtime uploads, and compiled binaries unless separately requested. Verify archive contents before sharing.
