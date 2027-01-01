# VibeKotha (`ভাইবকথা`) — Community Intro, Anonymous Chat ও Chess/Ludo প্ল্যাটফর্ম (Blueprint v3.0)

> **স্ট্যাটাস:** `PLAN / REVIEW — NO SOURCE CODE WRITTEN`  
> **সংস্করণ:** 3.0 (Go + Belmo.io Free + Supabase Free + Zero-DB Relay + Client-Side 2h Chat + Option A + Both Games + Text-Only MVP)  
> **তারিখ:** ৩১ ডিসেম্বর ২০২৬ (Asia/Dhaka)  
> **প্রস্তাবিত ব্র্যান্ড:** `VibeKotha` (`ভাইবকথা`) — domain/trademark check pending  
> **সংশ্লিষ্ট নথি:** [README.md](./README.md) · [ARCHITECTURE_V3_BN.md](./ARCHITECTURE_V3_BN.md)

---

## ১. এক বাক্যে পণ্য

১৮+ ব্যবহারকারীর জন্য বাংলা/ইংরেজি, লগইন-ছাড়া, দ্রুত ও নিরাপদ **community intro + anonymous 1-on-1 chat + chess/ludo** ওয়েব অ্যাপ। এর প্রতিযোগিতামূলক অবস্থান হবে: `twostrangers.bd`-এর মতো সহজে ঢোকা, কিন্তু আগ্রহভিত্তিক পরিচয়, একসঙ্গে গেম, সম্মতিতে anonymous friendship এবং পরিষ্কার privacy rules। লক্ষ্য কারও UI/ব্র্যান্ড/কোড নকল করা নয়।

### পণ্যের ৪টি নীতি
1. **Zero-friction:** landing থেকে এক ক্লিকে chat/match; MVP-তে email/phone/account বাধ্যতামূলক নয়।
2. **Text-only trust:** MVP-তে photo, video, voice, file upload নেই।
3. **Privacy by design:** normal conversation কোনো database, backup বা application log-এ যায় না; browser-এর `sessionStorage`-এ থাকে, tab close হলে সাধারণত clear এবং সর্বোচ্চ ২ ঘণ্টা TTL। Report করলে user-selected evidence Telegram-এর private admin inbox-এ পাঠানো হয়—এটি disclosed third-party exception. Screenshot/অন্য ডিভাইসে copy আটকানো সম্ভব নয়।
4. **Fail safely:** capacity বা DB সমস্যা হলে নতুন session সীমিত/অপেক্ষায় যাবে; live session হঠাৎ OOM-এ ফেলে দেওয়ার চেয়ে graceful rejection।

---

## ২. নির্ধারিত Stage 0 স্ট্যাক

| স্তর | সিদ্ধান্ত | সীমা/নীতি |
| --- | --- | --- |
| Frontend | Cloudflare Pages-এ Vite PWA; Preact (প্রস্তাবিত) বা সিদ্ধান্তমতো Svelte/React | Static asset; SSR নয়; ছোট JS bundle |
| Realtime backend | Go, Belmo.io Free-এ ১টি production service | বর্তমান plan-এ 0.5 vCPU/512 MB RAM বলা হয়েছে; quota/always-on/ToS launch-এর আগে dashboard/docs-এ যাচাই আবশ্যক |
| Database | Supabase Free PostgreSQL | শুধু পরিচয়বিহীন persistent records; chat text, full message history বা presence নয়; Supabase Realtime/Storage নয় |
| Realtime transport | WebSocket (WSS), নিজের Go server | Message শুধু live relay; offline recipient হলে reject |
| Ephemeral in-memory state | Belmo process RAM | socket, matchmaking queue, live room/game state, short-lived presence; restart হলে সব session শেষ—এটা প্রত্যাশিত আচরণ |
| Browser chat cache | `sessionStorage` | message-এ client TTL; সর্বোচ্চ 2h; `Disconnect`/`Next`/block/report-এ wipe; tab close হলে সাধারণত clear; cookie নয় |
| Bot protection | Cloudflare Turnstile | server-side verification, rate limits; auth/session token-কে cookie-তে ছোট করে রাখা যায় |
| Monitoring | Belmo dashboard + privacy-safe metrics | message body, raw session token, full IP বা `/play` secret log নয় |

