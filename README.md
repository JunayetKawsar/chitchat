# VibeKotha (`ভাইবকথা`) — Community Intro, Anonymous 1-on-1 Chat & Chess/Ludo App (Blueprint v3.0)

> **স্ট্যাটাস:** `PLAN / REVIEW — NO SOURCE CODE WRITTEN`  
> **সংস্করণ:** **3.0** *(Go + Belmo.io Free 512 MB + Supabase Free + Cloudflare Pages + Zero-DB Relay + Client-Side 2h Chat + Option A + Both Games + Text-Only MVP + vs `twostrangers.bd`)*  
> **তারিখ:** ৩১ ডিসেম্বর ২০২৬ (Asia/Dhaka)  
> **প্রস্তাবিত ব্র্যান্ড:** `VibeKotha` (`ভাইবকথা`) *(ডোমেইন/ট্রেডমার্ক/সোশ্যাল হ্যান্ডেল যাচাই বাকি)*  
> **নীতি:** এটি সম্পূর্ণ **নতুন (clean-room)** অ্যাপের পরিকল্পনা। কোনো তৃতীয়-পক্ষ সাইটের কোড, ডিজাইন, লোগো বা ব্র্যান্ডিং কপি করা হয়নি।

---

## ডকুমেন্ট সূচি

| ফাইল | অবস্থা | বিষয়বস্তু |
| --- | --- | --- |
| **[BLUEPRINT_V3_BN.md](./BLUEPRINT_V3_BN.md)** | **Active (v3.0)** | মূল প্রোডাক্ট ও গ্রোথ প্ল্যান: `twostrangers.bd`-এর বিপরীতে কৌশল, ৩–৪টি কমিউনিটি হাব, ২-সেকেন্ড লগইনবিহীন এন্ট্রি, **Text-Only MVP**, **Speed Chess ও Quick 1v1 Ludo**, **Zero-DB + Client-Side 2h চ্যাট**, **Option A** (অনলাইন-অনলি Intro Request), MVP `Become Friends`, Waiting Lobby ক্যাপাসিটি, Stage 0 (`$0`) → Stage C, হালকা `SponsorSlot`, রোডম্যাপ `M0–M10` ও ঝুঁকি রেজিস্টার |
| **[ARCHITECTURE_V3_BN.md](./ARCHITECTURE_V3_BN.md)** | **Active (v3.0)** | টেকনিক্যাল আর্কিটেকচার: **Go** + **Belmo.io** deployment contract যাচাই, bounded WebSocket connections, **HMAC-SHA256 signed envelope-এর সীমা**, client-side ২-ঘণ্টা cache ও পরিষ্কার করা, server-authoritative Chess/Ludo, **Supabase minimal schema/RLS/pgxpool** এবং measured load-test/admission plan |
| **[PRD_VibeKotha_V1.md](./PRD_VibeKotha_V1.md)** | **Draft v1.0** | Product goals, users, functional requirements, data/retention policy, launch gates |
| **[TRD_VibeKotha_V1.md](./TRD_VibeKotha_V1.md)** | **Draft v1.0** | Go/Belmo/Supabase/Telegram architecture, API/WSS requirements, security and test gates |
| **[APP_FLOW_VibeKotha_V1.md](./APP_FLOW_VibeKotha_V1.md)** | **Draft v1.0** | Public, chat, intro, friend, game, report-to-Telegram and admin app user flows |
| **[BACKEND_SCHEMA_VibeKotha_V1.sql](./BACKEND_SCHEMA_VibeKotha_V1.sql)** | **Applied integration record** | Existing public schema preserved; `app_private` admin/settings/audit added; ban audit fields added; report snapshot removed; no chat/report-text storage |
| [BLUEPRINT_V2_BN.md](./BLUEPRINT_V2_BN.md) | *Archived (v2.4)* | আগের ভার্সনের আর্কাইভ (Render Free + Neon + Upstash Redis + MVP One-Time Photo) — শুধু রেফারেন্সের জন্য সংরক্ষিত |

---

## v2.4 → v3.0 মূল পরিবর্তন (এক নজরে)

