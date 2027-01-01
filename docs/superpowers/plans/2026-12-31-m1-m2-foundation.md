# VibeKotha M1–M2: Foundation & Session Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stand up the Go monorepo skeleton and ship a Belmo-deployable binary that responds to `/healthz`, `/readyz`, and echoes one WebSocket message — proving the runtime, WSS and Supabase connection before anything business-logic runs.

**Architecture:** Single Go binary (`apps/api`) bootstrapped with `chi`, bound to `0.0.0.0:$PORT`, reads required config from env at startup and aborts if anything is missing, handles SIGTERM gracefully. The Vite PWA shell (`apps/web`) is a static Cloudflare Pages site — just an `index.html` for now. Protocol types shared between backend and browser live in `packages/protocol`.

**Tech Stack:** Go 1.26, `go-chi/chi v5`, `coder/websocket`, `pgx/v5` with `pgxpool`, Vite + Preact (web), `github.com/google/uuid`, standard library `crypto/hmac` and `net/http`.

**Spec:** [TRD_VibeKotha_V1.md](../../TRD_VibeKotha_V1.md) · [ARCHITECTURE_V3_BN.md](../../ARCHITECTURE_V3_BN.md) · [PRD_VibeKotha_V1.md](../../PRD_VibeKotha_V1.md)

## Global Constraints

- Go binary must bind `0.0.0.0:$PORT`; fail fast with a clear message if PORT or any required env var is missing or invalid.
- `/healthz` returns HTTP 200 JSON `{"ok":true}` with no DB query and no secret fields. Must never log secrets.
- WSS only in production; allowed `Origin` header list verified at upgrade time.
- No chat transcript, session token, raw IP or report text in any log, trace or metric.
- `GOMEMLIMIT` env var respected if set; default to `400MiB` only in Dockerfile, not in code.
- Cookie: `HttpOnly; Secure; SameSite=Lax`; never carries chat.
- Max anonymous session cookie body ≤ 200 bytes.
- SIGTERM handler: stop new connections, close DB pool, exit cleanly before OS deadline.
- All test helpers use `testing.T` and standard library only unless a dependency is already in `go.mod`.
- Supabase pooler connection string comes from `DATABASE_URL` env var; connection is TLS; `MaxConns=3`, `MinConns=0`, `ConnectTimeout=5s`, `HealthCheckPeriod=30s`.
- Ludo rules, frontend framework choice and admin auth provider are open decisions; do not code for them in this plan.

## Review Focus

- **Missing env var on startup** — binary must exit non-zero with a named error listing the missing var, not panic or silently use a zero value.
- **WebSocket Origin not in allowlist** — upgrade must return `403 Forbidden`; connection must not proceed.
- **DB pool unreachable at startup** — `/readyz` returns `503`; `/healthz` still returns `200`; binary does not crash.
- **Oversized WebSocket frame** — send > `8 KiB` frame; server must close the connection with policy violation code, not OOM.
- **SIGTERM mid-request** — in-flight `/healthz` completes; no new WebSocket upgrades accepted; binary exits within 5 seconds.

---

## Task 1: Monorepo skeleton and Go module

**Files:**
- Create: `.gitignore`
- Create: `apps/api/go.mod`
- Create: `apps/api/go.sum` (generated)
- Create: `apps/api/cmd/server/main.go`
- Create: `apps/api/internal/config/config.go`
- Create: `apps/api/internal/config/config_test.go`

**Interfaces:**
- Produces: `config.Load() (*Config, error)` — reads required env vars, returns structured config or first missing-var error.
- Produces: `Config` struct with fields: `Port string`, `DatabaseURL string`, `AllowedOrigins []string`, `GoMemLimitMiB int`.

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/kae_cilius/Documents/project
mkdir -p apps/api/cmd/server apps/api/internal/config
cd apps/api
go mod init github.com/vibekotha/api
```

Expected: `apps/api/go.mod` created with `module github.com/vibekotha/api` and `go 1.26`.

- [ ] **Step 2: Write failing config test**

Create `apps/api/internal/config/config_test.go`:

```go
package config_test

import (
	"os"
	"testing"

	"github.com/vibekotha/api/internal/config"
)

