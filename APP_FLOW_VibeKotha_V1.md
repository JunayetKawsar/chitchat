# VibeKotha — App Flow & Screen Behavior v1.0

> **Status:** Draft · **Date:** 31 December 2026  
> **Related:** [PRD](./PRD_VibeKotha_V1.md) · [TRD](./TRD_VibeKotha_V1.md) · [Backend schema](./BACKEND_SCHEMA_VibeKotha_V1.sql)

## 1. Navigation model

### Public/user app
- **Home** — `Start Instant Chat`, `Browse Vibes`, language, safety/privacy links.
- **Browse** — 3–4 launch hubs, online intro cards, empty state.
- **Match** — optional region/vibe, waiting state, matched chat.
- **Friends** — mutual-consent friends; chat button only when both online.
- **My Card** — Code Name, avatar, tags, active card create/edit/delete.
- **Chat/Game room** — chat, chess/ludo, report, block, next, disconnect.

### Admin app
Separate protected route/surface (e.g. `/admin`) with MFA/allowlist. It is not a public tab.
- **Overview** — backend health, active resource metrics (aggregate only), Telegram delivery status counts.
- **Bans** — create/revoke/expire ban by pseudonymous ID, reason code, optional expiry.
- **Sponsors** — create/edit/schedule/enable/disable direct sponsor slots.
- **Settings** — allowlisted safe feature flags/limits; no secret values.
- **Audit** — who changed a ban/sponsor/setting and when; no report text.

Report evidence itself is reviewed in the private Telegram admin inbox. Admin app should not mirror evidence into Supabase.

## 2. Entry and consent flow

```mermaid
flowchart TD
    A["Open VibeKotha"] --> B["Choose Bangla or English"]
    B --> C["Read short 18+ and safety notice"]
    C --> D{"Confirm 18+ and accept terms?"}
    D -->|"No"| E["Do not enter; show exit/help"]
    D -->|"Yes"| F["Create anonymous session"]
    F --> G["Home: Start Chat or Browse Vibes"]
```

### Rules
- Gate is self-attestation, not verified age; wording must not imply stronger assurance.
- Session creation rate-limited; Turnstile can be invoked based on risk/traffic.
- First-party cookie stores only signed opaque session token; chat text is never in cookie.
- Keep `Privacy`, `Safety`, `Terms`, `Report/Appeal` links accessible before and during use.

## 3. Instant random match and chat

```mermaid
flowchart TD
    A["Tap Start Instant Chat"] --> B["Optional: region, language, vibe"]
    B --> C["Join bounded in-memory queue"]
    C --> D{"Partner found?"}
    D -->|"No, 15–20s"| E["Offer wider match / keep waiting / cancel"]
    E --> C
    D -->|"Yes"| F["Server atomically creates room"]
    F --> G["Chat room opens"]
    G --> H{"Peer online and room active?"}
    H -->|"Yes"| I["Relay text; keep display copy in sessionStorage"]
    H -->|"No"| J["Reject send; no offline queue"]
    I --> K{"Continue, game, friend, report, block, or next?"}
    K -->|"Continue"| G
    K -->|"Chess/Ludo"| L["Server-authoritative game"]
    L --> G
    K -->|"Become Friends"| M["Mutual offer + accept; persist friendship only"]
    M --> G
    K -->|"Next / Disconnect / Block"| N["Close room and wipe current tab cache"]
    K -->|"Report"| O["Select reason + relevant message evidence"]
    O --> P["Send report to private Telegram inbox"]
    P --> Q{"Telegram confirms?"}
    Q -->|"Yes"| R["Show report ID and confirmation"]
    Q -->|"No/timeout"| S["Show not confirmed; allow same-session retry"]
    R --> N
```

### Chat screen behavior
- Header: Code Name/avatar, online state, optional `Become Friends` action.
- Message list: plain text only, server-issued timestamp/expiry, `Reply` and allowlisted reactions.
- Composer: byte and character limit; disabled if peer offline or room closed.
- Actions: `Play Chess`, `Play Ludo`, `Report`, `Block`, `Next`, `Disconnect` with clear confirmation for destructive close if needed.
- `sessionStorage` holds the current tab’s transcript cache; max 2h. Tab close normally clears it; browser restore can vary. Close events trigger immediate wipe for connected tabs. Never promise remote deletion from an offline browser or prevention of screenshots/copying.

## 4. Browse community cards (Option A)

```mermaid
flowchart TD
    A["Tap Browse Vibes"] --> B["Choose hub or All"]
    B --> C["Load paginated cards"]
    C --> D{"Card owner is live?"}
    D -->|"No"| E["Hide/disable card; no request queue"]
    D -->|"Yes"| F["Open card details"]
    F --> G["Send intro / game invite"]
    G --> H["Recipient receives live request"]
    H --> I{"Accept while both online?"}
    I -->|"Yes"| J["Create private room"]
    I -->|"Decline/timeout/offline"| K["Clear request; no stored offline message"]
```

- Only allowlisted card fields are rendered.
- `Active Now` derives from current foreground WebSocket lease; do not expose exact last-seen timestamp.
- The server must not retain requests for offline targets. In-memory request event has a short live timeout only.

## 5. Friend flow

