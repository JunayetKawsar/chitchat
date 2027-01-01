# VibeKotha — Product Requirements Document (PRD) v1.0

> **Status:** Draft for owner review · **Date:** 31 December 2026 · **Product code name:** VibeKotha (`ভাইবকথা`)  
> **Companion docs:** [TRD](./TRD_VibeKotha_V1.md) · [App flow](./APP_FLOW_VibeKotha_V1.md) · [Backend schema](./BACKEND_SCHEMA_VibeKotha_V1.sql) · [Blueprint v3.0](./BLUEPRINT_V3_BN.md)

## 1. Product summary

VibeKotha is a Bengali/English, web-first, 18+ community-intro and anonymous 1-on-1 chat product. People can start a random text chat or browse small interest hubs, play server-authoritative chess or 1v1 Ludo, and optionally become anonymous friends by mutual consent. The product competes through low-friction entry, context before chat, shared play, and clear safety/privacy behavior—not by copying another service’s brand or UI.

**Brand is provisional:** check domain, trademark, social handles, and legal availability before public use.

## 2. Problem and opportunity

Random chat is easy to enter but often has little shared context, quick disconnects, and no safe way to reconnect. Interest cards and lightweight games give people a reason to begin and continue a conversation. MVP must stay small enough to operate on one Belmo Go service and Supabase Free without storing normal chat history.

## 3. Goals

1. Let a new visitor start browsing or matching without an account or phone/email.
2. Make community context available before a chat, with only 3–4 focused hubs at launch.
3. Relay text in real time while keeping normal conversation out of durable app databases, backups, and logs.
4. Provide a clear report → private Telegram inbox → admin ban workflow.
5. Keep ban, friendship, sponsor, and safe application settings in small persistent records where needed.
6. Ship chess and 1v1 Ludo as separately gated, server-authoritative games.
7. Fail gracefully under free-tier resource limits and be honest about service/data limitations.

## 4. Non-goals for MVP

- Photo, audio, video, file upload, public group chat, or permanent message history.
- Offline message delivery or queued offline intro requests (Option A only).
- Public leaderboards, betting, paid entry, virtual coins, 4-player Ludo, public shaming.
- Robust identity or age verification. An 18+ self-attestation does not prove age.
- Cross-device friend recovery, account login, mobile native apps, push notifications.
- A promise that screenshots, copying, browser extensions, compromised devices, or Telegram retention can be prevented.
- Two independent Belmo accounts used as a load-balanced pair; RAM-only matchmaking is single-node in MVP.

## 5. Target users

- **Visitor:** wants a quick anonymous conversation; should reach match in a few clear steps.
- **Community browser:** wants to find people around a shared interest without joining a public channel.
- **Game pair:** wants to play chess or Ludo with a live partner while chatting.
- **Moderator/admin:** owner or trusted reviewer who receives reports in Telegram and uses the admin app to ban/unban or configure sponsors/settings.

MVP hubs proposed: `Chill & Late Night`, `Students / Campus (18+)`, `Gamers`, and `Anime & Pop Culture`. Final list must be approved. Doctors/teachers hubs are deferred.

## 6. Core user journeys

Detailed flow charts are in [APP_FLOW_VibeKotha_V1.md](./APP_FLOW_VibeKotha_V1.md).

### 6.1 Start instant chat
Landing → language/safety/18+ acknowledgement → optional vibe/region → queue → match → text chat → continue or game/friend → report/block/Next/disconnect.

### 6.2 Browse intros
Landing → hub/feed → online card → send invite while target online → target accepts → private chat/game. Offline targets cannot receive requests; there is no pending queue.

### 6.3 Report and ban
Reporter selects reason and relevant message(s) → Go verifies signed evidence and sends report to restricted Telegram admin inbox → admin reviews in Telegram → admin opens protected admin app and bans/unbans the pseudonymous target ID. Report text/evidence is not copied into Supabase.

### 6.4 Admin configure
Admin signs in to protected admin app (MFA/allowlist) → manages bans, sponsor slots, and allowlisted non-secret app settings → action is audited. Telegram bot does not accept privileged commands.

## 7. Functional requirements

### Entry and session
- **FR-01:** Serve a responsive web app from Cloudflare Pages; support Bangla and English.
- **FR-02:** Require explicit 18+ self-attestation and show safety/privacy summary. Do not label it age-verified.
- **FR-03:** Create an anonymous pseudonymous session; do not request email/phone in MVP.
- **FR-04:** Provide generated Code Name and deterministic geometric avatar; reject/limit PII in custom fields.

### Cards and matching
- **FR-10:** Show only allowlisted card fields and public tags from approved hubs.
- **FR-11:** Expose cards as active only while an owner’s live session is present; online presence is ephemeral.
- **FR-12:** Match two distinct active users atomically; a session has at most one active queue entry and one room.
- **FR-13:** Widen optional match filters after 15–20 seconds and provide an honest no-match state.
- **FR-14:** Intro invite is available only when the target is currently online; no offline queue (Option A).

### Chat and privacy
- **FR-20:** Relay UTF-8 text only; initial max length 500 Unicode code points, with a separate encoded-byte cap.
- **FR-21:** Reject delivery when the peer is offline; never queue a normal chat message.
- **FR-22:** Keep a client display cache in `sessionStorage`, max 2-hour expiry, and clear room state on `Next`, explicit disconnect, block, report or close event. Tab close normally clears session storage; browser restore can vary.
- **FR-23:** Do not persist normal message body to Supabase, any other database, durable file, backup, application log, trace, analytics, or service worker cache.
- **FR-24:** Show users a plain-language notice: reported selected evidence is sent to Telegram, a third-party service, and the app cannot guarantee Telegram-side retention/deletion.
- **FR-25:** Provide `👍❤️😂` reactions, same-room Reply, and preset-only game quick-chat; no arbitrary game-control text.

