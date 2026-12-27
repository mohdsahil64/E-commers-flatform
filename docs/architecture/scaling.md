# ZOLIDO scaling guide: indexing, load balancer, queue

Is doc mein samjhaya hai ki site ko fast aur zyada users ke liye ready rakhne ke liye kya lagaya gaya hai, aur VPS par kaise on karna hai.

```
                 users (browser / app)
                          │
                    ┌─────▼─────┐
                    │   nginx   │  TLS + rate limit + LOAD BALANCER
                    └─────┬─────┘
          ┌───────────────┼───────────────┐
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼─────┐
    │ API :8080 │   │ API :8081 │   │ API :8082 │   (same Go binary, 3 copies)
    └─────┬─────┘   └─────┬─────┘   └─────┬─────┘
          │   push email job / pub-sub chat / job locks
          ├───────────────┬───────────────┤
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼──────────┐
    │ Postgres  │   │   Redis   │◄──┤ zolido-worker  │ (emails bhejta hai)
    │ (indexes) │   │ queue+lock│   └────────────────┘
    └───────────┘   └───────────┘
```

> **Redis optional hai.** Redis ke bina app ek hi API server par chalta hai (OTP, rate limits, login guard, live chat aur email sab server ki memory mein). `deploy.sh` ka default `USE_REDIS=0` yahi karta hai. Kai API copies (load balancer) tabhi safe hain jab Redis ho (`/etc/zolido/deploy.conf` mein `USE_REDIS=1`). Load balancer ke bina bhi indexes, read replicas, circuit breaker aur idempotency keys kaam karte hain, kyunki woh Postgres par hain.


## 1. Database indexing (fast load)

**Kya hai:** index ek kitaab ki "index page" jaisa hai. Index ke bina Postgres ko poori table padhni padti hai (jaise 1 lakh orders mein se ek customer ke orders dhoondhna). Index ke saath woh seedha sahi rows par jata hai, aur rows pehle se sorted milti hain (newest first).

**Kya lagaya:** `backend/migrations/0039_performance_indexes.up.sql`. Har index ek asli query ke liye hai:

| Page / kaam | Index |
|---|---|
| Storefront listing, category / gender page | `ix_products_approved_*`, `ix_seller_listings_product_active_price` |
| Product card ki main photo, "3 photos" rule | `ix_product_images_product_order` |
| Seller "My products" | `ix_products_seller_created`, `ix_products_seller_status_created` |
| Customer "My orders" | `ix_orders_customer_created` |
| Seller orders, shipments, returns | `ix_order_items_seller_*`, `ix_shipments_seller_created`, `ix_returns_seller_created` |
| Admin lists (orders, products, returns, reviews) | `ix_*_status_created` |
| Notification bell + unread count | `ix_notifications_user_created`, `ix_notifications_user_unread` |
| Login (email), sessions | `ix_users_lower_email`, `ix_refresh_tokens_user_active` |
| Unpaid order cleanup job | `ix_orders_pending_payment_created` |

Pehle se jo index the (status, foreign keys, search ke liye trigram / full-text), unhe dobara nahi banaya gaya.

**Har column par index kyun nahi?** Har index se INSERT/UPDATE thoda slow hota hai aur disk space lagti hai. Isliye index sirf un columns par hain jo `WHERE` / `ORDER BY` mein use hote hain.

**Chalana:**
```bash
cd /www/wwwroot/carlitos/backend && ./zolido-migrate up
```
Bade DB par yeh kam traffic ke time chalao. Index banate waqt us table par writes thodi der ruk jati hain.

**Slow query kaise pakdein:** psql mein `EXPLAIN ANALYZE <query>;` chalao. Agar output mein `Seq Scan` aur bada time dikhe, toh index chahiye.

## 2. Load balancer (server par load kam)

**Kya hai:** ek API server ki jagah 3 copies chalti hain (ports 8080, 8081, 8082). nginx har request ko us copy par bhejta hai jiske paas sabse kam kaam hai (`least_conn`). Agar ek copy crash ho jaye, toh nginx use 15 second ke liye skip karta hai aur baaki copies site chalati rehti hain.