> **কুকি আর chat history এক জিনিস নয়:** cookie-তে শুধু ছোট signed anonymous session identifier থাকবে (`HttpOnly; Secure; SameSite=Lax`, প্রয়োজনমতো `Path=/`, bounded expiry)। Chat transcript cookie-তে কখনো নয়।

---

## ৩. প্রতিযোগিতামূলক কৌশল

`twostrangers.bd`-এর বিরুদ্ধে feature-count বাড়ানো নয়; **একই দ্রুত প্রবেশ + বেশি context + খেলার কারণ + ভালো safety controls**।

### MVP-তে ব্যবহারকারীর প্রথম ৩০ সেকেন্ড
1. Landing-এ দুটি প্রধান CTA: **Start Instant Chat** এবং **Browse Vibes**।
2. Language `বাংলা/English`, `18+` confirmation ও short safety notice।
3. Instant Match-এ optional vibe/community filter; 15–20 সেকেন্ডে match না হলে wider pool option।
4. Intro card-এ Code Name, avatar, interests ও online state; online থাকলেই `Start Chat / Invite to Game`।
5. Chat থেকে `Play Chess`, `Play Ludo`, `Become Friends`, `Report`, `Block`, `Next`।

### MVP community hubs: ৩–৪টি, প্রস্তাব
- `Chill & Late Night`
- `Students / Campus (18+)` — school/minor targeting নিষিদ্ধ; বয়স যাচাইয়ের সীমা স্পষ্টভাবে প্রকাশ
- `Gamers`
- `Anime & Pop Culture`

**Doctors/Healthcare** ও **Teachers/Educators** MVP-তে নয়: পেশাগত পরিচয় যাচাই হয় না, ভুল পরামর্শ/শিক্ষার্থী-পরিচয়/আইনি ঝুঁকি আছে। পরে পৃথক policy review ছাড়া যোগ করা যাবে না। শুরুতে hub ফাঁকা হলে কৃত্রিম/বট card নয়; `All` view, honest empty state এবং random match fallback।

### Differentiators
- `Same Vibe` hint (সর্বোচ্চ 3 common public tags; no-match হলে hint নেই)
- server-authoritative chess ও ludo
- consent-based, persistent anonymous friendship (MVP)
- zero database transcript ও client-side expiration
- shareable friend game link (`/play/<code>`)—MVP-এর পর v1.1 fast-follow

---

## ৪. MVP scope

### 4.1 Landing ও profile-lite
- Responsive Web/PWA, light/dark, Bangla/English, original visual identity.
- Anonymous session; generated/custom Code Name, generated geometric SVG avatar, community tags.
- Public intro card: allowlisted template fields only; no free-form PII field unless strict server-side moderation and length limits are finalized.
- Cards public only while owner has an active foreground WebSocket session. Presence heartbeat expires quickly; offline event hides card immediately and deletes persistent card within 5 minutes (if that behavior remains chosen).
- DB card records cannot prove someone is 18+. An 18+ self-attestation is a gate, not robust age assurance; legal/safety policy must not overclaim verification.

### 4.2 Instant random chat
- Queue keyed by region (`BD`/`Worldwide`), language, optional vibe; all filters are soft, widening after 15–20s.
- Server atomically pairs two distinct live sessions; duplicate match and self-match prevented.
- 3-minute speed chat optional; both accept to continue. Chess/Ludo time pauses speed-chat expiry only if product behavior is explicitly designed and tested.
- Message max 500 Unicode characters (initial recommendation); strict frame size, per-session and per-IP rate limits. No message text in logs.
- Reactions allowlist `👍❤️😂`; reply references only same active room and is client-local/ephemeral.
- Offline recipient means no send, no queue, no later delivery.

### 4.3 Intro cards and Option A
- MVP **Option A**: Intro request/chat invite allowed only when target is currently online. If offline, disable CTA and show “এখন অনলাইনে নেই—পরে চেষ্টা করুন।”
- No pending offline request, no Web Push and no server-side request inbox in MVP.
- Online target receives request over live WebSocket and must accept while both are online; reject/ignore/timeout clears it.
- **Option B** (short pending invite in RAM after resource upgrade) is deferred; it is not part of current implementation.