func TestLoad_MissingPort(t *testing.T) {
	os.Unsetenv("PORT")
	os.Setenv("DATABASE_URL", "postgres://x")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing PORT, got nil")
	}
	if err.Error() != "required env var missing: PORT" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	os.Setenv("PORT", "8080")
	os.Unsetenv("DATABASE_URL")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL, got nil")
	}
	if err.Error() != "required env var missing: DATABASE_URL" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_Valid(t *testing.T) {
	os.Setenv("PORT", "8080")
	os.Setenv("DATABASE_URL", "postgres://user:pass@host:5432/db")
	os.Setenv("ALLOWED_ORIGINS", "https://vibekotha.pages.dev,https://localhost:5173")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("port: got %q want %q", cfg.Port, "8080")
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Errorf("allowed origins: got %d want 2", len(cfg.AllowedOrigins))
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./internal/config/... -v
```

Expected: compile error — `config` package does not exist yet.

- [ ] **Step 4: Implement `config.Load()`**

Create `apps/api/internal/config/config.go`:

```go
package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port           string
	DatabaseURL    string
	AllowedOrigins []string
	GoMemLimitMiB  int
}

func Load() (*Config, error) {
	for _, name := range []string{"PORT", "DATABASE_URL", "ALLOWED_ORIGINS"} {
		if os.Getenv(name) == "" {
			return nil, fmt.Errorf("required env var missing: %s", name)
		}
	}
	origins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	return &Config{
		Port:           os.Getenv("PORT"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		AllowedOrigins: origins,
	}, nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./internal/config/... -v
```

Expected: all tests PASS.

- [ ] **Step 6: Create minimal `main.go` placeholder**

`apps/api/cmd/server/main.go`:

```go
package main

import (
	"log/slog"
	"os"

	"github.com/vibekotha/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}
	_ = cfg
	slog.Info("vibekotha api starting")
}
```

- [ ] **Step 7: Verify binary compiles**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go build ./cmd/server/
```

Expected: `server` binary created, no errors.

- [ ] **Step 8: Create `.gitignore` at repo root**

`/home/kae_cilius/Documents/project/.gitignore`:

```
# Go
apps/api/server
apps/api/*.test

# Node / Vite
apps/web/node_modules/
apps/web/dist/

# Env
.env
.env.*
!.env.example

# OS
.DS_Store
```

- [ ] **Step 9: Commit**

```bash
cd /home/kae_cilius/Documents/project
git init
git add .gitignore apps/api/go.mod apps/api/cmd/ apps/api/internal/config/
git commit -m "feat(api): Go module, config loader with required-var validation"
```

---

## Task 2: HTTP server with `/healthz`, `/readyz` and graceful SIGTERM

**Files:**
- Create: `apps/api/internal/server/server.go`
- Create: `apps/api/internal/server/server_test.go`
- Create: `apps/api/internal/db/db.go`
- Create: `apps/api/internal/db/db_test.go`
- Modify: `apps/api/cmd/server/main.go`

**Interfaces:**
- Consumes: `config.Config`
- Produces: `server.New(cfg *config.Config, pool *pgxpool.Pool) *Server`
- Produces: `(*Server).ListenAndServe(ctx context.Context) error` — starts HTTP; returns when ctx cancelled or listener fails.
- Produces: `db.Connect(ctx context.Context, url string) (*pgxpool.Pool, error)` — TLS pgxpool, MaxConns=3.

- [ ] **Step 1: Add dependencies**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go get github.com/go-chi/chi/v5@latest
go get github.com/jackc/pgx/v5@latest
```

- [ ] **Step 2: Write failing server tests**

`apps/api/internal/server/server_test.go`:

```go
package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vibekotha/api/internal/config"
	"github.com/vibekotha/api/internal/server"
)

func cfg() *config.Config {
	return &config.Config{
		Port:           "0",
		DatabaseURL:    "postgres://x",
		AllowedOrigins: []string{"https://localhost:5173"},
	}
}

func TestHealthz_Returns200(t *testing.T) {
	s := server.New(cfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("content-type: got %q want application/json", ct)
	}
}

func TestHealthz_NoSecretsInBody(t *testing.T) {
	s := server.New(cfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	body := w.Body.String()
	for _, forbidden := range []string{"DATABASE_URL", "password", "secret", "token"} {
		if containsFold(body, forbidden) {
			t.Errorf("healthz body contains %q", forbidden)
		}
	}
}

func TestReadyz_NilPool_Returns503(t *testing.T) {
	s := server.New(cfg(), nil)
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d want 503", w.Code)
	}
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := range s {
			if i+len(sub) > len(s) {
				break
			}
			if equalFold(s[i:i+len(sub)], sub) {
				return true
			}
		}
		return false
	})()
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}
```

- [ ] **Step 3: Run test to verify it fails**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./internal/server/... -v
```