**Multi-server ke liye code mein kya badla:**
- **Live support chat (WebSocket):** customer server A par connected ho sakta hai aur seller ka reply server B par aa sakta hai. Ab har event Redis pub/sub se sab servers tak pahunchta hai (`internal/support/hub.go`).
- **Background jobs:** unpaid orders expire karna aur auto-settlement har server par chalte the. Ab Redis lock (`TryLock`) se ek tick par sirf ek server chalata hai.
- **DB connections:** har copy 20 connections leti hai (`DB_MAX_CONNS`). 3 copies × 20 = 60, jo Postgres ke 100 ke limit se kam hai. 4 se zyada copies chalani ho toh `DB_MAX_CONNS` kam karo, ya Postgres `max_connections` badhao.
- **Media:** Cloudinary par hai, isliye har copy ek hi images dekhti hai.

**Ab yeh sab `deploy` khud karta hai:** systemd units, rolling restart, nginx upstream, aur DB backup ke baad migrations. Settings `/etc/zolido/deploy.conf` mein hoti hain (`API_PORTS`, `RUN_WORKER`, `DB_MAX_CONNS`, `CLOUDFLARE`, `NGINX_VHOST`). Neeche diye manual steps sirf reference ke liye hain.

**VPS par manual tarika (reference):**
```bash
cd /www/wwwroot/carlitos
cp infrastructure/systemd/zolido-api@.service infrastructure/systemd/zolido-worker.service /etc/systemd/system/
cd backend && go build -buildvcs=false -o zolido-api ./cmd/api && go build -buildvcs=false -o zolido-worker ./cmd/worker
systemctl daemon-reload
systemctl disable --now zolido-api
systemctl enable --now zolido-api@8080 zolido-api@8081 zolido-api@8082 zolido-worker
```
Phir `infrastructure/nginx/zolido-upstream.conf` ke upar likhe steps se aaPanel nginx config mein `proxy_pass http://zolido_api_pool;` lagao, aur `nginx -t && nginx -s reload` chalao.

Iske baad `deploy` har copy ko ek-ek karke restart karta hai (rolling restart), isliye deploy ke time site down nahi hoti.

**Aur copies chahiye?** `systemctl enable --now zolido-api@8083` chalao, upstream mein `server 127.0.0.1:8083 ...;` line add karo, aur nginx reload karo.

**Dhyan do:** ek VPS par 3 copies se CPU cores ka poora use hota hai aur crash se bachav milta hai. Lekin agar VPS khud down ho, toh sab down hoga. Agla step hai do VPS aur ek managed load balancer, aur Postgres ko alag server par chalana.

## 3. Queue (emails background mein)

**Problem pehle:** order place hone par email API ke andar ek goroutine se jata tha. Server restart ho toh woh email kho jata tha, aur SMTP slow ho toh API par load badhta tha.

**Ab:** API sirf ek "job" Redis list `zolido:queue:email` mein daalta hai, jo kuch milliseconds ka kaam hai. `zolido-worker` process job uthata hai aur email bhejta hai.
- **Fail ho toh:** worker 2, 4 aur 8 second baad retry karta hai.
- **4 baar fail:** job `zolido:queue:email:dead` list mein chala jata hai, taaki baad mein dekh sako.
- **Ek job ek baar:** Redis har job sirf ek worker ko deta hai, chahe kitne bhi workers chal rahe hon.
- **Redis down ho:** email seedha bhej diya jata hai, pehle jaisa.

Code: `backend/internal/queue/queue.go` aur `backend/cmd/worker/main.go`.

**Settings:**
- `QUEUE_WORKERS=0` API copies par: woh sirf job daalte hain.
- `QUEUE_WORKERS=4` worker par.
- Agar worker service nahi chalate, toh API par `QUEUE_WORKERS=2` rakho. Default bhi yahi hai, isliye local dev mein kuch extra nahi chahiye.

**Queue check karna:**
```bash
redis-cli LLEN zolido:queue:email          # kitne email pending
redis-cli LLEN zolido:queue:email:dead     # kitne fail hue
redis-cli LRANGE zolido:queue:email:dead 0 5
```
Pending zyada badh rahe ho toh worker mein `QUEUE_WORKERS` badhao, ya ek aur worker process chalao.

