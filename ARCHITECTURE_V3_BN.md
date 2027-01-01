# VibeKotha (`ভাইবকথা`) — Go Backend, Zero-DB Chat ও Games Architecture (v3.0)

> **স্ট্যাটাস:** `PLAN / REVIEW — NOT IMPLEMENTED`  
> **Version:** 3.0 · **তারিখ:** ৩১ ডিসেম্বর ২০২৬  
> **সংশ্লিষ্ট:** [README.md](./README.md) · [BLUEPRINT_V3_BN.md](./BLUEPRINT_V3_BN.md)

---

## ১. লক্ষ্য ও non-goals

### লক্ষ্য
- একক Go WebSocket service, Belmo.io-তে supported deployment path দিয়ে চালানো; Belmo-এর current plan, limit ও terms deployment-এর আগে verify করতে হবে।
- Cloudflare Pages-এ static PWA; Supabase Postgres-এ অল্প persistent records; chat transcript database বা server-side history-তে না রাখা।
- একক process-এর RAM-এ live presence, matching queue, active room ও server-authoritative game state।
- Explicit admission cap ও graceful overload behavior; সংখ্যাগত capacity load test ছাড়া প্রতিশ্রুত নয়।

### Non-goals
- Multi-node coordination / load balancing (একই RAM-only design দিয়ে নিরাপদ নয়)
- Offline message delivery বা queued Intro Request (MVP Option A-তে নেই)
- Uploaded images, audio/video, user files
- Chat backup, search, export বা cross-device transcript sync
- “100% private”, “100% tamper-proof”, “crash-proof” বা নির্দিষ্ট untested concurrency guarantee

---

## ২. প্রস্তাবিত repository layout

```text
.
├── apps/
│   ├── api/                 # Go HTTP + WebSocket service
│   │   ├── cmd/server/      # main, config, signal handling
│   │   ├── internal/
│   │   │   ├── auth/        # anonymous session, Turnstile verification
│   │   │   ├── cards/       # card validation, repository, cache
│   │   │   ├── chat/        # room registry, relay, signed envelope
│   │   │   ├── match/       # atomic match queue
│   │   │   ├── game/chess/  # authoritative chess
│   │   │   ├── game/ludo/   # authoritative ludo
│   │   │   ├── friends/     # mutual consent relationship
│   │   │   ├── report/      # HMAC validation + Telegram Bot API relay
│   │   │   ├── limits/      # admission/rate/resource guards
│   │   │   └── storage/     # pgx repository, no message methods
│   │   └── migrations/      # reviewed SQL migrations
│   └── web/                 # Vite + chosen UI framework, PWA + protected admin app
├── packages/protocol/       # protocol schema/fixtures shared with browser
├── deploy/                  # container/build configuration only
└── docs/                    # runbooks, privacy and threat model
```

Protocol types can be generated from a schema or maintained as versioned fixtures. Avoid importing server-only signing keys or database credentials into the web build.

---

## ৩. System diagram

```mermaid
flowchart LR
    User["User browser: PWA + sessionStorage"] -->|"HTTPS / WSS"| CF["Cloudflare Pages + DNS/TLS"]
    CF -->|"API and WebSocket origin"| Go["Belmo Go service: RAM-only live state"]
    Admin["Admin browser: protected admin app"] -->|"HTTPS + MFA/session"| Go
    Go -->|"Bans, settings, sponsors, allowed persistent records"| DB["Supabase PostgreSQL"]
    Go -->|"Report evidence only, outbound Bot API"| TG["Private Telegram admin inbox"]
    Go -->|"Server-side challenge verification"| TS["Cloudflare Turnstile"]
```

> Cloudflare Pages serves static files. It does not automatically proxy arbitrary WebSocket traffic to the Go service. DNS, TLS, origin routing, WebSocket support and Belmo custom-domain configuration must be set up using supported product features and verified end-to-end. Do not assume Pages Functions are a transparent WebSocket proxy.

