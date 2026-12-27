#!/usr/bin/env bash
# =====================================================================
# ZOLIDO - one-command deploy (run on the VPS as root)
# ---------------------------------------------------------------------
# Install once:
#   chmod +x /www/wwwroot/carlitos/deploy.sh
#   ln -sf /www/wwwroot/carlitos/deploy.sh /usr/local/bin/deploy
#
# Usage:
#   deploy              pull + deploy what changed
#   deploy --force      rebuild and redeploy everything
#
# One run does all of this:
#   1. git pull
#   2. build Go binaries (api, worker, migrate) -- nothing is touched if the
#      build fails
#   3. database backup (pg_dump) + migrations
#   4. systemd: N API copies (zolido-api@PORT) + 1 queue worker, created
#      from the old zolido-api unit's settings on first run
#   5. rolling restart, one copy at a time, each health-checked
#   6. nginx load balancer (upstream) on the aaPanel site, tested with
#      nginx -t and rolled back automatically if the test fails
#   7. frontend build (only when frontend files changed)
#
# Settings (optional) in /etc/zolido/deploy.conf, e.g.
#   USE_REDIS=0                  # default. No Redis: ONE API copy, everything in memory
#   USE_REDIS=1                  # Redis installed: several API copies + e-mail worker
#   API_PORTS="8080 8081 8082"   # one API copy per port (with USE_REDIS=1)
#   RUN_WORKER=1                 # 1 = separate e-mail worker service (needs Redis)
#   DB_MAX_CONNS=20              # DB connections per API copy
#   CLOUDFLARE=0                 # 1 = site is behind Cloudflare (real visitor IP)
#   NGINX_VHOST=/www/server/panel/vhost/nginx/www.zolido.in.conf
# =====================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}" 2>/dev/null || echo "${BASH_SOURCE[0]}")")" && pwd)"
REPO="${ZOLIDO_REPO:-$SCRIPT_DIR}"
if [ ! -d "$REPO/.git" ] && [ -d /www/wwwroot/carlitos/.git ]; then
  REPO="/www/wwwroot/carlitos"
fi
BACKEND="$REPO/backend"

# ---- settings ----------------------------------------------------------------
USE_REDIS=0                  # 1 only if you run Redis: enables several API copies
API_PORTS="8080 8081 8082"   # used only when USE_REDIS=1 (otherwise the first port only)
RUN_WORKER=1
DB_MAX_CONNS=20
CLOUDFLARE=0
NGINX_VHOST="/www/server/panel/vhost/nginx/www.zolido.in.conf"
NGINX="${NGINX_BIN:-/www/server/nginx/sbin/nginx}"
NGINX_CONF_DIR="/www/server/nginx/conf"
BACKUP_DIR="/www/backup/zolido-db"
[ -f /etc/zolido/deploy.conf ] && . /etc/zolido/deploy.conf

FORCE=0
for arg in "$@"; do
  case "$arg" in
    --force|-f) FORCE=1 ;;
    --help|-h) sed -n '2,32p' "$0"; exit 0 ;;
  esac
done

say()  { echo "==> $*"; }
warn() { echo "WARNING: $*" >&2; }

cd "$REPO"
say "Repo: $REPO"

# ---- 1. pull -----------------------------------------------------------------
say "[1/7] Fetching latest code..."
git config --global --add safe.directory "$REPO" 2>/dev/null || true
BEFORE="$(git rev-parse HEAD)"
# Files edited by hand on the server would make the pull fail. Keep them in a
# stash (nothing is lost: git stash list / git stash show -p) and pull clean.
if [ -n "$(git status --porcelain --untracked-files=normal)" ]; then
  say "Local changes on the server found; saving them to a git stash first."
  git stash push -u -m "deploy-autostash-$(date +%Y%m%d-%H%M%S)" >/dev/null
fi
git pull origin main
AFTER="$(git rev-parse HEAD)"

if [ "$BEFORE" = "$AFTER" ] && [ "$FORCE" -eq 0 ]; then
  say "Already up to date. Nothing to deploy. (deploy --force to redeploy anyway)"
  exit 0
fi

CHANGED=""
if [ "$BEFORE" != "$AFTER" ]; then
  CHANGED="$(git diff --name-only "$BEFORE" "$AFTER" || true)"
fi
need_backend=0; need_frontend=0; need_infra=0
if [ "$FORCE" -eq 1 ]; then
  need_backend=1; need_frontend=1; need_infra=1