### 4.4 Privacy and conversation lifecycle
- **Normal conversation content** Supabase/PostgreSQL, Redis, durable files, backups বা app logs-এ যাবে না. Explicitly reported, user-selected evidence Telegram Bot API দিয়ে private admin destination-এ যাবে—এটাই disclosed third-party exception; Telegram data app-এর DB-তে নয়.
- Live server relays a message to the recipient and returns a server-signed envelope; it does not retain message body after the relay operation. Minimal in-process transient handling during the request is unavoidable, but no application-level history/queue is created.
- Browser keeps received/sent messages in `sessionStorage` for the current tab session, with `expiresAt = sentAt + 2h`; on app load and periodic sweep, expired entries are purged. Closing the tab/browser normally ends the session and clears its storage; reload may retain it. Browser crash/session restore behavior varies, so expiry cleanup still runs. This is not a guarantee against screenshots, extensions, compromised devices, developer tools, or manual copies.
- `Disconnect`, `Next`, explicit room leave, block, report, room timeout or server restart: broadcast close where possible and wipe local room cache. If recipient is disconnected, its browser cannot receive a remote wipe; UI must disclose that local client cleanup happens when it reconnects/next opens the app. This means do not promise immediate remote deletion from an offline device.
- Browser `sessionStorage` same-origin JavaScript দিয়ে পড়া যায়; XSS protection-এর জন্য strict CSP, safe text rendering, no unsafe HTML ও dependency hygiene দরকার.
- Client clock may be manipulated; server-signed `sentAt`/expiry is authoritative for server rejection and UI purging, but a determined user can still copy data. The product must not claim guaranteed deletion from user devices.

### 4.5 Report → Telegram inbox → admin app ban flow (v3.0 decision)
- Normal chat transcript is not saved. When a user reports, the user selects relevant message(s) and a reason; server verifies the HMAC-signed envelope and forwards the report payload to a private Telegram admin destination using the Bot API.
- Telegram payload: report ID, reason/category, server timestamp, pseudonymous reporter/target IDs, and only selected evidence needed for review. No phone/email, raw IP, session cookie, auth token, unrelated conversation or screenshots by default. Keep each payload bounded and split safely if Telegram message-size limits require it.
- Telegram is an external service and becomes the report inbox/storage. The app cannot promise Telegram-side retention or automatic deletion unless an explicitly tested supported bot workflow is implemented; initial plan is a private restricted admin destination plus manual deletion after review. Privacy notice must disclose this third-party processing and admins must secure Telegram accounts/devices.
- Admin app controls ban/unban by pseudonymous target ID, sponsor/ad slots and safe app settings. Report evidence is reviewed in Telegram, not copied into the panel/DB. Do not expose bot token to browser; only Go backend calls Telegram.
- Supabase stores persistent **ban records**, minimal admin settings and sponsor configuration; it does **not** store report message text or a chat transcript. Ban record stores opaque pseudonymous ID, reason code, actor/admin ID, created/expiry/revoked timestamps and audit metadata. Anonymous identity may be reset if user clears browser data or changes device unless stronger account identity is added.
- HMAC verification can detect post-signing alteration of submitted fields, but does not prove a report is truthful or prevent a compromised client/server from creating misleading context. Never call evidence “tamper-proof.” Keep signing key server-side in Belmo protected runtime secret and rotate with key IDs.
- If Telegram is unavailable or rejects a report, show a clear failure and allow retry only from current tab session; do not silently claim it was delivered. No persistent report fallback in Supabase under current policy.

### 4.6 Friends
- `Become Friends` requires offer + explicit acceptance by both users in the same active room.
- Friendship is persistent; it stores opaque pseudonymous identifiers and chosen Code Name/avatar snapshot only, no transcript.
- A friend can chat only when both are online; no offline queue. Unfriend/block removes or hides relationship according to policy.
- Anonymous identity persistence requires a stable secret/client identifier. Cookie clearing, browser change or storage loss may lose access; explain this before launch. No email/phone recovery in MVP.

### 4.7 Chess and Ludo
- Both games are in MVP, but enable by feature flag only after each independent test gate passes.
- **Chess:** server validates every move, turn, clock and terminal state; client submits compact move notation. Use a maintained Go chess rules package or implement only after test vectors/perft and security review; do not trust client board state.
- **Ludo:** 1v1, four tokens per player (owner-approved recommendation); server generates dice using `crypto/rand`, validates token movement/turn and timeout. Standard rule details (safe squares, captures, six/doubles, disconnect) must be fixed before coding.
- Safe Quick-Chat uses fixed preset IDs only; no free text in game controls.
- No betting, coins, paid entry, public leaderboard or 4-player Ludo in MVP.

