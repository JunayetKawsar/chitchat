package cards

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNoDB = errors.New("database not configured")

type Card struct {
	ID        string         `json:"id"`
	AnonID    string         `json:"anon_id,omitempty"`
	Community string         `json:"community"`
	Template  map[string]any `json:"template"`
	Note      string         `json:"note"`
	ReadyGame string         `json:"ready_game,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	ExpiresAt time.Time      `json:"expires_at"`
	// UI-facing convenience fields
	Title    string `json:"title,omitempty"`
	Content  string `json:"content,omitempty"`
	Category string `json:"category,omitempty"`
	Likes    int    `json:"likes"`
}

type CreateInput struct {
	AnonID    string         `json:"anon_id"`
	Community string         `json:"community"`
	Category  string         `json:"category"`
	Template  map[string]any `json:"template"`
	Note      string         `json:"note"`
	Content   string         `json:"content"`
	Title     string         `json:"title"`
	ReadyGame string         `json:"ready_game"`
}

type Repository struct {
	db *pgxpool.Pool

	likeMu sync.Mutex
	likes  map[string]int
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db:    db,
		likes: make(map[string]int),
	}
}

// scanCard scans one row using pgx.Row to avoid type mismatch with template jsonb.
func (r *Repository) scanCard(row pgx.Row) (*Card, error) {
	var (
		c           Card
		templateVal any
		readyGame   *string
		noteVal     *string
	)
	if err := row.Scan(&c.ID, &c.AnonID, &c.Community, &templateVal, &noteVal, &readyGame, &c.CreatedAt, &c.ExpiresAt); err != nil {
		return nil, err
	}
	if noteVal != nil {
		c.Note = *noteVal
	}
	if readyGame != nil {
		c.ReadyGame = *readyGame
	}
	// Handle jsonb template field safely whether it comes as string, []byte, or map
	c.Template = map[string]any{}
	if templateVal != nil {
		switch v := templateVal.(type) {
		case []byte:
			_ = json.Unmarshal(v, &c.Template)
		case string:
			_ = json.Unmarshal([]byte(v), &c.Template)
		case map[string]any:
			c.Template = v
		}
	}
	r.decorate(&c)
	return &c, nil
}

func (r *Repository) List(ctx context.Context, community string, limit int) ([]Card, error) {
	if r.db == nil {
		return nil, ErrNoDB
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var (
		rows pgx.Rows
		err  error
	)

	const sel = `SELECT id::text, anon_id, community, template, note, ready_game, created_at, expires_at FROM public.cards WHERE expires_at > now()`

	if community != "" && community != "all" {
		rows, err = r.db.Query(ctx, sel+` AND community = $1 ORDER BY created_at DESC LIMIT $2`, community, limit)
	} else {
		rows, err = r.db.Query(ctx, sel+` ORDER BY created_at DESC LIMIT $1`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Card
	for rows.Next() {
		c, scanErr := r.scanCard(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, *c)
	}
	if result == nil {
		result = []Card{}
	}
	return result, rows.Err()
}

func (r *Repository) Create(ctx context.Context, in CreateInput) (*Card, error) {
	if r.db == nil {
		return nil, ErrNoDB
	}

	community := strings.TrimSpace(in.Community)
	if community == "" {
		community = strings.TrimSpace(in.Category)
	}
	if community == "" {
		community = "general"
	}

	note := strings.TrimSpace(in.Note)
	if note == "" {
		note = strings.TrimSpace(in.Content)
	}
	title := strings.TrimSpace(in.Title)
	if note == "" && title == "" {
		return nil, errors.New("note or content is required")
	}
	if note == "" {
		note = title
	}

	anonID := strings.TrimSpace(in.AnonID)
	if anonID == "" {
		anonID = "anonymous"
	}

	tmpl := in.Template
	if tmpl == nil {
		tmpl = map[string]any{}
	}
	if title != "" {
		if _, exists := tmpl["title"]; !exists {
			tmpl["title"] = title
		}
	}

	tmplJSON, err := json.Marshal(tmpl)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	row := r.db.QueryRow(ctx,
		`INSERT INTO public.cards (anon_id, community, template, note, ready_game, expires_at)
		 VALUES ($1, $2, $3::jsonb, $4, NULLIF($5, ''), $6)
		 RETURNING id::text, anon_id, community, template, note, ready_game, created_at, expires_at`,
		anonID, community, string(tmplJSON), note, strings.TrimSpace(in.ReadyGame), expiresAt,
	)
	c, err := r.scanCard(row)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) Like(ctx context.Context, id string) (int, error) {
	if r.db == nil {
		return 0, ErrNoDB
	}
	r.likeMu.Lock()
	r.likes[id]++
	n := r.likes[id]
	r.likeMu.Unlock()
	return n, nil
}

func (r *Repository) decorate(c *Card) {
	if c.Template != nil {
		if t, ok := c.Template["title"].(string); ok && t != "" {
			c.Title = t
		}
	}
	if c.Title == "" {
		c.Title = c.Community
	}
	c.Content = c.Note
	c.Category = c.Community
	r.likeMu.Lock()
	c.Likes = r.likes[c.ID]
	r.likeMu.Unlock()
}
