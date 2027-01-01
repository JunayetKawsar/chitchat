package admin

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Get("/stats", h.handleStats)
		r.Post("/bans", h.handleBanUser)
	})
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	if h.db == nil {
		http.Error(w, `{"error":"database not configured"}`, http.StatusInternalServerError)
		return
	}

	var cardCount int
	_ = h.db.QueryRow(r.Context(), "SELECT count(*) FROM public.intro_cards").Scan(&cardCount)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"intro_cards": cardCount,
		"active_rooms": 0, // In-memory hub count can be injected if needed
	})
}

func (h *Handler) handleBanUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FingerprintHash string `json:"fingerprint_hash"`
		Reason          string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FingerprintHash == "" {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if h.db != nil {
		_, _ = h.db.Exec(r.Context(), 
			"INSERT INTO app_private.banned_users (fingerprint_hash, reason) VALUES ($1, $2) ON CONFLICT (fingerprint_hash) DO NOTHING",
			req.FingerprintHash, req.Reason,
		)
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"banned"}`))
}