### 4.8 Safety and admin app
- Report, block, rate limits, Turnstile, harassment/PII safeguards, clear appeal and safety page.
- Report / block / disconnect semantics must be consistent: report may close room; block immediately closes it and prevents future matching using privacy-preserving identifier.
- Admin app covers ban/unban, sponsor/ad cards and safe app settings. Protect it with MFA, least privilege/RBAC, admin allowlist, CSRF protection, audit logs and short sessions. Critical actions require confirmation; no destructive bulk controls in MVP.
- Telegram is the report inbox/notification destination, not an admin command interface. Arbitrary Telegram messages must not execute bans or settings changes.
- Avoid false claims: age self-attestation is not verified identity; screenshot capture cannot be technically prevented on web; zero DB transcript does not mean no transient network processing or that Telegram does not retain reported evidence.

---

## ৫. Stage 0 capacity and failure behavior

### Capacity: estimate, not promise
Belmo’s advertised/current Free tier and exact socket/bandwidth/CPU quotas must be checked in the dashboard/docs. No defensible exact concurrency number can be promised before a real Go build, WebSocket load test and Belmo network limits are measured. Prior estimates like “1,000–2,000 users” are hypotheses only, not guaranteed capacity.

### Hard admission controls
- Configurable `MAX_ONLINE_USERS` and `MAX_ROOMS`; set conservative values from measured load, not guesswork.
- Admission checks before WebSocket upgrade and before creating game rooms.
- If cap reached: HTTP `503` or WebSocket `server.busy`, bounded retry-after with jitter; static waiting page via Cloudflare Pages. Do not claim a true waiting queue if users are not actually held in an ordered queue.
- Soft guardrails from `runtime/metrics`: heap/live object count, goroutine count, queue size, event loop latency. Alert before `GOMEMLIMIT`; stop admitting new sessions at threshold, leave current sessions to finish.
- Reconnect backoff with jitter; no client retry storm.
- Abuse protections: handshake rate limit, message rate/size, max 1 active socket per session and reasonable per-IP cap. Do not rely only on IP due to shared mobile carrier NAT.
- Restart/deploy drops active RAM-only rooms. Notify users and drain sessions when possible; do not promise continuity.

### Upgrade triggers
Move off free tier when any threshold is sustained, measured and agreed:
- RAM >75% of container limit under normal peak for 10+ minutes, or GC/latency degrades
- CPU saturation/WS p95 latency over target for several minutes
- cap blocks legitimate users repeatedly at peak
- Belmo quota/ToS/bandwidth limit near breach
- Supabase DB storage or egress >80% of actual plan quota

Next step: a single paid VPS/managed service with more RAM and a documented deployment/backup plan. Multi-node WebSocket scaling requires shared coordination (Redis/pub-sub or equivalent); do not run two independent RAM-only nodes behind a load balancer.

---

## ৬. Admin app, Telegram report inbox and Supabase data minimization

Admin app capabilities:
- `Telegram reports`: admins review report evidence directly in the private Telegram inbox. Admin app does not copy report text/evidence into Supabase.
- `Bans`: create/revoke/expire persistent ban by opaque pseudonymous target ID; audit who performed the action and why. Ban enforcement is checked on session/match admission.
- `Sponsors`: create/edit/schedule/enable/disable direct sponsor cards, placement and community targeting. Ads remain off at launch until deliberately enabled.
- `Settings`: manage allowlisted non-secret flags and limits. Bot token and database credentials are never displayed or editable as plain text.
- `Admin audit`: record who changed a ban, sponsor or setting and when; never capture chat text.

Proposed Supabase persistent categories (finalize before migrations):
- `friendships`: pseudonymous endpoint IDs, timestamps and status; unique unordered pair; no message history.
- `blocks` / `bans`: pseudonymous identifiers, reason codes and timestamps; define key rotation, expiry and deletion behavior.
- `sponsor_slots`: bounded content, safe URL, placement/community, enabled and schedule fields.
- `app_settings`: allowlisted non-secret feature flags and thresholds only.
- `intro_cards`: only if cards need discovery across clients; short max lifetime, expiry index and hard-delete job. Presence itself is RAM-only.
- `admin_audit`: who changed a ban, sponsor or setting; no report message text.
- **No `reports` evidence table and no chat table** under this decision. Telegram is the external report inbox and its retention limitations must be disclosed.