else
  echo "$CHANGED" | grep -q '^backend/' && need_backend=1
  echo "$CHANGED" | grep -qE '^(apps/|packages/|package\.json|package-lock\.json)' && need_frontend=1
  echo "$CHANGED" | grep -qE '^(infrastructure/|deploy\.sh)' && need_infra=1
fi
# First run of the scaled setup: always do backend + infra.
if ! ls /etc/systemd/system/zolido-api@.service >/dev/null 2>&1; then
  need_backend=1; need_infra=1
fi

# ---- helpers -----------------------------------------------------------------
# Value of KEY from the backend env files (same priority the Go app uses).
env_value() {
  local key="$1" f v
  for f in "$BACKEND/.env.production" "$REPO/.env.production" "$BACKEND/.env" "$REPO/.env"; do
    [ -f "$f" ] || continue
    v="$(grep -E "^[[:space:]]*${key}=" "$f" | tail -n1 | cut -d= -f2- | sed -e 's/^["'\'']//' -e 's/["'\'']$//')"
    if [ -n "$v" ]; then echo "$v"; return 0; fi
  done
  return 1
}

find_bin() {
  local name="$1" p
  for p in "$(command -v "$name" 2>/dev/null || true)" /www/server/pgsql/bin/"$name" /usr/lib/postgresql/*/bin/"$name"; do
    [ -n "$p" ] && [ -x "$p" ] && { echo "$p"; return 0; }
  done
  return 1
}

wait_healthy() {
  local port="$1" i
  for i in $(seq 1 40); do
    curl -fsS "http://127.0.0.1:${port}/health" >/dev/null 2>&1 && return 0
    sleep 1
  done
  return 1
}

# Lines inherited from the original single-instance unit (env file, user...).
OLD_UNIT="$(systemctl show -p FragmentPath --value zolido-api 2>/dev/null || true)"
# Falls back to the generated template once the old unit file is gone.
inherited_lines() {
  local src=""
  if [ -n "$OLD_UNIT" ] && [ -f "$OLD_UNIT" ]; then src="$OLD_UNIT"
  elif [ -f /etc/systemd/system/zolido-api@.service ]; then src=/etc/systemd/system/zolido-api@.service
  fi
  [ -n "$src" ] || return 0
  grep -E '^(EnvironmentFile|User|Group|Environment)=' "$src" | grep -vE 'APP_PORT|QUEUE_WORKERS|DB_MAX_CONNS' || true
}

# Redis decides whether several copies are safe (shared OTP, limits, chat).
REDIS_OK=0
if [ "$USE_REDIS" -eq 1 ] && REDIS_CLI="$(command -v redis-cli 2>/dev/null)"; then
  REDIS_URL="$(env_value REDIS_URL || echo redis://127.0.0.1:6379/0)"
  if "$REDIS_CLI" -u "$REDIS_URL" ping 2>/dev/null | grep -q PONG; then REDIS_OK=1; fi
fi
PORT_COUNT="$(echo $API_PORTS | wc -w | tr -d ' ')"
if [ "$REDIS_OK" -eq 0 ] && [ "$PORT_COUNT" -gt 1 ]; then
  [ "$USE_REDIS" -eq 1 ] && warn "USE_REDIS=1 but Redis is not reachable (redis-cli ping)."
  say "No Redis: running ONE API copy (several copies need Redis to share OTP codes, rate limits and live chat)."
  API_PORTS="$(echo $API_PORTS | awk '{print $1}')"
  PORT_COUNT=1
fi
REDIS_ENV=""
[ "$REDIS_OK" -eq 1 ] || REDIS_ENV="REDIS_URL=off"   # skip the Redis connection attempt at startup
[ "$REDIS_OK" -eq 0 ] && RUN_WORKER=0   # worker reads its jobs from Redis
API_QUEUE_WORKERS=0
[ "$RUN_WORKER" -eq 1 ] || API_QUEUE_WORKERS=2

# ---- 2. build ----------------------------------------------------------------
if [ "$need_backend" -eq 1 ]; then
  say "[2/7] Building Go binaries..."
  (
    cd "$BACKEND"
    go build -buildvcs=false -o zolido-api.new ./cmd/api
    go build -buildvcs=false -o zolido-worker.new ./cmd/worker
    go build -buildvcs=false -o zolido-migrate.new ./cmd/migrate
  ) || { rm -f "$BACKEND"/zolido-*.new; warn "Build failed. Nothing was changed on the server."; exit 1; }

  # ---- 3. backup + migrate ---------------------------------------------------
  say "[3/7] Database backup + migrations..."
  DB_URL="$(env_value DATABASE_URL || true)"
  if [ -z "$DB_URL" ]; then
    PU="$(env_value POSTGRES_USER || true)"; PP="$(env_value POSTGRES_PASSWORD || true)"
    PH="$(env_value POSTGRES_HOST || echo 127.0.0.1)"; PO="$(env_value POSTGRES_PORT || echo 5432)"
    PD="$(env_value POSTGRES_DB || true)"
    [ -n "$PU" ] && [ -n "$PD" ] && DB_URL="postgres://${PU}:${PP}@${PH}:${PO}/${PD}"
  fi
  if PG_DUMP="$(find_bin pg_dump)" && [ -n "$DB_URL" ]; then
    mkdir -p "$BACKUP_DIR"; chmod 700 "$BACKUP_DIR"
    file="$BACKUP_DIR/zolido-$(date +%Y%m%d-%H%M%S).dump"
    if "$PG_DUMP" -Fc -f "$file" "$DB_URL"; then
      echo "      backup: $file"
      ls -1t "$BACKUP_DIR"/zolido-*.dump 2>/dev/null | tail -n +11 | xargs -r rm -f   # keep last 10
    else
      rm -f "$file"
      warn "pg_dump failed. Stopping before migrations (set DATABASE_URL in .env.production)."
      rm -f "$BACKEND"/zolido-*.new; exit 1
    fi
  else
    warn "pg_dump or DATABASE_URL not found; migrating WITHOUT a backup."
  fi
  (
    cd "$BACKEND"
    # Same environment as the service (APP_ENV, env file...).
    eval "$(inherited_lines | sed -n 's/^Environment=\(.*\)$/export \1/p')"
    for f in $(inherited_lines | sed -n 's/^EnvironmentFile=-\{0,1\}\(.*\)$/\1/p'); do
      [ -f "$f" ] && { set -a; . "$f"; set +a; }
    done
    ./zolido-migrate.new up
  ) || { rm -f "$BACKEND"/zolido-*.new; warn "Migration failed. Old version still running. Backup is in $BACKUP_DIR"; exit 1; }

  for b in api worker migrate; do mv -f "$BACKEND/zolido-$b.new" "$BACKEND/zolido-$b"; done
fi

# ---- 4. systemd units --------------------------------------------------------
write_units() {
  local inh; inh="$(inherited_lines)"
  cat > /etc/systemd/system/zolido-api@.service <<EOF
# Generated by deploy.sh. One ZOLIDO API copy per port: zolido-api@8080 ...
[Unit]
Description=ZOLIDO API (port %i)
After=network-online.target postgresql.service redis.service redis-server.service
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=$BACKEND
$inh
# env(1) sets these last, so they win over any env file.
ExecStart=/usr/bin/env APP_PORT=%i QUEUE_WORKERS=$API_QUEUE_WORKERS DB_MAX_CONNS=$DB_MAX_CONNS $REDIS_ENV $BACKEND/zolido-api
Restart=always
RestartSec=3
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF
  cat > /etc/systemd/system/zolido-worker.service <<EOF
# Generated by deploy.sh. Sends queued e-mails (no HTTP port).
[Unit]
Description=ZOLIDO queue worker
After=network-online.target redis.service redis-server.service
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=$BACKEND
$inh
ExecStart=/usr/bin/env QUEUE_WORKERS=4 DB_MAX_CONNS=5 $BACKEND/zolido-worker
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
}

if [ "$need_backend" -eq 1 ] || [ "$need_infra" -eq 1 ]; then
  say "[4/7] systemd: API ports [$API_PORTS], worker=$RUN_WORKER"
  write_units

  # ---- 5. rolling restart ----------------------------------------------------
  say "[5/7] Rolling restart (one copy at a time)..."
  first="$(echo $API_PORTS | awk '{print $1}')"
  # Start / restart every copy except the first; the old single service may
  # still hold the first port.
  for port in $API_PORTS; do
    [ "$port" = "$first" ] && continue
    systemctl enable "zolido-api@$port" >/dev/null 2>&1
    systemctl restart "zolido-api@$port"
    wait_healthy "$port" && echo "      zolido-api@$port healthy" || { warn "zolido-api@$port did not become healthy: journalctl -u zolido-api@$port -n 50"; exit 1; }
  done
  # Hand the first port over from the old unit (a few seconds on that port
  # only; the other copies keep serving once nginx balances).
  if systemctl is-active --quiet zolido-api 2>/dev/null || systemctl is-enabled --quiet zolido-api 2>/dev/null; then
    systemctl disable --now zolido-api >/dev/null 2>&1 || true
    echo "      old zolido-api service stopped and disabled"
  fi
  systemctl enable "zolido-api@$first" >/dev/null 2>&1
  systemctl restart "zolido-api@$first"
  wait_healthy "$first" && echo "      zolido-api@$first healthy" || { warn "zolido-api@$first did not become healthy: journalctl -u zolido-api@$first -n 50"; exit 1; }

  # Stop copies on ports no longer listed.
  for unit in $(systemctl list-units --type=service --all --no-legend 'zolido-api@*' 2>/dev/null | awk '{print $1}'); do
    p="${unit#zolido-api@}"; p="${p%.service}"
    case " $API_PORTS " in *" $p "*) ;; *) systemctl disable --now "$unit" >/dev/null 2>&1 || true; echo "      stopped $unit (not in API_PORTS)";; esac
  done

  if [ "$RUN_WORKER" -eq 1 ]; then
    systemctl enable zolido-worker >/dev/null 2>&1
    systemctl restart zolido-worker
    echo "      zolido-worker running"
  else
    systemctl disable --now zolido-worker >/dev/null 2>&1 || true
  fi
else
  say "[4/7] No backend/infra changes: services left as they are."
  say "[5/7] Restart not needed."
fi

# ---- 6. nginx load balancer --------------------------------------------------
configure_nginx() {
  [ -x "$NGINX" ] || { warn "nginx not found at $NGINX; skipping load balancer setup."; return 0; }
  [ -f "$NGINX_VHOST" ] || { warn "vhost $NGINX_VHOST not found; set NGINX_VHOST in /etc/zolido/deploy.conf"; return 0; }

  local up="$NGINX_CONF_DIR/zolido-upstream.conf" stamp; stamp="$(date +%Y%m%d%H%M%S)"
  {
    echo "# Generated by deploy.sh. API load balancer (least connections)."
    echo "upstream zolido_api_pool {"
    echo "    least_conn;"
    for port in $API_PORTS; do echo "    server 127.0.0.1:$port max_fails=3 fail_timeout=15s;"; done
    echo "    keepalive 64;"
    echo "}"
    if [ "$CLOUDFLARE" -eq 1 ]; then
      echo "include $NGINX_CONF_DIR/zolido-cloudflare-realip.conf;"
    fi
  } > "$up.new"
  [ "$CLOUDFLARE" -eq 1 ] && cp "$REPO/infrastructure/nginx/cloudflare-realip.conf" "$NGINX_CONF_DIR/zolido-cloudflare-realip.conf"
  [ -f "$up" ] && cp "$up" "$up.bak.$stamp"
  mv "$up.new" "$up"

  # Files that proxy to the API: the vhost and aaPanel's proxy/ includes.
  local site files f changed=()
  site="$(basename "$NGINX_VHOST" .conf)"
  files="$NGINX_VHOST $(ls /www/server/panel/vhost/nginx/proxy/"$site"/*.conf 2>/dev/null || true)"
  for f in $files; do
    if grep -qE 'proxy_pass[[:space:]]+http://(127\.0\.0\.1|localhost):8080' "$f"; then
      cp "$f" "$f.bak.$stamp"; changed+=("$f")
      sed -i -E 's#proxy_pass([[:space:]]+)http://(127\.0\.0\.1|localhost):8080/?#proxy_pass\1http://zolido_api_pool#' "$f"
    fi
  done
  if ! grep -q "zolido-upstream.conf" "$NGINX_VHOST"; then
    [ -f "$NGINX_VHOST.bak.$stamp" ] || { cp "$NGINX_VHOST" "$NGINX_VHOST.bak.$stamp"; changed+=("$NGINX_VHOST"); }
    sed -i "1i include $up;" "$NGINX_VHOST"
  fi

  if "$NGINX" -t >/dev/null 2>&1; then
    "$NGINX" -s reload
    echo "      nginx: load balancing over [$API_PORTS]"
  else
    warn "nginx -t failed; restoring previous config:"
    "$NGINX" -t || true
    for f in ${changed[@]+"${changed[@]}"}; do [ -f "$f.bak.$stamp" ] && cp "$f.bak.$stamp" "$f"; done
    [ -f "$up.bak.$stamp" ] && cp "$up.bak.$stamp" "$up"
    "$NGINX" -t >/dev/null 2>&1 && "$NGINX" -s reload
  fi

  configure_compression

  # Checks that need a human (cannot be patched safely by sed).
  if ! cat $files | grep -q 'X-Real-IP'; then
    warn "No 'proxy_set_header X-Real-IP \$remote_addr;' in the /api/ proxy. Add it in aaPanel > Site > Reverse proxy > Config."
  fi
  if ! cat $files | grep -qi 'upgrade'; then
    warn "WebSocket headers missing for live chat. Add to the /api/ proxy: proxy_set_header Upgrade \$http_upgrade; proxy_set_header Connection \"upgrade\"; proxy_read_timeout 3600s;"
  fi
}

# Brotli (and gzip if nginx has none) for the site. Only kept when nginx -t
# accepts it, so a server without the Brotli module just keeps gzip.
configure_compression() {
  local nconf="$NGINX_CONF_DIR/nginx.conf" inc stamp
  stamp="$(date +%Y%m%d%H%M%S)"
  try_include() {  # file-in-repo  name-in-conf-dir
    cp "$REPO/infrastructure/nginx/$1" "$NGINX_CONF_DIR/$2"
    if grep -q "$2" "$NGINX_VHOST"; then return 0; fi
    cp "$NGINX_VHOST" "$NGINX_VHOST.bak.$stamp"
    sed -i "1i include $NGINX_CONF_DIR/$2;" "$NGINX_VHOST"
    if "$NGINX" -t >/dev/null 2>&1; then
      "$NGINX" -s reload; echo "      nginx: $2 enabled"; return 0
    fi
    cp "$NGINX_VHOST.bak.$stamp" "$NGINX_VHOST"; rm -f "$NGINX_CONF_DIR/$2"
    return 1
  }
  if ! grep -rqiE '^[[:space:]]*gzip[[:space:]]+on' "$nconf" 2>/dev/null; then
    try_include zolido-compression-gzip.conf zolido-compression-gzip.conf || true
  fi
  if grep -rqiE '^[[:space:]]*brotli[[:space:]]+on' "$nconf" "$NGINX_VHOST" 2>/dev/null; then
    echo "      nginx: Brotli already enabled"
  elif ! try_include zolido-compression.conf zolido-compression.conf; then
    echo "      nginx: Brotli module not available; gzip stays on (install ngx_brotli in aaPanel to enable Brotli)"
  fi
}

say "[6/7] nginx load balancer..."
if [ "$need_backend" -eq 1 ] || [ "$need_infra" -eq 1 ]; then
  configure_nginx
else
  [ -x "$NGINX" ] && "$NGINX" -t >/dev/null 2>&1 && "$NGINX" -s reload
fi

# ---- 7. frontends ------------------------------------------------------------
clear_frontend_dist() {
  for app in customer-web seller-web admin-web; do
    ini="apps/$app/dist/.user.ini"
    [ -e "$ini" ] && chattr -i "$ini" 2>/dev/null || true
    rm -rf "apps/$app/dist"
  done
}
if [ "$need_frontend" -eq 1 ]; then
  say "[7/7] Building frontends..."
  clear_frontend_dist
  npm install
  npm run build:all
else
  say "[7/7] No frontend changes; skipping build."
fi

# ---- summary -----------------------------------------------------------------
echo ""
say "Deploy complete.  ${BEFORE:0:7} -> ${AFTER:0:7}"
for port in $API_PORTS; do
  r="$(curl -fsS "http://127.0.0.1:${port}/health/ready" 2>/dev/null || echo 'DOWN')"
  echo "      :$port  $r"
done
if [ "$REDIS_OK" -eq 1 ]; then
  echo "      email queue pending: $("$REDIS_CLI" -u "$REDIS_URL" LLEN zolido:queue:email 2>/dev/null || echo ?)   failed: $("$REDIS_CLI" -u "$REDIS_URL" LLEN zolido:queue:email:dead 2>/dev/null || echo ?)"
fi
if PSQL="$(find_bin psql)" && [ -n "${DB_URL:-}" ]; then
  maxc="$("$PSQL" "$DB_URL" -tAc 'SHOW max_connections' 2>/dev/null || true)"
  need=$(( PORT_COUNT * DB_MAX_CONNS + 5 ))
  if [ -n "$maxc" ] && [ "$need" -ge "$maxc" ]; then
    warn "Postgres max_connections=$maxc but API copies may open $need. Lower DB_MAX_CONNS or raise max_connections."
  fi
fi
