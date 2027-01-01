package server

import (
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vibekotha/api/internal/admin"
	"github.com/vibekotha/api/internal/auth"
	"github.com/vibekotha/api/internal/cards"
	"github.com/vibekotha/api/internal/config"
	"github.com/vibekotha/api/internal/reports"
	"github.com/vibekotha/api/internal/ws"
)

//go:embed index.html
var indexHTML []byte

// Server is the HTTP server for the VibeKotha API.
type Server struct {
	cfg    *config.Config
	pool   *pgxpool.Pool
	router *chi.Mux
}

// New creates a configured Server. pool may be nil; /readyz returns 503 in that case.
func New(cfg *config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{cfg: cfg, pool: pool}
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware(cfg.AllowedOrigins))

	r.Get("/healthz", s.handleHealthz)
	r.Get("/readyz", s.handleReadyz)
	r.Get("/api/v1/debug-db", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if s.pool == nil {
			_, _ = w.Write([]byte(`{"status":"error","detail":"pool is nil (database not configured)"}`))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.pool.Ping(ctx); err != nil {
			errJSON, _ := json.Marshal(map[string]string{"status": "error", "detail": err.Error()})
			_, _ = w.Write(errJSON)
			return
		}
		_, _ = w.Write([]byte(`{"status":"ok","message":"database connection successful"}`))
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	r.Post("/api/v1/session", auth.NewSessionHandler([]byte(cfg.CookieSigningKey)))

	cardsRepo := cards.NewRepository(pool)
	cardsHandler := cards.NewHandler(cardsRepo)
	cardsHandler.RegisterRoutes(r)

	wsHub := ws.NewHub()
	go wsHub.Run()
	r.Get("/ws/v1", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWsWithOrigins(wsHub, cfg.AllowedOrigins, w, r)
	})

	adminHandler := admin.NewHandler(pool)
	adminHandler.RegisterRoutes(r)

	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	telegramChatID := os.Getenv("TELEGRAM_CHAT_ID")
	reporter := reports.NewReporter(telegramToken, telegramChatID)

	r.Post("/api/v1/report", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Reason  string `json:"reason"`
			Details string `json:"details"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
			return
		}
		if err := reporter.SendReport(req.Reason, req.Details); err != nil {
			log.Printf("failed to send telegram report: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"received"}`))
	})
	s.router = r
	return s
}

// Handler returns the http.Handler for use in tests.
func (s *Server) Handler() http.Handler { return s.router }

// ListenAndServe starts the HTTP listener on the configured port.
// It returns when ctx is cancelled or the listener fails.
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

func corsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool)
	allowAll := false
	for _, o := range allowedOrigins {
		if o == "*" {
			allowAll = true
		}
		if o != "" {
			allowed[o] = true
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (allowAll || allowed[origin]) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