## 4. Database read replicas (read copies, write sirf original par)

**Kya hai:** original Postgres (primary) ki ek ya zyada live copies (replicas) hoti hain. Postgres "streaming replication" se primary ka har change kuch milliseconds mein replica par aa jata hai. Replica sirf read karta hai: koi bhi INSERT/UPDATE/DELETE wahan reject ho jata hai.

```
   writes + seller/admin/cart/orders ──► PRIMARY ──(WAL stream)──► REPLICA 1, REPLICA 2
   storefront listing / product page / sitemap ──────────────────► (healthy replica, round-robin)
```

**Code mein kya hai:**
- **`internal/database/replica.go`:** yeh `DATABASE_READ_URLS` env se replicas jodta hai. `DB.Reader()` ek healthy replica deta hai (round-robin). Koi replica na ho, band ho, ya `DB_READ_MAX_LAG_SECONDS` (default 10 sec) se zyada peeche ho, toh primary deta hai. Har 5 second mein replica ka health aur lag check hota hai.
- **Replica par kya jata hai:** sirf public storefront reads:
  - product listing / search / category pages
  - product detail page
  - sitemap

  Customer traffic ka sabse bada hissa yahi hai.
- **Primary par kya rehta hai:** writes, aur woh reads jo "abhi likha, abhi dikhna chahiye". Jaise cart, checkout, orders, seller desk, admin, login. Replica kuch milliseconds peeche ho sakta hai, isliye inhe primary par rakha hai.

**Setup (VPS):**
1. **Naya server:** replica ke liye ek aur server lo (ya kam se kam alag disk), usi Postgres major version ke saath. Same server par copy rakhne se speed nahi badhti.
2. **Primary par:**
   ```bash
   sudo -u postgres psql -v repl_password="'STRONG_PASS'" -f infrastructure/postgres/setup-primary.sql
   # pg_hba.conf: host replication zolido_replicator <replica-ip>/32 scram-sha-256
   sudo systemctl restart postgresql
   ```
3. **Replica server par:** yeh script us server ka data dir WIPE karta hai, primary par mat chalana.
   ```bash
   PRIMARY_HOST=<primary-ip> REPL_PASSWORD='STRONG_PASS' PGDATA=/var/lib/postgresql/16/main \
     bash infrastructure/postgres/setup-replica.sh
   ```
4. **Check:** replica par `SELECT pg_is_in_recovery();` chalao, `t` aana chahiye. Primary par `SELECT client_addr, state, replay_lag FROM pg_stat_replication;` chalao.
5. **API env:** API ke env mein yeh daalo (`.env.production` ya systemd `Environment=`). Kai replicas ho toh comma se alag karo:
   ```
   DATABASE_READ_URLS=postgres://<same user:pass>@<replica-ip>:5432/<db>?sslmode=prefer
   ```
   Phir `deploy --force` chalao. Logs mein `read replicas attached` aana chahiye.

**Dhyan do:**
- **Connections:** har API copy replica par bhi `DB_MAX_CONNS` tak connections khol sakti hai.
- **Firewall:** replica ka port 5432 sirf API servers ke IPs ke liye kholna.
- **Backup nahi hai:** replica galti se chalaye DELETE ko bhi copy kar leta hai. Backups alag se rakhna.

## Abhi ki limits

- **Rate limits aur login guard:** ab Redis mein hain, isliye sab copies ek hi counters dekhti hain. Details `docs/security/rate-limits.md` mein hain.
- **Customer OTP codes:** abhi bhi server ki memory mein save hote hain. Jab tak inhe Redis mein nahi le jaate, ek se zyada API copy mat chalao, warna "invalid OTP" aa sakta hai.
- **Retry backoff:** retry ka wait worker ki memory mein hota hai. Worker usi pal restart ho jaye toh woh ek email kho sakta hai.
- **Baaki background kaam:** sirf emails queue mein hain. Notifications, SMS ya Shiprocket calls ko bhi queue mein daalna ho toh `queue` package ka wahi pattern use karo.