| বিষয় | আগের v2.4 | নতুন **v3.0 (Confirmed)** |
| --- | --- | --- |
| **Backend Hosting** | Render Free (`~50s` sleep) | **Belmo.io Free** (১টি প্রোডাকশন অ্যাকাউন্ট; `0.5 vCPU`, `512 MB RAM` বলা হয়েছে; always-on/quotas/ToS dashboard/docs-এ verify করতে হবে)* |
| **Backend Language** | Node.js / TypeScript | **Go (Golang)** — runtime knobs profiling-এর পর ঠিক হবে; binary size-কে RAM/capacity-এর সমান ধরা হবে না |
| **Live Ephemeral Store** | RAM + Upstash Redis Free | **Belmo RAM** (শুধু অ্যাক্টিভ সকেট/কিউ/গেম স্টেট; কোনো চ্যাট টেক্সট নয়) — **Redis বাদ** |
| **Database** | Neon Free | **Supabase Free** (`500 MB` DB, `5 GB` egress) — **Realtime ও Storage বন্ধ**, শুধু মিনিমাল টেবিল |
| **Frontend** | React + Vite | **Cloudflare Pages** স্ট্যাটিক PWA (**Vite + Preact** বা Svelte প্রস্তাবিত, `~15–40 KB` gzipped) |
| **চ্যাট হিস্ট্রি ও TTL** | সার্ভার RAM/Redis-এ ২ ঘণ্টা | **Zero-DB Relay + `sessionStorage`**; tab session বন্ধ হলে সাধারণত clear, message expiry সর্বোচ্চ ২ ঘণ্টা; cookie-তে chat নয় |
| **Report ও Moderation** | DB-তে report snapshot | Report-এর detail/evidence private **Telegram admin bot inbox**-এ; admin app দিয়ে ban/unban; Supabase-এ শুধু ban/settings/sponsor records, chat transcript নয় |
| **Intro Request (Offline)** | ২ ঘণ্টা Redis অপেক্ষা + Web Push | **Option A (MVP):** শুধু `Active Now` অনলাইন কার্ডেই Intro Request *(Option B Stage A RAM আপগ্রেডে)* |
| **One-Time Photo** | MVP (স্ক্যানার + কিল-সুইচ) | **MVP থেকে বাদ → Phase 2** (`twostrangers.bd`-এর মতো text-only ট্রাস্ট, ০ ইমেজ এগ্রেস/আইনি ঝুঁকি) |
| **বোর্ড গেম** | Speed Chess + Quick 1v1 Ludo | **দুটোই MVP-তে থাকছে** (কমপ্যাক্ট Go স্টেট: Chess `~100 B`, Ludo `~16 B`, CSS/SVG UI) |
| **কমিউনিটি সংখ্যা** | ৬টি (Doctors/Teachers সহ) | **৩–৪টি জীবন্ত হাব** (Cold-Start ও লিগ্যাল ঝুঁকি কমাতে; Doctors/Teachers পরে) |
| **ক্যাপাসিটি সুরক্ষা** | অনির্দিষ্ট | measured hard cap; overload-এ notun session reject + retry/wait page, actual bounded queue না থাকলে queue-position claim নয় |
| **InstaBox (`instabox.sh`)** | উল্লেখ ছিল না | **প্রোডাকশনের জন্য নয়** (৩০ মি. অটো-পজ ও ম্যাক্স-রান কুলডাউন) — শুধু dev/build/`k6` লোড-টেস্ট স্যান্ডবক্স |

> \* **Belmo.io নোট:** ডিপ্লয় হবে GitHub App ও `https://dashboard.belmo.io` থেকে। বর্তমান ফ্রি টিয়ারের কোটা, ব্যান্ডউইথ ও মাল্টি-অ্যাকাউন্ট Terms of Service কোডিং/লঞ্চের আগে `https://belmo.io` এবং `https://belmo.io/docs`-এ যাচাই করে নিতে হবে।

---

## চূড়ান্তকৃত সিদ্ধান্তসমূহ (Confirmed in v3.0)