### Data flow: chat message
1. Client validates UX constraints (max length, room state); server is authoritative.
2. Client sends `chat.send` over WSS with short-lived session token, room ID, client message ID and text.
3. Server verifies active membership, recipient online, frame/rate limit, room state and policy. Offline recipient → `RECIPIENT_OFFLINE`.
4. Server assigns opaque ID + server timestamp, optionally creates an HMAC-signed envelope, and writes directly to recipient socket. It does not append to a room transcript or DB.
5. Sender and recipient keep their own UI copy locally, with client expiry metadata. Server-side transient byte buffers are released after processing; no message queue, retry backlog or message-body logging.
6. If the recipient disconnects between validation and write, send fails and message is not queued. Sender receives a delivery failure.

**Important:** network stacks and the Go handler necessarily hold bytes briefly while processing. “Zero-DB” means no durable or application-level message history, not zero memory/network processing.

---

## ৪. Belmo deployment contract (verify in current dashboard/docs)

Belmo deploy is primarily through its GitHub App/dashboard. Do not invent a Belmo CLI or unsupported config schema. Confirm the current runtime, buildpack/container support, environment variables, port contract, WebSocket support, custom domains, resource limits, health checks and free-tier terms before choosing a Dockerfile or build method.

### Application requirements
- Bind HTTP server to `0.0.0.0` and `process`-independent configured `PORT` (Go `net/http`); fail startup if missing/invalid port.
- `GET /healthz`: cheap readiness response, no DB query and no secrets; return only status/version/build ID. Keep detailed metrics private.
- `GET /readyz`: checks local readiness and optionally a short bounded DB health check; never include connection details.
- Handle `SIGTERM`: stop accepting new upgrades, close or drain sessions with `server.restart`, close DB pool, exit before platform grace deadline.
- WebSocket origin allowlist; reject unexpected Origin; require WSS outside local development.
- Set HTTP read/header/idle timeouts; WebSocket read deadline, pong handler and bounded write deadline.
- Use a bounded outbound queue per connection (e.g. 8–32 events, tune via load tests). If full, close slow consumer; do not allow unbounded buffering.
- No disk persistence for chat, queue or games. No local file upload path.

### Go runtime (starting point, not magic capacity tuning)
- Start with `GOMEMLIMIT=400MiB`; verify container limit and actual runtime overhead. If process is killed or GC thrashes, lower admission cap or tune after profiling—do not just raise the setting beyond container limit.
- Start with `GOMAXPROCS=1` for stated 0.5 vCPU only after confirming fractional CPU behavior; benchmark with runtime auto-detection/explicit value. The env is a scheduling control, not a guarantee of lower resource use.
- Start with default `GOGC` and measure; changing it to 50/75 can increase CPU cost and may hurt a 0.5 vCPU service. Tune only from profiles.
- `CGO_ENABLED=0` and linker stripping can reduce artifact size when dependencies permit. A smaller binary/container does not prove lower runtime memory or higher concurrent capacity.
- Avoid arbitrary claims that Go uses 10–15 MB total RAM; binary size and resident runtime memory are different quantities.

---

## ৫. WebSocket connection and room model

### In-memory structures (conceptual)

```go
type Client struct {
    SessionID [16]byte
    Conn      *websocket.Conn
    Out       chan []byte // bounded; never unbounded
    LastPong  time.Time
}

type Room struct {
    ID        [16]byte
    A, B      [16]byte
    Kind      RoomKind
    Game      GameState // only for active game; no chat transcript field
    CreatedAt time.Time
    Deadline  time.Time
}
```

