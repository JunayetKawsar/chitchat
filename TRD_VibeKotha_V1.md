# VibeKotha — Technical Requirements Document (TRD) v1.0

> **Status:** Draft / implementation-ready after owner decisions · **Date:** 31 December 2026  
> **Companion docs:** [PRD](./PRD_VibeKotha_V1.md) · [App flow](./APP_FLOW_VibeKotha_V1.md) · [Backend schema](./BACKEND_SCHEMA_VibeKotha_V1.sql)

## 1. Scope

This document defines the technical direction for VibeKotha MVP: static PWA, one Go backend on Belmo, Supabase Postgres for allowed persistent records, WebSocket chat relay, Telegram report delivery, protected admin configuration and server-authoritative games. It does not create resources, run migrations, or deploy anything.

## 2. Architecture

```mermaid
flowchart LR
    Visitor["Visitor PWA"] -->|"HTTPS / WSS"| Pages["Cloudflare Pages / DNS / TLS"]
    Pages -->|"API and WS origin (routing to verify)"| Go["Belmo Go API: single process"]
    Admin["Admin PWA: MFA + allowlist"] -->|"HTTPS, admin session"| Go
    Go -->|"pgx TLS; non-report persistent records"| PG["Supabase Postgres"]
    Go -->|"outbound Bot API only"| TG["Private Telegram admin inbox"]
    Go -->|"server verification"| Turnstile["Cloudflare Turnstile"]
```

> Cloudflare Pages does not automatically proxy arbitrary WebSocket traffic. Confirm supported DNS/origin/WebSocket routing for the chosen domains and Belmo endpoint. Keep static frontend hosting separate from the Go WSS origin if necessary.

### Component responsibilities
- **Web PWA:** UI, `sessionStorage` message cache, local expiry/wipe, Turnstile widget, safe text rendering. Never receives database service-role credentials or Telegram bot token.
- **Go API:** session validation, WebSocket relay, matchmaking, cards/presence, games, HMAC verification, Telegram outbound report send, admin API, database access and admission control.
- **Supabase Postgres:** allowlisted persistent entities only: anonymous pseudonyms/friendships/blocks/bans, cards if approved, sponsor slots, safe app settings, admin membership and audit. No normal chat or report-evidence table.
- **Telegram Bot API:** outbound report inbox only. No inbound command execution for bans or settings in MVP.
- **Cloudflare Turnstile:** server-side challenge validation. Not a substitute for rate limits or moderation.

## 3. Deployment and runtime requirements

### Belmo validation gate
Before choosing build/deploy details, verify current Belmo dashboard/docs for Go/container support, port, WSS, custom domain/origin, health checks, CPU/RAM, bandwidth, socket limits, process restarts, free-tier Terms and environment secrets. Deploy through Belmo’s supported GitHub App/dashboard path. No assumed CLI/schema.

### Go service requirements
- Listen on `0.0.0.0:$PORT`; fail fast on invalid or missing required configuration.
- `GET /healthz` is small and does not expose secrets or query the database. Readiness may have bounded dependency checks separately.
- graceful `SIGTERM`: stop admissions, notify/drain sessions where possible, close rooms and DB pool; active RAM-only rooms are lost on restart.
- WSS only in production; strict allowed Origin list; handshake timeout and HTTP timeouts configured.
- Bound every WebSocket outbound queue; close slow consumers rather than buffer forever.
- No local disk write path for chat, reports, game history or uploaded files.
- Initial `GOMEMLIMIT=400MiB` is a test starting point only; measure against actual container limit. Keep `GOMAXPROCS` and `GOGC` at measured settings; no concurrency claims from runtime knobs alone.

## 4. Domains and route map (proposed)

