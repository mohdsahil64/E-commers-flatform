# Rate limits aur login protection

**Goal:** scammer aur bot ruk jaayein, lekin asli user ko dikkat na ho. Asli user ke liye do baatein dhyan mein rakhi gayi hain:

- **Ek IP par hazaron log:** Jio/Airtel ka mobile network hazaron phones ko ek hi public IP se nikalta hai, aur office Wi-Fi bhi ek IP share karta hai. Isliye sirf IP par sakht limit lagane se asli log block ho jaate hain.
- **Hacker IP badalta hai:** woh VPS, proxy ya botnet se har request alag IP se bhejta hai. Isliye sirf IP limit hacker ko nahi rokti.

Solution teen layers mein hai.

## Layer 1: Cloudflare (DDoS, botnet, datacenter IPs)
- **Kyun zaroori hai:** bada flood VPS ki network line hi bhar deta hai, Go tak pahunchne se pehle. Isliye isse app ke andar nahi roka ja sakta.
- **Kya karta hai:** Cloudflare free plan DDoS absorb karta hai, aur "Bot Fight Mode" se bot traffic rokta hai. Attack ke waqt "Under Attack Mode" laga sakte ho. Is mode mein suspicious visitors ko challenge dikhta hai, asli users normal browse karte hain.
- **Setup:** domain ke DNS records Cloudflare par proxied (orange cloud) karo. Phir `infrastructure/nginx/cloudflare-realip.conf` nginx mein include karo, warna har visitor ka IP Cloudflare ka dikhega.
- **Phir:** VPS ka firewall sirf Cloudflare IPs ke liye 80/443 khole, taaki koi seedha VPS IP par attack na kar sake.

## Layer 2: nginx (`infrastructure/nginx/zolido.conf`)
- API: 30 req/sec per IP (burst 60)
- Auth: 5 req/sec per IP
- Ek IP se max 40 connections ek saath

## Layer 3: Go API (Redis mein, sab servers par common)

**Normal traffic** (`internal/router/register_modules.go`):

| Route | Limit | Kis basis par |
|---|---|---|
| Storefront `/public/*` | 300/min | IP |
| Login / OTP / register | 30/min | IP |
| Token refresh, me, logout | 120/min | IP (alag bucket, open tab kabhi block nahi hoga) |
| Customer portal | 300/min | **signed-in session** |
| Seller portal | 400/min | **signed-in session** |
| Admin portal | 400/min | **signed-in session** |
| Admin login form | 10/min | IP |
| Checkout 8/min, payment 15/min, upload 30/min | | user |

Portals ki limit session par hai, IP par nahi. Isliye ek network par 100 log ek saath kaam karein toh bhi ek doosre ko block nahi karte.

**Login guard** (`internal/auth/guard.go`): yeh customer, seller, admin login aur saare OTP par lagta hai. Sirf **galat** password ya code count hota hai, aur sahi login hote hi counter saaf ho jata hai. Saare counters 15 minute ki window mein gine jaate hain.

| Counter | Kab trigger | Kya hota hai |
|---|---|---|
| Ek account + ek IP | 5 galat | Sirf us IP se us account par 15 min wait |
| Ek account, kisi bhi IP se | 10 galat | Account 30 min "protected": sirf woh networks login kar sakte hain jinse pehle (30 din mein) sahi login hua tha |
| Ek IP, kisi bhi account par | 30 galat | Woh IP 30 min block |
| Poori site | 300 galat per minute | "Under attack" mode 15 min: limits sakht (pair 3, IP 10) |

**Account hard-lock kyun nahi?** Hard-lock mein hacker kisi bhi customer ka account sirf galat password daal-daal ke band kar sakta hai. Protected mode mein hacker ke naye IPs (botnet / VPS) ruk jaate hain. Asli user apne ghar ya office ke network se login kar leta hai, aur "Forgot password" hamesha kaam karta hai.

**OTP bombing:**
- Ek number ya email par max 6 codes per hour.
- Ek IP se max 30 codes per hour.
- Do codes ke beech cooldown pehle se tha.

**IP spoofing fix:** pehle API `X-Forwarded-For` ki pehli entry ko IP maanta tha. Woh entry client khud bhej sakta hai, isliye bot har request mein naya fake IP bhej kar saari limits bypass kar sakta tha. Ab IP `X-Real-IP` se liya jata hai, ya XFF ki aakhri entry se (jo nginx khud likhta hai). Yeh code `internal/httpx/clientip.go` mein hai.

## VPS par check karna
- **X-Real-IP header:** aaPanel ke `location /api/` mein yeh line honi chahiye: `proxy_set_header X-Real-IP $remote_addr;`. aaPanel default mein hoti hai, phir bhi confirm karo. Line na ho toh API XFF ki aakhri entry use karti hai.
- **Redis chalu hona chahiye.** Redis na ho toh limits har server ki apni memory mein rehti hain (single server ke liye theek hai).
- **Attack logs:** `journalctl -u 'zolido-api*' | grep "login guard"` se dekho kaun se IP block hue aur kaun se accounts protected hue.

## Agla step (jab zaroorat ho)
Cloudflare Turnstile (free CAPTCHA) login form par lagana: sirf jab guard "protected" ya "under attack" mode mein ho. Isse distributed credential stuffing (har account par ek-ek try, hazaron IPs se) bhi ruk jayega.
