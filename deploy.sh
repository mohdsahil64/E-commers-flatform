#!/usr/bin/env bash
# =====================================================================
# ZOLIDO - one-command deploy script (run on the VPS)
# ---------------------------------------------------------------------
# Install once (as root):
#   chmod +x /www/wwwroot/carlitos/deploy.sh
#   ln -sf /www/wwwroot/carlitos/deploy.sh /usr/local/bin/deploy
#
# Usage:
#   deploy              # pull + rebuild only what changed
#   deploy --force      # pull + rebuild backend + all frontends
#   bash deploy.sh      # same, from repo root
# =====================================================================
set -euo pipefail

# Prefer the directory this script lives in (works even if cwd is wrong).
SCRIPT_DIR="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}" 2>/dev/null || echo "${BASH_SOURCE[0]}")")" && pwd)"
REPO="${ZOLIDO_REPO:-$SCRIPT_DIR}"
# Legacy aaPanel path (folder name kept for DB/nginx compatibility).
if [ ! -d "$REPO/.git" ] && [ -d /www/wwwroot/carlitos/.git ]; then
  REPO="/www/wwwroot/carlitos"
fi

NGINX="${NGINX_BIN:-/www/server/nginx/sbin/nginx}"
FORCE=0
for arg in "$@"; do
  case "$arg" in
    --force|-f) FORCE=1 ;;
    --help|-h)
      echo "Usage: deploy [--force]"
      exit 0
      ;;
  esac
done

cd "$REPO"

echo "==> Repo: $REPO"

echo "==> [1/5] Fetching latest code..."
git config --global --add safe.directory "$REPO" 2>/dev/null || true
BEFORE="$(git rev-parse HEAD)"
git pull origin main
AFTER="$(git rev-parse HEAD)"

if [ "$BEFORE" = "$AFTER" ] && [ "$FORCE" -eq 0 ]; then
  echo "==> Already up to date. Nothing to deploy."
  echo "    Tip: run  deploy --force  to rebuild anyway."
  exit 0
fi

CHANGED=""
if [ "$BEFORE" != "$AFTER" ]; then
  CHANGED="$(git diff --name-only "$BEFORE" "$AFTER" || true)"
  echo "==> Changed files:"
  echo "$CHANGED" | sed 's/^/      /'
else
  echo "==> No new commits — force rebuild requested."
fi

need_backend=0
need_frontend=0
if [ "$FORCE" -eq 1 ]; then
  need_backend=1
  need_frontend=1
else
  if echo "$CHANGED" | grep -q '^backend/'; then
    need_backend=1
  fi
  if echo "$CHANGED" | grep -qE '^(apps/|packages/|package\.json|package-lock\.json)'; then
    need_frontend=1
  fi
fi

# ---- Backend ----
if [ "$need_backend" -eq 1 ]; then
  echo "==> [2/5] Rebuilding Go binary..."
  (
    cd backend
    go build -buildvcs=false -o zolido-api ./cmd/api
  )
  echo "==> [3/5] Restarting zolido-api..."
  systemctl restart zolido-api
else
  echo "==> [2/5] No backend changes — skipping Go rebuild."
  echo "==> [3/5] Backend restart not needed."
fi

# ---- Frontends ----
# aaPanel often drops immutable dist/.user.ini which blocks Vite/outDir cleanup.
clear_frontend_dist() {
  echo "==> Clearing frontend dist (aaPanel .user.ini locks)..."
  for app in customer-web seller-web admin-web; do
    ini="apps/$app/dist/.user.ini"
    if [ -e "$ini" ]; then
      chattr -i "$ini" 2>/dev/null || true
    fi
    rm -rf "apps/$app/dist"
  done
}

if [ "$need_frontend" -eq 1 ]; then
  echo "==> [4/5] Frontend changed — installing deps + building all apps..."
  clear_frontend_dist
  npm install
  npm run build:all
else
  echo "==> [4/5] No frontend changes — skipping build."
fi

# ---- Nginx ----
echo "==> [5/5] Reloading nginx..."
if [ -x "$NGINX" ]; then
  "$NGINX" -t && "$NGINX" -s reload
else
  echo "WARNING: nginx binary not found at $NGINX — skip reload."
fi

echo ""
echo "==> Deploy complete.  $BEFORE -> $AFTER"