Use least-privilege service credentials only in Go backend; never ship service-role key to browser. RLS enabled for any browser-accessible table, with policies tested; preferably browser reads/writes go through Go API for anonymous pseudonyms. Use `pgxpool` via Supabase transaction pooler only after verifying current connection-string requirements; set low max connections (e.g. 2–3) and timeouts. Query explicit columns, indexes for actual lookups, bounded pagination, parameterized SQL, statement and request timeouts. No `SELECT *` in hot routes. Keep migrations in repo and review before applying.

> Free-plan limits, pause/inactivity behavior, egress and backups change. Verify current official Supabase pricing/docs before launch; never depend on a guessed quota.

---

## ৭. Deferred features

### v1.1 candidate
- `/play/<code>` one-time invite links; TTL, creator disconnect, atomic redemption and abuse rules finalize before implementation.
- `/q/<code>` anonymous question/challenge link (only with abuse controls and moderation plan).
- Web Push only if user explicitly opts in; no text or Code Name in push payload.
- Option B: RAM-only short pending intro request after server resource upgrade; never silently turns into persistent DB queue.

### Phase 2
- One-Time Photo only after legal/safety review, moderation capacity, upload scanning, consent, incident response and budget are solved; no commitment to ship.
- Optional account / recovery, subject to privacy and security design.
- Mobile apps after web MVP retention and safety are validated.

### Out of scope
Public group channels, audio/video, file sharing, live photo feed, identity claims, under-18 access, real-money games, betting, public shaming, and promises that screenshots or copying can be prevented.

---

## ৮. Rollout roadmap and exit criteria

| Phase | Work | Done when |
| --- | --- | --- |
| **M0: decisions** | VibeKotha domain/trademark, hub list, PWA framework, `sessionStorage` semantics, Telegram private inbox/security/manual deletion policy, Ludo rules, `/q` timing, safety/legal owner | Decisions below recorded and owner approves |
| **M1: foundation** | Go service, config validation, health endpoint, structured privacy-safe logs, Cloudflare Pages shell, CI, Belmo build/deploy from GitHub | Staging smoke test; no secrets in repo/logs; service binds `0.0.0.0:$PORT` |
| **M2: session & protection** | Anonymous session, Turnstile server verification, signed cookie, rate limits, CSP, error codes | Abuse and token tests pass |
| **M3: intro cards** | Templates, card CRUD, live presence, 3–4 hubs, paging/cache, expiry/delete | Online-only behavior and deletion tested; no stale presence after restart |
| **M4: chat** | Match queue, WebSocket relay, tab-session cache, HMAC envelope validation, Telegram Bot API report delivery, report/block UX | DB/log scan confirms no normal chat/report evidence in DB/logs; Telegram delivery/failure behavior and reconnect/close/offline tests pass |
| **M5: friends** | Mutual offer/accept, friend list, online-only friend chat | No transcript persistence; block/unfriend semantics pass |
| **M6: Chess** | Server-authoritative chess, clocks, disconnect/forfeit, safe quick-chat | Rules/property tests; invalid client moves rejected |
| **M7: Ludo** | Freeze exact rules, implement server-authoritative engine, UI and safe quick-chat | Deterministic rule tests + secure dice + replay tests pass |
| **M8: launch safety + admin** | Admin app (ban/unban, sponsor/ad and safe settings), MFA/RBAC/audit, Telegram report privacy review, load/accessibility/mobile tests, backup and incident procedure | Admin actions auditable; no secret in browser; no launch-blocking finding; capacity cap based on evidence |
| **M9: limited launch** | Small invite cohort, peak-time monitor, graceful admission/wait screen | Error/latency/safety metrics acceptable; rollback tested |
| **M10: growth** | Public launch; `/play/<code>` v1.1 fast-follow; `/q` only if approved; enable sponsor after review | Abuse response and cost/limit monitoring operational |

---

## ৯. Metrics and operational targets