- Maps protected by a small number of sharded mutexes or actor-style room goroutines. Choose one approach, benchmark it, and avoid one goroutine/timer per room unless measurements justify it.
- A room holds only members, room status, compact game state and timers. **No `[]Message`, message map, chat buffer, retry queue or durable session transcript.**
- Use one cleanup scheduler with bounded work batches, not an unbounded scan on every tick. Track live presence by lease/heartbeat; expiration should be monotonic-time-safe where possible.
- On process restart, all volatile rooms and presence disappear. Clients reconnect into a new session; do not replay history from DB.

### Matching queue atomicity
- Queue by a bounded set of allowlisted dimensions (language, broad region, vibe), not arbitrary client strings.
- Match pair operation must be atomic: remove both candidates, ensure distinct session IDs and both still connected, create one room ID, then notify both.
- A client can hold at most one queue entry and one active match. Cancel is idempotent.
- Age, gender or sensitive-attribute matching is out of initial scope; do not infer them.
- Empty queue fallback widens after 15–20 seconds. Do not create fake profiles to hide cold start.

### Liveness and heartbeat
- Ping every ~30–60 seconds (initial tuning choice), set pong deadline longer than one interval plus network jitter.
- WebSocket Ping/Pong indicates transport liveness, not whether a mobile app is foreground. Presence should be removed when app explicitly backgrounds/disconnects and expire after a short server lease if no heartbeat.
- Avoid claiming immediate presence removal on browser background: mobile browser suspension behavior varies.

---

## ৬. Versioned wire protocol

Use one compact JSON envelope. Compact key names save little compared with clarity and increase debugging cost; keep readable names unless real bandwidth profiling proves a need.

```json
{"v":1,"type":"chat.send","requestId":"opaque-client-id","roomId":"opaque-room-id","text":"hello"}
```

Server event example:

```json
{"v":1,"type":"chat.delivered","roomId":"opaque-room-id","message":{"id":"opaque-id","sender":"peer-token","sentAt":"2026-12-31T06:00:00Z","expiresAt":"2026-12-31T08:00:00Z","text":"hello","keyId":"k1","signature":"base64url-hmac"}}
```

### Initial event set
- Session: `session.hello`, `session.ready`, `session.expired`
- Presence/card: `presence.update`, `presence.changed`, `card.publish`, `card.remove`
- Match: `match.join`, `match.cancel`, `match.found`, `match.timeout`
- Chat: `chat.send`, `chat.delivered`, `chat.delivery_failed`, `chat.expired`, `chat.close`
- Friends: `friend.offer`, `friend.accept`, `friend.decline`, `friend.remove`
- Games: `game.start`, `game.move`, `game.state`, `game.end`, `game.quick_chat`
- Safety: `safety.report`, `safety.block`, `error`

All event bodies get strict schemas, max lengths, allowlists and version checks. Unknown/oversized events are rejected. Server derives sender identity from authenticated connection; never trust a client-provided `sender` field.

### Limits (initial values to test)
- WebSocket max frame: start 8 KiB (not 1 KiB: protocol envelope + Bengali UTF-8 can exceed it); chat text max 500 Unicode code points and encoded byte limit (e.g. 2 KiB).
- One active WebSocket per session, bounded reconnect grace, one queue entry, one active room.
- Per-message and per-IP rate limit with burst allowance; use short-lived in-memory token buckets and bounded cardinality. IP-based controls must account for mobile carrier NAT and avoid permanent raw-IP storage.
- No WebSocket compression (`permessage-deflate`) initially: small text often does not justify CPU/memory and compression can introduce resource/security concerns. Re-evaluate only with measurements.
- Read/write buffer sizes and `sync.Pool` are implementation details, not guaranteed per-connection savings. Profile first; do not pool references to sensitive buffers beyond their lifecycle.

---

## ৭. Report relay to Telegram Bot API