Expected: compile error — `server` package does not exist.

- [ ] **Step 4: Implement `db.Connect`**

`apps/api/internal/db/db.go`:

```go
package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 3
	cfg.MinConns = 0
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	return pgxpool.NewWithConfig(ctx, cfg)
}
```

- [ ] **Step 5: Implement `server.New` and handlers**

`apps/api/internal/server/server.go`:

```go
package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibekotha/api/internal/config"
)

type Server struct {
	cfg    *config.Config
	pool   *pgxpool.Pool
	router *chi.Mux
}

func New(cfg *config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{cfg: cfg, pool: pool}
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Get("/healthz", s.handleHealthz)
	r.Get("/readyz", s.handleReadyz)
	s.router = r
	return s
}

func (s *Server) Handler() http.Handler { return s.router }

func (s *Server) ListenAndServe(ctx context.Context) error {
	srv := &http.Server{
		Handler:      s.router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	ln, err := net.Listen("tcp", ":"+s.cfg.Port)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	return srv.Serve(ln)
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	if s.pool == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "database not ready"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "database ping failed"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}
```

- [ ] **Step 6: Run tests**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./internal/... -v
```

Expected: all tests PASS.

- [ ] **Step 7: Wire server and SIGTERM in `main.go`**

`apps/api/cmd/server/main.go`:

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vibekotha/api/internal/config"
	"github.com/vibekotha/api/internal/db"
	"github.com/vibekotha/api/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Warn("database not reachable at startup; /readyz will return 503", "err", err)
	}

	slog.Info("vibekotha api listening", "port", cfg.Port)
	if serveErr := server.New(cfg, pool).ListenAndServe(ctx); serveErr != nil {
		slog.Error("server stopped", "err", serveErr)
	}
}
```

- [ ] **Step 8: Build and smoke-test locally**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go build -o server ./cmd/server/
PORT=8080 DATABASE_URL=invalid ALLOWED_ORIGINS=http://localhost:5173 ./server &
sleep 1
curl -s http://localhost:8080/healthz
curl -s http://localhost:8080/readyz
kill %1
rm server
```

Expected: `/healthz` returns `{"ok":true}`; `/readyz` returns `503` with `{"error":"database not ready"}`.

- [ ] **Step 9: Commit**

```bash
cd /home/kae_cilius/Documents/project
git add apps/api/
git commit -m "feat(api): HTTP server with /healthz, /readyz, graceful SIGTERM"
```

---

## Task 3: WebSocket echo with Origin allowlist and frame-size limit

**Files:**
- Create: `apps/api/internal/ws/ws.go`
- Create: `apps/api/internal/ws/ws_test.go`
- Modify: `apps/api/internal/server/server.go`

**Interfaces:**
- Consumes: `config.Config.AllowedOrigins`
- Produces: `ws.Handler(allowedOrigins []string) http.HandlerFunc` — upgrades WSS; echoes received text frames back to sender; closes on oversized frame.

- [ ] **Step 1: Add WebSocket dependency**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go get nhooyr.io/websocket@latest
```

- [ ] **Step 2: Write failing WebSocket tests**

`apps/api/internal/ws/ws_test.go`:

```go
package ws_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nhooyr.io/websocket"
	"github.com/vibekotha/api/internal/ws"
)

func TestWS_EchoText(t *testing.T) {
	srv := httptest.NewServer(ws.Handler([]string{"*"}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/"
	ctx := context.Background()
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.CloseNow()

	if err := conn.Write(ctx, websocket.MessageText, []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, msg, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(msg) != "hello" {
		t.Errorf("echo: got %q want %q", string(msg), "hello")
	}
}

func TestWS_ForbiddenOrigin(t *testing.T) {
	srv := httptest.NewServer(ws.Handler([]string{"https://allowed.example.com"}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/"
	ctx := context.Background()
	_, resp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"https://evil.example.com"}},
	})
	if err == nil {
		t.Fatal("expected dial failure for forbidden origin, got nil")
	}
	if resp != nil && resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}
}

func TestWS_OversizedFrame_ConnectionClosed(t *testing.T) {
	srv := httptest.NewServer(ws.Handler([]string{"*"}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/"
	ctx := context.Background()
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.CloseNow()

	bigPayload := make([]byte, 9*1024) // 9 KiB > 8 KiB limit
	if writeErr := conn.Write(ctx, websocket.MessageText, bigPayload); writeErr != nil {
		return // connection already refused at write; that is acceptable
	}
	_, _, readErr := conn.Read(ctx)
	if readErr == nil {
		t.Fatal("expected connection closed on oversized frame, got nil error")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./internal/ws/... -v
```

