package cards

import (
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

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
	// Compatibility/display fields for the PWA UI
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

func (r *Repository) List(ctx context.Context, community string, limit int) ([]Card, error) {
	if r.db == nil {
		return nil, ErrNoDB
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var (
		rows interface {
			Next() bool
			Scan(dest ...any) error
			Err() error
			Close()
		}
		err error
	)

	if community != "" && community != "all" {
		rows, err = r.db.Query(ctx, 
			`SELECT id::text, anon_id, community, COALESCE(template, '{}'::jsonb), COALESCE(note, ''), COALESCE(ready_game, ''), created_at, expires_at
			 FROM public.cards
			 WHERE expires_at > now() AND community = $1
			 ORDER BY created_at DESC
			 LIMIT $2`,
			community, limit,
		)
	} else {
		rows, err = r.db.Query(ctx, 
			`SELECT id::text, anon_id, community, COALESCE(template, '{}'::jsonb), COALESCE(note, ''), COALESCE(ready_game, ''), created_at, expires_at
			 FROM public.cards
			 WHERE expires_at > now()
			 ORDER BY created_at DESC
			 LIMIT $1`,
			limit,
		)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Card
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.AnonID, &c.Community, &c.Template, &c.Note, &c.ReadyGame, &c.CreatedAt, &c.ExpiresAt); err != nil {
			log.Printf("Scan error: %v", err)
			return nil, err
		}
		r.decorate(&c)
		result = append(result, c)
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

	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	var c Card
	err := r.db.QueryRow(ctx,
		`INSERT INTO public.cards (anon_id, community, template, note, ready_game, expires_at)
		 VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)
		 RETURNING id::text, anon_id, community, COALESCE(template, '{}'::jsonb), COALESCE(note, ''), COALESCE(ready_game, ''), created_at, expires_at`,
		anonID, community, tmpl, note, strings.TrimSpace(in.ReadyGame), expiresAt,
	).Scan(&c.ID, &c.AnonID, &c.Community, &c.Template, &c.Note, &c.ReadyGame, &c.CreatedAt, &c.ExpiresAt)
	if err != nil {
		return nil, err
	}
	r.decorate(&c)
	return &c, nil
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