| Route | Method/transport | Purpose | Auth/rate policy |
| --- | --- | --- | --- |
| `/healthz` | GET | Liveness | public, minimal |
| `/readyz` | GET | Readiness | public/private as platform permits; no secrets |
| `/api/v1/session` | POST | Start anonymous session | Turnstile as risk-based; strict rate cap |
| `/api/v1/cards` | GET/POST/PATCH/DELETE | Card feed and owner card | signed anonymous session; bounds/paging |
| `/api/v1/friends` | GET | Friend list | signed session; no transcript |
| `/api/v1/friends/{id}` | POST/DELETE | Accept/remove friendship | signed session; CSRF protection if cookie-authenticated |
| `/api/v1/admin/bans` | GET/POST | List/create bans | admin MFA + role + audit + CSRF protection |
| `/api/v1/admin/bans/{id}` | DELETE/PATCH | Revoke/expire ban | admin MFA + role + confirmation + audit |
| `/api/v1/admin/sponsors` | GET/POST/PATCH/DELETE | Sponsor slot settings | admin role + validation + audit |
| `/api/v1/admin/settings` | GET/PATCH | Non-secret safe feature flags | admin role + allowlist + audit |
| `/ws/v1` | WSS | Match, chat, games and reports | signed session + Origin + connection/message limits |

Routes and shapes are proposals and should be versioned before implementation. Avoid adding REST endpoints that duplicate WebSocket behavior without a need.

## 5. Anonymous session and identity

- Server issues a random opaque session ID; browser receives a signed `HttpOnly; Secure; SameSite=Lax` cookie with bounded expiry. Cookie stores only the small session token, never chat.
- For durable friendship/ban, the user needs a stable pseudonymous profile ID. The precise client recovery method must be chosen (e.g. signed persistent first-party cookie vs device-local key); it must not become covert fingerprinting. Browser data clearing/device change can reset anonymous identity.
- Keep signing keys and HMAC secret only in Belmo protected runtime secrets. Separate keys by purpose and key ID; plan rotation.
- Session admission verifies active ban state; a ban check failure should follow an explicit fail-closed policy for new sessions (recommended) while existing moderation workflow remains available.

## 6. WebSocket protocol requirements

### Envelope
Readable JSON, versioned. Do not abbreviate fields until measurement proves it matters.

```json
{"v":1,"type":"chat.send","requestId":"opaque-id","roomId":"opaque-id","text":"hello"}
```

Client cannot choose sender identity; server derives it from the authenticated connection.

### Events
`session.ready`, `presence.update`, `card.changed`, `match.join`, `match.cancel`, `match.found`, `intro.request`, `intro.accept`, `chat.send`, `chat.delivered`, `chat.failed`, `chat.close`, `friend.offer`, `friend.accept`, `friend.remove`, `game.start`, `game.move`, `game.state`, `game.end`, `game.quick_chat`, `safety.report`, `safety.block`, and `error`.

Each event has schema, maximum bytes, enum validation and version behavior. Unknown event types are rejected; no arbitrary JSON is stored or forwarded blindly.

### Starting limits for load test (not guaranteed capacity)
- Max incoming WS frame: 8 KiB initial; chat text max 500 Unicode code points and separately bounded UTF-8 bytes.
- No `permessage-deflate` initially.
- One active socket, queue entry and room per pseudonymous session.
- Ping interval approximately 30–60 seconds; pong/read/write deadlines include network jitter.
- Per-session and bounded per-IP token bucket. Carrier NAT is considered; IP is not sole identity.
- `MAX_ONLINE_USERS`, `MAX_ROOMS`, `MAX_QUEUE_DEPTH`, and `MAX_MESSAGE_RATE` are configuration values derived from testing.
- High water mark stops new admission/room creation before memory/CPU exhaustion. Return `503` / `server.busy` and a retry hint; a visible “waiting room” is only shown if a real bounded queue exists.

## 7. Message privacy and session cache

### Server
- Validate sender membership, recipient online state, room state, length, policy and rate. Offline recipient returns `RECIPIENT_OFFLINE`; never queue.
- Relay only to the recipient; no transcript array, Redis, message retry backlog, persistent stream, file, log, trace, analytics or backup.
- Message bytes exist transiently in request/connection buffers while processed; do not claim they never touch RAM.
- Room close, `Next`, block, report, timeout or restart clears server room/game state and signals connected tabs.

### Browser
- Use `sessionStorage` for current tab session, expiry at server timestamp + max 2 hours, explicit purge on load/interval and room-close events.
- Tab close normally clears `sessionStorage`; reload may retain. Browser crash/session restore differs by browser. Test supported browsers and disclose limitations.
- Cache Storage/service worker is static-shell only. No transcript caching in service worker.
- Render user text as escaped text, no unsafe HTML/Markdown by default. CSP and XSS defenses are required because same-origin JS can read session storage.
- A disconnected peer cannot receive a remote wipe. A recipient can screenshot/copy; do not promise guaranteed deletion from their device.

