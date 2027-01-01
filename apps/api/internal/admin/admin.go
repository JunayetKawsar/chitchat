package admin

import (
	"encoding/json"
	"net/http"
	"time"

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
		http.Error(w, `{"error":"database not configured"}`, http.StatusServiceUnavailable)
		return
	}

	var cardCount, sessionCount int
	_ = h.db.QueryRow(r.Context(), "SELECT count(*) FROM public.cards WHERE expires_at > now()").Scan(&cardCount)
	_ = h.db.QueryRow(r.Context(), "SELECT count(*) FROM public.sessions").Scan(&sessionCount)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"active_cards":  cardCount,
		"sessions":      sessionCount,
		"active_rooms":  0,
	})
}

func (h *Handler) handleBanUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AnonID          string `json:"anon_id"`
		FingerprintHash string `json:"fingerprint_hash"`
		Reason          string `json:"reason"`
		BanHours        int    `json:"ban_hours"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	target := req.AnonID
	if target == "" {
		target = req.FingerprintHash
	}
	if target == "" {
		http.Error(w, `{"error":"anon_id is required"}`, http.StatusBadRequest)
		return
	}

	reason := req.Reason
	if reason == "" {
		reason = "policy_violation"
	}

	if h.db == nil {
		http.Error(w, `{"error":"database not configured"}`, http.StatusServiceUnavailable)
		return
	}

	var bannedUntil *time.Time
	if req.BanHours > 0 {
		t := time.Now().UTC().Add(time.Duration(req.BanHours) * time.Hour)
		bannedUntil = &t
	}

	_, err := h.db.Exec(r.Context(),
		`UPDATE public.sessions
		 SET is_banned = true, banned_until = $2, ban_reason_code = $3, ban_created_at = now()
		 WHERE anon_id = $1`,
		target, bannedUntil, reason,
	)
	if err != nil {
		http.Error(w, `{"error":"failed to update ban state"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"banned"}`))
}