### Flow
1. Browser submits a report with reason, selected signed message envelopes, opaque room/report context and current session proof over WSS/HTTPS.
2. Go validates active/recent room membership, payload size, reason enum, rate limits and each HMAC signature. Signature authenticates server-issued fields only; it is not proof of the report’s truth.
3. Go creates a random report ID and sends a bounded report payload to a **private Telegram admin chat/group** using the Bot API over HTTPS. Payload includes report ID, reason, server time, pseudonymous reporter/target IDs, and only the selected evidence. It excludes phone/email, raw IP, session cookie, auth token, unrelated transcript and screenshot unless a separate policy is approved.
4. Server reports success to browser only after Telegram returns a successful Bot API response. If Telegram times out/fails, show “report not confirmed”; allow a user retry during the current tab session. No durable report copy is written to Supabase. A small bounded RAM retry queue may be considered later, but process restart can lose it.
5. Admin reviews the Telegram item and uses the separate admin app to ban/unban the pseudonymous target. Telegram messages must never themselves execute privileged commands.

### Telegram constraints and privacy
- Telegram is a third-party report inbox and stores the report payload according to Telegram’s own service behavior. The application cannot guarantee Telegram-side retention, deletion, backups or availability. Do not promise automatic expiry unless a documented, tested bot deletion mechanism is verified against current Telegram API constraints.
- Use a private destination with named admins only; enable strong Telegram account security; no public channel; periodically remove report data after review according to a written manual policy.
- Disclose that selected user-reported message evidence is sent to Telegram. Avoid sending more than needed. If strict “no message text leaves the app” becomes a requirement, switch to metadata-only reports and accept weaker investigations.
- Bot token is a Belmo protected runtime secret, never in browser JS, source, logs or the admin UI. Restrict bot permissions and destination ID. Rotate token immediately if exposed.
- Bot API message limits can be smaller than a report; impose selection/text limits, escape formatting safely (plain text preferred), split by report ID, and handle partial delivery without claiming the report is complete.

### HMAC canonicalization
Do not HMAC ad-hoc JSON serialization (field order/escaping can vary). Define versioned canonical bytes, e.g.:

```text
version || key_id || room_id || message_id || sender_pseudonym || sent_at_unix_ms || SHA256(UTF8(text))
```

HMAC detects post-signing alteration of signed fields, but not false context, a compromised client/server, or key compromise. Keep keys server-side, use key IDs and rotation, and verify in Go. Do not call it “100% tamper-proof.”

---

## ৮. Browser-side chat session cache

### Suggested record

```json
{
  "roomId":"opaque-room-id",
  "messageId":"opaque-id",
  "sentAt":"server-issued timestamp",
  "expiresAt":"server-issued timestamp + 2h",
  "text":"message text",
  "signature":"server HMAC"
}
```

### Lifecycle
1. Use `sessionStorage` for the current tab session. On receipt, validate schema and display as text with framework escaping; store only until `expiresAt` (2h maximum).
2. On page load, room open and periodic sweep, delete expired items. Tab close normally clears the session; reload may preserve it. Browser crash/session restoration varies, so no guarantee beyond explicit TTL cleanup.
3. On `chat.close`, `Next`, block or user-initiated `Disconnect`, delete that room’s records and clear in-memory UI state immediately.
4. If close event cannot reach a disconnected browser, local state cannot be remotely erased; tab close or later expiry sweep clears it. Screenshots/copy, extensions and manual capture cannot be prevented.
5. `sessionStorage` is readable by same-origin JavaScript and is not an XSS boundary. Use strict CSP, safe text rendering, no unsafe HTML and dependency hygiene.
6. Service worker caches only static shell assets; never cache chat payloads, API results or private routes in Cache Storage.

### XSS and privacy controls
- Strict CSP with nonce/hash strategy; no inline unsafe scripts; Trusted Types if compatible.
- Render chat as text, never user-controlled HTML/Markdown rendering without a vetted sanitizer.
- Limit third-party scripts; no ad/analytics trackers in chat.
- Avoid putting session tokens or report content in URL, referrer, crash reports, console output or telemetry.
- Browser storage encryption with a key available to same-origin JS does not protect against XSS; do not claim it does.