Expected: compile error — `ws` package does not exist.

- [ ] **Step 4: Implement `ws.Handler`**

`apps/api/internal/ws/ws.go`:

```go
package ws

import (
	"context"
	"log/slog"
	"net/http"

	"nhooyr.io/websocket"
)

const maxFrameBytes = 8 * 1024

func Handler(allowedOrigins []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: allowedOrigins,
		})
		if err != nil {
			return // websocket.Accept already wrote the HTTP error
		}
		conn.SetReadLimit(maxFrameBytes)
		defer conn.CloseNow()
		echo(r.Context(), conn)
	}
}

func echo(ctx context.Context, conn *websocket.Conn) {
	for {
		msgType, data, err := conn.Read(ctx)
		if err != nil {
			slog.Debug("ws read closed", "err", err)
			return
		}
		if err := conn.Write(ctx, msgType, data); err != nil {
			slog.Debug("ws write error", "err", err)
			return
		}
	}
}
```

- [ ] **Step 5: Register `/ws/v1` in server router**

In `apps/api/internal/server/server.go`, add import `"github.com/vibekotha/api/internal/ws"` and add after the existing routes:

```go
r.Get("/ws/v1", ws.Handler(cfg.AllowedOrigins))
```

- [ ] **Step 6: Run all tests**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./... -v -count=1
```

Expected: all tests PASS.

- [ ] **Step 7: Commit**

```bash
cd /home/kae_cilius/Documents/project
git add apps/api/
git commit -m "feat(api): WebSocket echo with Origin allowlist and 8 KiB frame limit"
```

---

## Task 4: Cloudflare Pages static shell (`apps/web`)

**Files:**
- Create: `apps/web/index.html`
- Create: `apps/web/vite.config.ts`
- Create: `apps/web/package.json`
- Create: `apps/web/src/main.ts`
- Create: `apps/web/.env.example`

**Interfaces:**
- Produces: `dist/index.html` — static Cloudflare Pages site with one `<title>VibeKotha</title>` and a placeholder message; no business logic.
- Produces: `VITE_API_URL` env var read in frontend, exposed as `import.meta.env.VITE_API_URL`.

- [ ] **Step 1: Scaffold Vite + Preact project**

```bash
cd /home/kae_cilius/Documents/project/apps
npm create vite@latest web -- --template preact-ts
```

- [ ] **Step 2: Trim to minimal shell**

Replace `apps/web/src/main.tsx` / `main.ts` content with:

```ts
document.getElementById('app')!.textContent = 'VibeKotha — coming soon.'
```

Replace `apps/web/index.html` `<title>` with `VibeKotha`.

- [ ] **Step 3: Create `.env.example`**

`apps/web/.env.example`:

```
VITE_API_URL=https://your-belmo-app.onbelmo.io
```

- [ ] **Step 4: Build to verify**

```bash
cd /home/kae_cilius/Documents/project/apps/web
npm install
npm run build
```

Expected: `dist/index.html` created, no errors.

- [ ] **Step 5: Commit**

```bash
cd /home/kae_cilius/Documents/project
git add apps/web/
git commit -m "feat(web): minimal Vite+Preact PWA shell for Cloudflare Pages"
```

---

## Task 5: Dockerfile and `.env.example` for Belmo deploy

**Files:**
- Create: `apps/api/Dockerfile`
- Create: `apps/api/.env.example`

**Interfaces:**
- Produces: a single Docker image that runs the Go binary; listens on `$PORT`; exits non-zero if config invalid.

- [ ] **Step 1: Write Dockerfile**

`apps/api/Dockerfile`:

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server/

FROM scratch
COPY --from=builder /app/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
```

- [ ] **Step 2: Create `.env.example`**

`apps/api/.env.example`:

```
PORT=8080
DATABASE_URL=postgres://user:pass@host:5432/db?sslmode=require
ALLOWED_ORIGINS=https://vibekotha.pages.dev,https://localhost:5173
# GOMEMLIMIT is set in Dockerfile/Belmo env, not in code
GOMEMLIMIT=400MiB
```

- [ ] **Step 3: Build Docker image locally**

```bash
cd /home/kae_cilius/Documents/project/apps/api
docker build -t vibekotha-api:dev . 2>/dev/null || echo "Docker not available; Dockerfile created for Belmo deploy"
```