- [x] **ব্যাকএন্ড:** Go (Golang), lean WebSocket + `pgxpool`; connection pool/port actual Supabase project settings থেকে verify
- [x] **হোস্টিং (Stage 0 `$0/মাস`):** `Cloudflare Pages` (স্ট্যাটিক PWA) + **১টি `Belmo.io Free` অ্যাকাউন্ট** (প্রোডাকশন; ২য় অ্যাকাউন্ট যদি ToS অনুমতি দেয় তবেই Staging) + `Supabase Free` (মিনিমাল DB, Realtime/Storage ছাড়া)
- [x] **চ্যাট প্রাইভেসি:** normal conversation DB-তে থাকবে না; browser/tab session close হলে client-side chat clear; cookie-তে শুধু ছোট session token. User report করলে selected evidence Telegram-এর private admin inbox-এ যাবে—এটি third-party storage, তাই Telegram retention/app deletion guarantee নেই; Telegram-এ শুধু report data, normal chat নয়.
- [x] **Intro Request:** **Option A** — MVP-তে শুধু `Active Now` অনলাইন কার্ডেই Intro Request/মেসেজ; offline কার্ড ৫-মিনিট grace-এর পর DB থেকে হার্ড-ডিলিট *(Option B Stage A RAM আপগ্রেডের পর)*
- [x] **গেম:** **দুটোই MVP-তে** — **`Quick 1v1 Ludo`** এবং **`Speed Chess (3+0 / 5+0)`** (সার্ভার-অথোরিটেটিভ, `Safe Quick-Chat` ইমোটসহ)
- [x] **One-Time Photo:** **MVP থেকে বাদ** (Phase 2-তে বিবেচ্য) — Text-Only প্ল্যাটফর্ম হিসেবে দ্রুত লঞ্চ ও নিরাপত্তা
- [x] **MVP ফ্রেন্ডশিপ:** দুজনের সম্মতিতে স্থায়ী **`Become Friends`** + `Friends` ট্যাব (ফ্রেন্ড চ্যাটেও ২-ঘণ্টা ক্লায়েন্ট TTL ও offline ব্লক প্রযোজ্য)
- [x] **Brand:** `VibeKotha` (`ভাইবকথা`) proposed brand; tagline `Find your vibe. Start a conversation.` — domain/trademark/social handle check-এর পর final

---

- [x] **Report/admin:** report alert + user-selected evidence private Telegram bot inbox-এ; admin app দিয়ে ban/unban, sponsor/ad ও app settings manage; Supabase-এ persistent ban/settings/sponsor data, report text নয়.
- [x] **Report retention:** report text Telegram-এ গেলে third-party retention; app automatic deletion guarantee দেবে না. Private admin destination, minimal fields, admin account security ও manual deletion policy প্রয়োজন.
- [x] **`/play/<code>`:** MVP-এর পর v1.1 fast-follow.
- [x] **Ludo:** 1v1-এ প্রতি player 4 token; standard/simple rules finalize করতে হবে before implementation.
- [x] **Capacity policy (Stage 0):** Go + Zero-DB + measured hard cap + graceful waiting page; **concurrent user number load test ও Belmo socket/bandwidth limit verify না করা পর্যন্ত promise করা হবে না**; sustained `RAM > 75%`/latency/capacity constraint হলে upgrade review

---

## বাকি খোলা প্রশ্ন (কোডিং শুরুর আগে লক করতে হবে)

1. **VibeKotha**-র domain, trademark/social handle availability ও final logo check
2. **MVP-র চূড়ান্ত ৩–৪টি কমিউনিটি হাব** (প্রস্তাবিত: `Chill & Late Night`, `Students / Campus (18+)`, `Gamers`, `Anime & Pop Culture`)
3. **ফ্রন্টএন্ড ফ্রেমওয়ার্ক:** `Vite + Preact` (প্রস্তাবিত, `~15–40 KB`), `Vite + Svelte`, নাকি `Vite + React`?
4. **Chat storage:** `sessionStorage` chosen; close/reload behavior-এ browser restore variation test and explain.
5. `/q/<code>` v1.1 candidate নাকি বাদ—এখনো open.
6. Telegram private admin destination, admin membership/security, report fields and manual deletion procedure final করতে হবে; app Telegram-side retention guarantee করবে না.
7. Ludo 4-token direction chosen; exact standard rules (safe squares, capture, six/doubles, timeout/disconnect) finalize করতে হবে.
8. Anonymous friend identity browser/cookie data হারালে recover না হওয়ার সীমা গ্রহণযোগ্য?
9. Belmo current plan-এর WebSocket, bandwidth, resource limits, always-on ও production ToS dashboard/docs থেকে verify হয়েছে?
10. Report review/moderation-এর response owner কে হবে? Privacy/retention notice কে review করবে?