---

## ৯. Chess and Ludo server authority

### Chess
- Server stores board and clocks only, not chat. A compact fixed-size board is possible, but encode carefully; a board array alone is insufficient: side-to-move, castling rights, en-passant square, halfmove/fullmove counters, clocks and repetition context may matter.
- Prefer a tested Go rules library after reviewing license/maintenance or build a small verified engine with perft suites. Server parses a legal move request, applies it to authoritative state and broadcasts resulting state/delta.
- Clock based on server monotonic time; client display is cosmetic. Reconnect grace and resignation/timeout rules must be explicit.
- Initial time controls: `3+0` and `5+0` only after clock implementation passes tests.

### Ludo
- Exact rules are a product decision, not assumed. Document 2 or 4 tokens, entry roll, six/doubles, safe cells, capture, finish, timeout and disconnect before coding.
- Server uses `crypto/rand` for dice; persist no seed or game history. For auditability in disputes, consider commit-reveal per game only if requirements justify it; otherwise document that no replay/audit survives process restart.
- Validate every move against server state; do not accept client-supplied dice, turn, winner or board state.
- Safe quick-chat is `preset_id` allowlist + cooldown.

### Payload size / game room
Compact state can be small, but actual struct size, map overhead, pointers, channels and connection buffers dominate. Do not promise `<500 bytes per room` until measured with Go heap profiles. The goal is bounded state, not a guessed byte count.

---

## ১০. Admin app and Supabase schema proposal (persistent non-report data)

> Schema is conceptual. Before actual SQL/migrations, inspect current Supabase project settings and apply least-privilege/RLS, indexes and connection-pool rules. No chat or report-evidence table exists by design; report payload goes to Telegram.

### Tables

#### `anonymous_profiles` (optional; needed only for durable friend identity)
- `id uuid primary key` (opaque; generated server-side)
- `code_name text not null` (bounded length; no PII claim; validation required)
- `avatar_seed bytea` or bounded integer (only if seed not derivable from ID)
- `created_at timestamptz not null default now()`
- Do not store full IP, user agent, email or phone.

#### `friendships`
- `id uuid primary key`
- `user_low uuid not null references anonymous_profiles(id) on delete cascade`
- `user_high uuid not null references anonymous_profiles(id) on delete cascade`
- `created_at timestamptz not null default now()`
- `check (user_low < user_high)` and unique `(user_low,user_high)` prevent reversed duplicates.
- Store a row only after mutual acceptance; block/unfriend behavior must be transactional.

#### `blocks` (only if cross-session persistence is required)
- `blocker_id uuid not null`, `blocked_id uuid not null`, `created_at timestamptz not null`
- Unique pair, self-block check; avoid storing raw HMAC secret or raw device fingerprint.
- Decide whether block is account/device-bound, key-rotation compatible and deletable. HMAC identifiers are pseudonymous, not anonymous if linkable.

#### `intro_cards` (optional persistence)
- `id uuid primary key`, `owner_id uuid`, `community_id text`, bounded JSONB of allowlisted template fields, `created_at`, `expires_at`
- Index only actual feed filters, e.g. `(community_id, expires_at)`; avoid over-indexing on free tier.
- If feed must show only currently live users, join with RAM-only presence is not expressible in SQL. Server filters cached DB cards against in-memory online sessions. Offline owner card deletion at 5m uses RAM timer plus periodic expiry cleanup; server restart clears presence and must conservatively hide stale cards.
- Consider whether cards truly need Supabase persistence. If cards are strictly online-only and server restart can clear them, RAM-only cards may be simpler and better aligned with zero-durable identity.