Collect counts/latency only, not message text:
- active WebSocket sessions / rooms / queue wait duration
- successful/failed matches, game starts/ends, disconnect reasons (low-cardinality enum)
- process heap, goroutines, GC pause, CPU, DB pool wait/errors, request/WS latency
- Turnstile failures and rate-limits
- reports/block counts and review SLA; never public “respect score” or user ranking

Initial targets are to be selected after baseline (for example WebSocket relay p95 under 300 ms for same-region conditions), measured from representative test clients. Do not use “crash-proof,” “100% tamper-proof,” or untested capacity claims in user-facing copy.

---

## ১০. ঝুঁকি রেজিস্টার

| ঝুঁকি | প্রতিকার |
| --- | --- |
| 512 MB/0.5 vCPU overload | measured hard cap, no admission at thresholds, waiting page, bounded payloads, `GOMEMLIMIT`, load test |
| Belmo free tier terms/quotas change | dashboard/docs verification, no assumptions about free forever, maintain portable Go container; deployment only through supported GitHub App/dashboard |
| Local chat data persists beyond intent | TTL purge at startup and on view, wipe on close; honest limitations for offline browser, screenshots and device backups |
| Report evidence leaves app for Telegram | disclose third-party processing; send only selected evidence; restrict bot destination/admin membership; manual deletion after review; never promise app-controlled Telegram retention |
| Anonymous friends unrecoverable | disclose device/browser-bound identity and recovery limitations; design unlink/delete |
| XSS exposes local chat cache | safe text rendering, CSP, no unsafe HTML, dependency audit, security tests |
| Supabase free quota/pause | current official limit verification, quota alerts, bounded queries, minimal persistent data |
| Ludo/chess cheating or disputes | all state/validation on server; explicit rules and test suites |
| minors in anonymous app | 18+ self-attestation is not verified age; restrict targeting, clear reporting, legal review and no claim of robust age assurance |
| competitor response | compete on trust/retention, not copied brand/UI; measure user feedback and safety |
| third-party capture | tell users screenshots/copying cannot be blocked; don't promise deletion from recipient device after network loss |

---

## ১১. কোডিং শুরুর আগে মালিকের সিদ্ধান্ত

1. `VibeKotha`-র domain, trademark/social handle availability ও final logo check কীভাবে হবে?
2. ৩–৪ hub: `Chill & Late Night`, `Students/Campus (18+)`, `Gamers`, `Anime & Pop Culture`—এগুলো ঠিক?
3. Web: `Vite + Preact` (প্রস্তাবিত), Svelte, নাকি React?
4. Chat cache-এর `sessionStorage` সিদ্ধান্ত নথিভুক্ত; browser crash/session restore behavior test করে user-facing explanation finalize করতে হবে.
5. Report data Telegram private inbox-এ যাবে; restricted destination, admin account security ও manual deletion policy finalize করতে হবে. Telegram-side retention app guarantee করবে না.
6. `/play/<code>` v1.1 fast-follow chosen; `/q/<code>` v1.1 candidate নাকি বাদ—এখনো open.
7. Ludo-তে প্রতি player 4 token chosen; exact standard rules (safe squares/capture/six/doubles/timeout/disconnect) finalize করতে হবে.
8. Belmo current free plan and production eligibility confirm হয়েছে? `0.5 vCPU/512 MB`, always-on, bandwidth/socket cap এবং terms dashboard/docs থেকে owner verify করবেন।
9. Anonymous friend identity cookie/browser-local হলে browser data clear-এ friends হারাতে পারে—এটা MVP-তে গ্রহণযোগ্য?
10. Launch moderation/report review-এর response owner কে হবে, এবং Telegram report inbox manual deletion procedure কে চালাবে?

---

## ১২. Owner sign-off checklist

- [ ] Brand/domain approved
- [ ] Community list and templates approved
- [ ] Local-storage and offline cleanup behavior approved
- [ ] Telegram report evidence/disclosure, private destination, admin membership and manual deletion procedure approved
- [ ] Ludo rules and both-game launch tests approved
- [ ] Belmo and Supabase current quotas/terms verified
- [ ] Adult-safety, privacy, terms, moderation and incident contacts reviewed
- [ ] Capacity cap established from test evidence
- [ ] M0 decisions complete; only then begin implementation