## 8. Report delivery and Telegram integration

### Payload
- report ID (random), server timestamp, enum reason, opaque pseudonymous reporter/target IDs, signed selected evidence, app version and minimal technical metadata needed for review.
- Exclude full IP, email/phone, cookie, access token, bot token, unrelated transcript and raw user-agent by default.
- Keep report count/size bounded. Use plain text or safe escaped text; split into multiple Telegram messages if size limit requires it and correlate using report ID.

### Delivery
- Go calls Telegram Bot API outbound over HTTPS with bounded timeout and response body limits. Token comes only from runtime secret.
- Success is shown only after valid Telegram API response. On failure, browser gets `REPORT_DELIVERY_FAILED` and may retry in the same tab; no DB fallback. Prevent unlimited repeated submissions with rate limits and idempotency key in short-lived RAM.
- Telegram chat ID is allowlisted configuration; the bot is private inbox only. Do not accept incoming `/ban`, `/settings` or arbitrary commands in MVP.
- Define handling of partial delivery, duplicate report submissions, bot blocked/removed from group, Telegram outage, and manual deletion after review.

### Trust limitations
HMAC authenticates the signed fields after server issuance, not truth or harmful intent. A report can be misleading. Admin reviews context from what was submitted and applies policy. Telegram stores third-party data under its service behavior; no app-side guaranteed TTL/deletion claim.

## 9. Admin app

- Separate protected app path/origin if practical; frontend is static but all privileged actions call Go API.
- Authentication: admin-only identity (Supabase Auth or other selected admin auth), mandatory MFA, allowlist and server-side authorization. No public sign-up. Do not trust client user metadata for roles.
- Admin authorization comes from server-checked allowlist/role record. Prefer role in a protected server-managed table (`admin_members`), not user-editable metadata.
- Operations: ban/unban/expire pseudonymous target; sponsor CRUD/schedule/enable; allowlisted non-secret settings; admin action audit. Report content stays in Telegram.
- Ban action requires target ID, reason code, optional expiry and explicit confirmation. Audit records admin actor, action, entity ID and time; no report body.
- `app_settings` can contain safe thresholds/feature flags only; never secrets or arbitrary code/script/HTML.
- CSRF protection for cookie-authenticated writes, restrictive CORS, secure cookie flags, short session, re-auth for sensitive changes, and rate limits.

## 10. Supabase/Postgres contract

- Applied integration record: [BACKEND_SCHEMA_VibeKotha_V1.sql](./BACKEND_SCHEMA_VibeKotha_V1.sql). Two migration records are present in the confirmed Supabase project; do not replay the file as a fresh migration.
- No `chat_messages` or `moderation_reports` text table.
- Private schema (e.g. `app_private`) not exposed through Data API; revoke access from `anon` and `authenticated`. Direct Go backend uses protected DB credentials and application authorization. Do not put service-role credentials in frontend.
- RLS enabled as defense in depth for persistent tables. Admin app actions do not bypass Go authorization. Any browser-exposed table/view requires a specific tested policy; views use `security_invoker=true` when applicable.
- `pgxpool`: use current dashboard-provided connection string; choose transaction/session pooler based on requirements; cap pool around 2–3 initially, `MinConns=0`, context/query timeouts, monitor wait/errors. Do not hardcode port assumptions.
- Parameterized queries, explicit columns, bounded pagination, indexes for measured access patterns; no `SELECT *` in hot path.
- Migrations are reviewed, staged, backed up where supported, and tested in a disposable/staging project before production. This task only writes the proposal file.

## 11. Data model summary