#### `bans`
- `id uuid primary key`, `target_pseudonym bytea` (bounded fixed-size hash/token), `reason_code text`, `created_by uuid`, `created_at timestamptz`, nullable `expires_at`, nullable `revoked_at`.
- Index active target lookups; unique/transaction rules prevent duplicate active bans. The API must not accept arbitrary raw target IDs without admin authorization.
- Ban identity is only as durable as the anonymous pseudonym; browser reset/device change can evade device-bound bans. Document this limitation; do not secretly fingerprint users.

#### `sponsor_slots` / `app_settings`
- `sponsor_slots`: safe title/body/image reference if added later, HTTPS destination, placement, optional community, schedule and `enabled` flag. Validate allowed URL schemes and content.
- `app_settings`: allowlisted non-secret values only. Never put Telegram token, signing key, service-role key or passwords in this table.

#### `admin_audit`
- Admin actor ID, action enum, target record ID, timestamp, outcome; no chat text, evidence or secrets.

### Admin app and data access security
- Admin app is a separate protected route/origin (preferred) or clearly isolated app surface. Require MFA, admin allowlist, RBAC, short session, CSRF defenses for cookie-authenticated mutations, re-authentication/confirmation for ban and settings changes, and append-only audit records.
- Bot token is used only by Go backend to send reports. Do not create Telegram command handlers for `/ban` or settings in MVP; bot is outbound report inbox only.
- Enable RLS on tables exposed through Supabase APIs; define/test policies before any browser access. Prefer Go backend using private DB credential; never ship Supabase service-role key to frontend. Since service-role bypasses RLS, backend authorization is mandatory.
- Sponsor configuration accepts only safe bounded text and validated HTTPS URLs; no arbitrary HTML, scripts or third-party ad tags in MVP.
- Keep migrations reviewed and versioned. Use parameterized queries and explicit columns, statement timeouts, context deadlines, bounded pagination, and only indexes justified by queries.
- Use `pgxpool` with Supabase’s documented pooler endpoint if needed; verify transaction vs session mode constraints. Keep pool small (initial `MaxConns=2–3`, `MinConns=0`) and confirm actual connection string/port in project dashboard.
- Supabase stores durable bans, friendship/card data if approved, sponsor settings and admin audit; no chat text or report evidence under current policy.

---

## ১১. Capacity protection, observability and load testing

### Metrics (no content)
- active connections, active rooms, queue depth, admission rejections
- WS message count/bytes by event type (never body), send failure, slow consumer closures
- heap bytes/GC cycles/pause, goroutines, CPU, DB pool usage, API/WS latency histogram
- low-cardinality error codes; avoid session IDs and raw IP labels

`/healthz` should expose only simple status publicly. Detailed metrics should be private/authenticated or read from Belmo’s supported monitoring tools. Never add chat body to traces or errors.

### Capacity test plan
- Create representative Go build and run load tests from an authorized test machine/sandbox against staging, not production.
- Test idle WebSocket sockets, realistic chat event rate, match churn, game rooms and reconnect storms separately.
- Ramp gradually (e.g. 25 → 50 → 100 connections) and observe resource/latency; do not jump directly to an unsupported 2,000 connection claim.
- Include slow consumers, frame floods, invalid JSON, concurrent match cancellation, deploy drain and Supabase slow/down.
- Establish `MAX_ONLINE_USERS` below first unacceptable latency/memory/CPU point with headroom. If Belmo plan caps sockets/bandwidth lower than app, that platform limit governs.
- Record p50/p95/p99 latency and peak RSS; repeat test after changes. Do not use InstaBox free tier as an always-on production host; it may be suitable for temporary development/load-test tooling only if its current terms and public network access allow it.

### Graceful overload
1. Before upgrade, return `503 Service Unavailable` + short `Retry-After` where HTTP permits.
2. For already-open sockets at high-water mark, stop accepting new rooms/queue entries, continue existing sessions if healthy, and send `server.busy` to new actions.
3. Client shows honest “এখন বেশি চাপ—কিছুক্ষণ পরে চেষ্টা করুন” page with exponential backoff + jitter.
4. Never report a queue position unless the server actually maintains a bounded fair waiting queue.
5. If Supabase fails, disable only persistence-dependent features (e.g. new friendship writes/cards) with clear error; live chat can continue if policy permits and no safety dependency is bypassed.