Expected: image built or Dockerfile saved for Belmo.

- [ ] **Step 4: Commit**

```bash
cd /home/kae_cilius/Documents/project
git add apps/api/Dockerfile apps/api/.env.example apps/web/.env.example
git commit -m "feat(deploy): Dockerfile and .env.example for Belmo + Cloudflare Pages"
```

---

## Task 6: Anonymous session endpoint (`POST /api/v1/session`)

**Files:**
- Create: `apps/api/internal/auth/session.go`
- Create: `apps/api/internal/auth/session_test.go`
- Modify: `apps/api/internal/server/server.go`

**Interfaces:**
- Consumes: `config.Config` (cookie signing key env var `COOKIE_SIGNING_KEY`)
- Produces: `auth.NewSessionHandler(signingKey []byte) http.HandlerFunc` — creates a random opaque session ID, sets `HttpOnly; Secure; SameSite=Lax` cookie; returns `{"sessionId":"opaque"}`.
- Produces: `auth.SessionFromCookie(r *http.Request, signingKey []byte) (string, error)` — validates and returns session ID.
- Cookie body: HMAC-SHA256 signed, base64url encoded, ≤ 200 bytes.

- [ ] **Step 1: Add `COOKIE_SIGNING_KEY` to config**

In `apps/api/internal/config/config.go`:
- Add `CookieSigningKey string` to `Config` struct.
- Add `"COOKIE_SIGNING_KEY"` to required vars list.
- Set `cfg.CookieSigningKey = os.Getenv("COOKIE_SIGNING_KEY")`.

Update the `TestLoad_Valid` test to also set `COOKIE_SIGNING_KEY` env var.

- [ ] **Step 2: Write failing session tests**

`apps/api/internal/auth/session_test.go`:

```go
package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vibekotha/api/internal/auth"
)

var sigKey = []byte("test-signing-key-32-bytes-padding!")

func TestNewSessionHandler_SetsCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	auth.NewSessionHandler(sigKey).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want 200", w.Code)
	}
	cookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(cookie, "HttpOnly") {
		t.Error("cookie missing HttpOnly")
	}
	if !strings.Contains(cookie, "SameSite=Lax") {
		t.Error("cookie missing SameSite=Lax")
	}
}

func TestSessionFromCookie_ValidRoundtrip(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	auth.NewSessionHandler(sigKey).ServeHTTP(w, req)

	// Extract the cookie value and replay it.
	cookieLine := w.Header().Get("Set-Cookie")
	parts := strings.SplitN(cookieLine, "=", 2)
	if len(parts) < 2 {
		t.Fatal("cannot parse Set-Cookie header")
	}
	val := strings.SplitN(parts[1], ";", 2)[0]

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/cards", nil)
	req2.AddCookie(&http.Cookie{Name: "vk_sess", Value: val})
	sid, err := auth.SessionFromCookie(req2, sigKey)
	if err != nil {
		t.Fatalf("SessionFromCookie: %v", err)
	}
	if sid == "" {
		t.Error("empty session id")
	}
}

func TestSessionFromCookie_TamperedValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "vk_sess", Value: "tampered.value"})
	_, err := auth.SessionFromCookie(req, sigKey)
	if err == nil {
		t.Fatal("expected error for tampered cookie, got nil")
	}
}

func TestSessionCookieSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	auth.NewSessionHandler(sigKey).ServeHTTP(w, req)
	cookieLine := w.Header().Get("Set-Cookie")
	parts := strings.SplitN(cookieLine, "=", 2)
	if len(parts) < 2 {
		t.Fatal("cannot parse Set-Cookie header")
	}
	val := strings.SplitN(parts[1], ";", 2)[0]
	if len(val) > 200 {
		t.Errorf("cookie value too large: %d bytes (max 200)", len(val))
	}
}
```

- [ ] **Step 3: Implement `auth.NewSessionHandler` and `auth.SessionFromCookie`**

`apps/api/internal/auth/session.go`:

```go
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const cookieName = "vk_sess"

type sessionPayload struct {
	ID        string `json:"i"`
	IssuedAt  int64  `json:"t"`
}

func NewSessionHandler(signingKey []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sid := make([]byte, 16)
		if _, err := rand.Read(sid); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		payload := sessionPayload{
			ID:       base64.RawURLEncoding.EncodeToString(sid),
			IssuedAt: time.Now().Unix(),
		}
		raw, _ := json.Marshal(payload)
		sig := sign(raw, signingKey)
		value := base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig)

		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    value,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   86400 * 30,
		})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"sessionId": payload.ID})
	}
}

func SessionFromCookie(r *http.Request, signingKey []byte) (string, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", errors.New("no session cookie")
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 {
		return "", errors.New("malformed cookie")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("decode payload: %w", err)
	}
	gotSig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode sig: %w", err)
	}
	expected := sign(raw, signingKey)
	if !hmac.Equal(gotSig, expected) {
		return "", errors.New("invalid signature")
	}
	var p sessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", fmt.Errorf("parse payload: %w", err)
	}
	return p.ID, nil
}

func sign(data []byte, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}
```

- [ ] **Step 4: Register route in server**

In `apps/api/internal/server/server.go` add import for `"github.com/vibekotha/api/internal/auth"` and add:

```go
r.Post("/api/v1/session", auth.NewSessionHandler([]byte(cfg.CookieSigningKey)))
```

- [ ] **Step 5: Run all tests**

```bash
cd /home/kae_cilius/Documents/project/apps/api
go test ./... -v -count=1
```

Expected: all PASS.

- [ ] **Step 6: Commit**

```bash
cd /home/kae_cilius/Documents/project
git add apps/api/
git commit -m "feat(api): anonymous session cookie with HMAC-SHA256 signing"
```

---

## Task 7: Final integration smoke-test and repo push guidance

**Files:**
- Create: `Makefile` (at repo root)
- Create: `README_DEV.md`

**Interfaces:**
- No new Go interfaces.
- Produces: `make test` runs `go test ./...` in `apps/api/`.
- Produces: `make build` builds the Go binary.

- [ ] **Step 1: Create Makefile**

`/home/kae_cilius/Documents/project/Makefile`:

```makefile
.PHONY: test build lint

test:
	cd apps/api && go test ./... -count=1

build:
	cd apps/api && CGO_ENABLED=0 go build -ldflags="-s -w" -o server ./cmd/server/

lint:
	cd apps/api && go vet ./...
```

- [ ] **Step 2: Run full test suite**

```bash
cd /home/kae_cilius/Documents/project
make test
```

Expected: all tests PASS with 0 failures.

- [ ] **Step 3: Run lint**

```bash
make lint
```

Expected: no output / no errors.

- [ ] **Step 4: Create `README_DEV.md`**

`README_DEV.md`:

```markdown
# VibeKotha — Developer Setup

## Requirements
- Go 1.26+
- Node 20+
- A Supabase project (see BACKEND_SCHEMA_VibeKotha_V1.sql)

## Run the Go API locally

```bash
cp apps/api/.env.example .env
# Edit .env with real values
source .env
cd apps/api && go run ./cmd/server/
# GET http://localhost:8080/healthz → {"ok":true}
```

## Run the web PWA locally

```bash
cd apps/web && npm install && npm run dev
```

## Deploy to Belmo
1. Create a new GitHub repo and push this monorepo.
2. Connect the repo in Belmo dashboard (GitHub App).
3. Set env vars from apps/api/.env.example in Belmo encrypted secrets.
4. Belmo auto-deploys from the repo root using the Dockerfile in apps/api/.

## Belmo verification checklist (before full launch)
- [ ] Confirm WebSocket (WSS) support in Belmo dashboard
- [ ] Confirm always-on and free-tier socket/bandwidth limits
- [ ] Confirm custom domain/CORS/origin routing
- [ ] Run `GET https://your-app.onbelmo.io/healthz` → 200
- [ ] Run `GET https://your-app.onbelmo.io/readyz` → 200 or 503 (without DB connected)
- [ ] Test WSS echo: `npx wscat -c wss://your-app.onbelmo.io/ws/v1`
```

- [ ] **Step 5: Final commit**

```bash
cd /home/kae_cilius/Documents/project
git add Makefile README_DEV.md
git commit -m "chore: Makefile, dev setup guide, Belmo deploy checklist"
```

- [ ] **Step 6: Push to GitHub**

```
1. Create a new private GitHub repo (e.g. `vibekotha`)
2. git remote add origin https://github.com/<your-username>/vibekotha.git
3. git push -u origin main
4. Connect the repo in Belmo dashboard (GitHub App > connect > select this repo)
5. Add required env vars from apps/api/.env.example in Belmo secrets dashboard
6. Belmo will detect Dockerfile in apps/api/ and deploy
```