| Entity | Durable? | Core fields (summary) |
| --- | --- | --- |
| Anonymous profile | Yes, if friendship/ban persistence is retained | opaque UUID, pseudonym, Code Name, avatar seed, created timestamp |
| Friendship | Yes | normalized user pair, status/consent timestamps |
| Block / ban | Yes | opaque target, reason code, actor, creation/expiry/revoke |
| Intro card | optional | owner, community, allowlisted fields, expiry; presence remains RAM-only |
| Sponsor slot | Yes | safe content, HTTPS URL, placement, schedule, enabled |
| App setting | Yes | allowlisted key and JSON value, updated by admin |
| Admin member | Yes | Supabase Auth user ID, role/status |
| Admin audit | Yes | actor, action, entity ID, timestamp; no report content |
| Report evidence | **No Supabase row** | report selected evidence delivered to Telegram |
| Chat message | **No durable row** | relay only; client `sessionStorage` |

## 12. Chess and Ludo

- Server is authoritative for board state, turn, clock, dice and terminal state. Client submits intent/move only.
- Chess uses a maintained reviewed Go rules package or a verified minimal engine with perft/property tests. `3+0` and `5+0` clocks use server monotonic time.
- Ludo starts with four tokens per player. Exact rules (entry roll, safe squares, captures, six/doubles, finish, timeout/disconnect) require written owner sign-off before implementation.
- Dice generated server-side with `crypto/rand`; never trust client dice/board/winner.
- Game state is RAM-only; restart ends games. Quick-chat only allowlisted preset IDs.
- Tests: invalid moves rejected, simultaneous move race, clock edge cases, reconnect/grace, deterministic test RNG injected only in tests, no production seed logging.

## 13. Observability, security and test gates

### Privacy-safe monitoring
- Counts/latency/resource only: active connections, rooms, queue, matches, games, reports delivered/failed, bans, DB pool health.
- Never log chat/report text, HMAC secret, bot token, session cookie, raw invite code or DB credential.
- Public `/healthz` returns only status/version; detailed metrics are protected or platform-native.

### Test gates
- Unit: validators, HMAC canonicalization, report payload serialization, card field allowlists, ban enforcement, Ludo and chess rules.
- Integration: WSS origin, expired/forged session, Turnstile failure, Telegram success/failure/timeout/oversize response, Supabase outage/pool, admin role/CSRF, no duplicate matches.
- Privacy: assert chat/report evidence absent from DB, app logs, traces, analytics and service worker cache; confirm report fields only leave to approved Telegram destination.
- Load: ramp staged WebSocket sessions, realistic message rates/game rooms/reconnect storm/slow peer. Set caps from measured RSS/CPU/p95 and Belmo quotas; no unsupported target number.
- Security: XSS/HTML injection, request forgery, rate abuse, IDOR in admin and ban APIs, secret scanning, CSP, role escalation, RLS and SQL parameterization.

## 14. Configuration keys (names only; never commit values)

- `PORT`
- `DATABASE_URL` (runtime secret; use project-provided secure pooler string)
- `TELEGRAM_BOT_TOKEN` (runtime secret)
- `TELEGRAM_ADMIN_CHAT_ID` (restricted destination ID)
- `MESSAGE_SIGNING_KEY_CURRENT` / key identifier and rotation configuration (runtime secret)
- `COOKIE_SIGNING_KEY` (runtime secret)
- `TURNSTILE_SECRET_KEY` (runtime secret)
- `TURNSTILE_SITE_KEY` (public frontend config)
- `ALLOWED_ORIGINS`
- `MAX_ONLINE_USERS`, `MAX_ROOMS`, `MAX_QUEUE_DEPTH`, rate limits
- `ADMIN_ALLOWED_EMAILS` or admin identity configuration; do not treat client-provided email as authorization
- sponsor/app safe settings should be DB-backed, not untrusted env JSON

## 15. Unresolved implementation decisions

1. Confirm domain and verify `VibeKotha` brand clearance.
2. Choose Preact/Svelte/React for PWA/admin.
3. Decide whether cards are persistent in Supabase or RAM-only, balancing discovery vs privacy/restart behavior.
4. Define anonymous profile ID recovery/reset behavior and whether friends survive browser data clear.
5. Select admin authentication provider and MFA method; user asked admin app, but auth provider is not chosen.
6. Approve Telegram destination, admin membership, report payload fields and manual deletion cadence.
7. Approve exact Ludo rules and `/q/<code>` scope.
8. Verify Belmo WebSocket/build/port/health/runtime/limits and Supabase plan/pooler from dashboards.