---

## ১২. Security, privacy and operational checklist

### Before launch
- [ ] Origin allowlist, WSS only in production, TLS verified
- [ ] Turnstile server-side token verification and replay/expiry checks
- [ ] Session cookie signed, short bounded lifetime, `HttpOnly; Secure; SameSite` policy; CSRF protections for cookie-authenticated HTTP mutations
- [ ] Strict CORS, CSP, HSTS after domain/TLS stable, `Referrer-Policy: no-referrer`, `X-Content-Type-Options: nosniff`, `Permissions-Policy`
- [ ] WebSocket frame/size/rate limits, bounded per-client queues, slow-consumer closure
- [ ] No message body, session token, invite code or report text in logs/traces/analytics
- [ ] Secret values only as encrypted runtime environment variables in Belmo dashboard; never in repo/build output
- [ ] Supabase RLS tested, private key only in backend, DB connection/timeouts bounded
- [ ] Data map and privacy notice describe transient network processing, local storage, report exception, browser/screenshots limitations, deletion behavior and identity limitations
- [ ] Report access, retention, appeal and deletion runbook; admin MFA/RBAC/audit
- [ ] 18+ self-attestation language does not claim verified age; local legal/safety review
- [ ] Chess/Ludo rules and random outcome handling tested
- [ ] Belmo resource, free-tier and deployment constraints verified from dashboard/docs
- [ ] Backups contain persistent allowed data only; explicitly test no chat transcript enters DB backups

### Incident and deploy
- Deploy is a planned room-termination event. Drain, warn connected users if possible, close all rooms, then restart.
- If signing key leaks, rotate key ID/secret; reject or treat old envelopes according to report policy. No key in source maps/client.
- If DB/service credential suspected, rotate in dashboard, investigate access logs and review RLS/backend authorization.
- If abuse/report volume exceeds available review capacity, pause new matching or affected feature rather than claim moderation coverage that does not exist.

---

## ১৩. Open engineering decisions (M0)

1. Framework: `Vite + Preact`, Svelte or React?
2. `sessionStorage` chosen; test tab close/reload/crash restore behavior and explain it accurately.
3. Configure the Telegram private admin destination, admin membership/security, report fields and manual deletion procedure. Telegram-side retention is not guaranteed by the app.
4. Anonymous friendship/ban pseudonym persistence: how is stable identity recovered after cookie/browser clearing? Is losing friends or resetting a device-bound ban acceptable?
5. Are intro cards persistent in Supabase or ephemeral in Go RAM? Persistent cards conflict somewhat with an online-only footprint and need owner choice.
6. `/play/<code>` is v1.1 fast-follow; define TTL, creator disconnect, atomic redemption and invite abuse controls before implementation.
7. Ludo uses 4 tokens per player; finalize standard rules, clock/disconnect behavior.
8. Final hub list, `VibeKotha` domain/trademark/handles, and moderation response owner.
9. Belmo deployment details (runtime/build method, port/health check, WebSocket support, custom domain, limits) verified in dashboard/docs.

---

## ১৪. References / assumptions to re-check

- Belmo deploy is through GitHub App/dashboard; application should bind `0.0.0.0:$PORT`, expose lightweight health endpoint and use dashboard-managed encrypted env vars. Current plan details may change; validate at `https://belmo.io` / `https://belmo.io/docs`.
- Supabase Free quotas and inactivity rules change. Verify current official pricing and database/pooler docs immediately before launch.
- Browser storage and HMAC are not substitutes for a threat model, XSS prevention, privacy notice or moderation operations.
- Go runtime knobs and concurrency numbers are not capacity guarantees. Use actual profiles and load tests on the intended deployment path.
