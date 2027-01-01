package cards

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/v1/cards", h.handleListCards)
	r.Post("/api/v1/cards", h.handleCreateCard)
	r.Post("/api/v1/cards/{id}/like", h.handleLikeCard)
}

func (h *Handler) handleListCards(w http.ResponseWriter, r *http.Request) {
	community := r.URL.Query().Get("community")
	if community == "" {
		community = r.URL.Query().Get("category")
	}
	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	list, err := h.repo.List(r.Context(), community, limit)
	if err != nil {
		if errors.Is(err, ErrNoDB) {
			http.Error(w, `{"error":"database not configured"}`, http.StatusServiceUnavailable)
			return
		}
		http.Error(w, `{"error":"failed to fetch cards"}`, http.StatusInternalServerError)
		return
	}

	if list == nil {
		list = []Card{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (h *Handler) handleCreateCard(w http.ResponseWriter, r *http.Request) {
	var req CreateInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	card, err := h.repo.Create(r.Context(), req)
	if err != nil {
		if errors.Is(err, ErrNoDB) {
			http.Error(w, `{"error":"database not configured"}`, http.StatusServiceUnavailable)
			return
		}
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(card)
}

func (h *Handler) handleLikeCard(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":"missing card id"}`, http.StatusBadRequest)
		return
	}

	likes, err := h.repo.Like(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNoDB) {
			http.Error(w, `{"error":"database not configured"}`, http.StatusServiceUnavailable)
			return
		}
		http.Error(w, `{"error":"card not found or failed to like"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "likes": likes})
}