### Safety and admin
- **FR-30:** Offer one-tap report and block; report requires a reason and lets reporter choose relevant message(s).
- **FR-31:** Validate server-signed envelope fields before a report is forwarded to Telegram. HMAC is not a truth guarantee.
- **FR-32:** Telegram payload is bounded and excludes raw IP, email/phone, auth/session token and unrelated conversation by default.
- **FR-33:** Report goes to a private, restricted Telegram destination. If Bot API delivery is not confirmed, UI must not claim success.
- **FR-34:** Admin app supports ban/unban by opaque pseudonymous target ID, sponsor slot configuration, and allowlisted safe settings. No report-text table in Supabase.
- **FR-35:** Admin app requires MFA, admin allowlist/RBAC, short sessions, CSRF protections, and audit of privileged actions.
- **FR-36:** Ban checks occur during session/match admission. Device/browser reset may reset an anonymous pseudonym; do not secretly fingerprint users.

### Games and growth
- **FR-40:** Chess moves, clocks and game completion are server-authoritative.
- **FR-41:** Ludo uses 4 tokens per player; server generates dice and validates moves. Exact standard rule variant must be approved before implementation.
- **FR-42:** Both games remain gated independently until their rules tests pass.
- **FR-43:** `/play/<code>` friend link is v1.1 fast-follow, not a launch blocker. `/q/<code>` remains undecided.

### Operations
- **FR-50:** Configure `MAX_ONLINE_USERS` / room admission cap from measured load and platform limits, not assumptions.
- **FR-51:** At cap, reject new sessions gracefully with retry guidance; do not claim queue position unless a bounded real queue exists.
- **FR-52:** Expose privacy-safe metrics only (counts/latency/resource); never message body or auth token.

## 8. Data and retention rules

| Data | Location | Retention/behavior |
| --- | --- | --- |
| Normal chat text | In transit; recipient/sender tab `sessionStorage` | Not in database/logs. Client expiry max 2h; tab close normally clears; room close triggers wipe when event reaches the tab. Screenshots/manual copies remain possible. |
| Report evidence | Private Telegram admin inbox | Third-party storage. App cannot guarantee retention/deletion. Admin manual deletion procedure and privacy disclosure required. |
| Bans | Supabase | Persistent until expiry/revocation or approved deletion policy; opaque pseudonymous ID and reason code only. |
| Friendships | Supabase | Persistent mutual consent relation; no chat transcript. Device/browser reset may lose identity. |
| Sponsor/config | Supabase | Persistent allowlisted fields; ads disabled by default. No secret values. |
| Presence / queue / room / game state | Go process RAM | Ephemeral; lost on restart/deploy. |
| Admin audit | Supabase | Privileged action metadata only; no report text or chat body. |

## 9. Privacy, safety and disclosure requirements

- Privacy notice must describe transient relay processing and Telegram report forwarding as a third-party exception.
- Never say “all data is deleted everywhere” after a room closes; recipient can be offline, save a screenshot, restore a browser session, or copy text.
- Telegram Bot API is not assumed to support the app’s preferred retention window. Manual removal after review is an operational requirement, not a verified automated TTL.
- Admin report destination must be private, with named admins, strong account security and minimal access.
- Moderation capacity must match launch traffic. If review is unavailable, pause/limit matching rather than imply 24/7 review.
- Include report abuse/rate-limits and escalation instructions; no automatic permanent ban from one report without policy/review.

## 10. Success measures

Set baselines after the staging pilot. Use privacy-safe metrics only.
- Start-to-match time and match success rate by broad hub/region.
- Chat connection success, relay latency and unexpected disconnect rate.
- Percentage of users who reach a game/friend action (aggregate only).
- Report delivery confirmation rate and time to first admin review.
- Ban appeal/overturn rate and abuse incidence (do not create public user scores).
- CPU/RAM, WebSocket count, error rates and admission rejection rate.
- Supabase storage/egress and Telegram delivery failures.

No fixed concurrency promise until tested on Belmo with the actual build and current plan limits.

## 11. Launch gates

- [ ] Brand/domain/trademark/handles checked; hubs and text templates approved.
- [ ] Belmo WebSocket support, CPU/RAM, bandwidth, always-on and Terms verified in dashboard/docs.
- [ ] Supabase plan and connection pooler verified; private schema and service-role exposure reviewed.
- [ ] `sessionStorage` close/reload/restore behavior tested on target browsers.
- [ ] Telegram Bot API private destination tested; bot token in runtime secret; failure case tested.
- [ ] Privacy notice states report evidence goes to Telegram and no app-controlled TTL is promised.
- [ ] Admin MFA/RBAC/audit and ban/unban flow tested.
- [ ] Chess and Ludo rule suite passes; game features independently flaggable.
- [ ] Capacity cap established from load test with resource headroom.
- [ ] Moderator owner, manual Telegram deletion process, appeal route and incident contact assigned.

## 12. Open owner decisions

1. Confirm final domain and legal clearance for `VibeKotha`.
2. Finalize 3–4 hubs and card fields.
3. Choose PWA UI framework (Preact recommended in current plan).
4. Approve exact Ludo rulebook (4 tokens per player already selected; other rules open).
5. Decide whether `/q/<code>` is v1.1 or out of scope.
6. Name the report reviewer/response owner and manual Telegram cleanup cadence.
7. Approve anonymous identity reset limitations for friendship and bans.
8. Verify Belmo/Supabase current plan details.