```mermaid
flowchart TD
    A["In active room, user A taps Become Friends"] --> B["Send friend.offer"]
    B --> C{"User B accepts?"}
    C -->|"No/timeout"| D["No relationship created"]
    C -->|"Yes"| E["Persist normalized friendship pair"]
    E --> F["Both see friend in Friends list"]
    F --> G{"Both are online?"}
    G -->|"Yes"| H["Start new ephemeral chat room"]
    G -->|"No"| I["Chat action disabled; no offline queue"]
    H --> J["Unfriend or block removes/hides relationship"]
```

Friendship persists; messages do not. Browser identity reset may lose the link to a persistent friend record. Product must disclose this before MVP launch.

## 6. Game flow

```mermaid
flowchart TD
    A["In chat, select Chess or Ludo"] --> B{"Peer agrees and room is active?"}
    B -->|"No"| C["Stay in chat"]
    B -->|"Yes"| D["Server initializes game state"]
    D --> E["Client sends move intent only"]
    E --> F{"Move legal on server?"}
    F -->|"No"| G["Reject; send authoritative state"]
    F -->|"Yes"| H["Update state/clock/dice and broadcast"]
    G --> E
    H --> I{"Finished, timeout, disconnect, or resign?"}
    I -->|"No"| E
    I -->|"Yes"| J["Close game; discard RAM state; return to chat or end room"]
```

- Chess: server validates legal moves, turn, clock and result.
- Ludo: 4 tokens/player selected; freeze exact rules before implementation. Server generates dice and validates movement.
- Quick chat is preset-only. No betting or paid entry.

## 7. Report → Telegram → ban flow

```mermaid
flowchart TD
    A["Reporter selects reason and message(s)"] --> B["Go validates session, room and HMAC signature"]
    B --> C{"Valid and within rate/size limits?"}
    C -->|"No"| D["Reject; explain report cannot be confirmed"]
    C -->|"Yes"| E["Go sends bounded payload to Telegram Bot API"]
    E --> F{"Telegram API success?"}
    F -->|"No/timeout"| G["Do not claim delivered; same-session retry"]
    F -->|"Yes"| H["Private Telegram inbox gets report ID/evidence"]
    H --> I["Admin reviews in Telegram"]
    I --> J["Admin opens protected admin app"]
    J --> K["Create/revoke ban by pseudonymous target ID"]
    K --> L["Supabase stores ban + admin audit; no report text"]
```

### Report failure and data boundaries
- The Go service must not persist selected report evidence as fallback.
- If Telegram delivery times out after Telegram may have accepted the message, a retry may duplicate it; use a short-lived in-RAM idempotency key and display a cautious “delivery status unknown” state.
- No raw IP, login token, cookie, phone/email or unrelated transcript in report payload by default.
- Telegram retention/deletion is not controlled or guaranteed by VibeKotha. The owner needs a private admin destination and manual cleanup practice.

## 8. Admin app flow

```mermaid
flowchart TD
    A["Open /admin"] --> B["Authenticate admin + MFA"]
    B --> C{"Allowlisted active admin?"}
    C -->|"No"| D["Deny and audit security event"]
    C -->|"Yes"| E["Admin dashboard"]
    E --> F["Ban/unban pseudonymous target"]
    E --> G["Manage sponsor slots"]
    E --> H["Edit safe app settings"]
    F --> I["Server validates role + confirms target + writes Supabase and audit"]
    G --> J["Validate safe content/HTTPS URL + save and audit"]
    H --> K["Allowlist key/value + save and audit"]
```

### Admin security
- No public admin signup; account allowlist and MFA required.
- Server-side role check on every request; frontend hiding a button is not authorization.
- All ban/config writes audited. No secrets view/edit; rotate secrets in provider dashboard.
- Telegram bot is outbound-only in MVP; messages/commands in Telegram cannot invoke admin actions.

## 9. App states and error copy

| State/code | User-facing behavior |
| --- | --- |
| `MATCH_WAITING` | Show wait state, cancel, or widen filters; no fake queue position |
| `NO_MATCH` | Honest empty state and try-again option |
| `RECIPIENT_OFFLINE` | “তিনি এখন অফলাইনে আছেন; অনলাইনে এলে আবার চেষ্টা করুন।” No queued message |
| `SERVER_BUSY` | “এখন বেশি চাপ—কিছুক্ষণ পরে আবার চেষ্টা করুন।” Backoff with jitter |
| `SESSION_EXPIRED` | Re-establish anonymous session; current room is not restored |
| `REPORT_DELIVERY_FAILED` | “রিপোর্ট পাঠানো নিশ্চিত হয়নি। আবার চেষ্টা করুন।” |
| `ROOM_CLOSED` | Clear room cache and return to home/friends; explain chat history is not restored |
| `TURNSTILE_REQUIRED/FAILED` | Complete challenge or retry; do not reveal internal risk scoring |
| `ADMIN_FORBIDDEN` | Deny action; do not reveal other admin/user data |

## 10. Accessibility and responsive behavior

- Mobile-first, large touch controls, keyboard focus order, visible focus, semantic labels, screen-reader status for match/game changes.
- Do not rely on green/red alone for online/offline or errors.
- Respect reduced motion, safe-area insets and mobile virtual keyboard behavior.
- Test Bangla glyph rendering and line wrapping at 320 px widths.

## 11. Open flow decisions

1. Final community templates and tags.
2. Whether a room ends on report or stays open after report (recommend close room after report to protect reporter).
3. Final admin identity provider/MFA and the list of trusted admins.
4. Ludo exact movement/capture/safe-square rules.
5. `/q/<code>` inclusion after MVP.
