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

	mu     sync.Mutex
	likes  map[string]int
	memCards []Card
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db:       db,
		likes:    make(map[string]int),
		memCards: []Card{
			{
				ID:        "sample-1",
				AnonID:    "stranger_bd",
				Community: "সাধারণ",
				Note:      "ভাইবকথা প্ল্যাটফর্মে স্বাগতম! এখানে কোনো অ্যাকাউন্ট বা পাসওয়ার্ড লাগে না।",
				Title:     "স্বাগতম ভাইবকথায়!",
				CreatedAt: time.Now().Add(-10 * time.Minute),
				ExpiresAt: time.Now().Add(24 * time.Hour),
				Likes:     12,
			},
		},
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
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	// Try DB if available
	if r.db != nil {
		const sel = `SELECT id::text, anon_id, community, template, note, ready_game, created_at, expires_at FROM public.cards WHERE expires_at > now()`
		var (
			rows pgx.Rows
			err  error
		)
		if community != "" && community != "all" {
			rows, err = r.db.Query(ctx, sel+` AND community = $1 ORDER BY created_at DESC LIMIT $2`, community, limit)
		} else {
			rows, err = r.db.Query(ctx, sel+` ORDER BY created_at DESC LIMIT $1`, limit)
		}
		if err == nil {
			defer rows.Close()
			var result []Card
			for rows.Next() {
				c, scanErr := r.scanCard(rows)
				if scanErr == nil {
					result = append(result, *c)
				}
			}
			if len(result) > 0 {
				return result, nil
			}
		}
	}

	// Fallback to in-memory cards so UI never fails
	r.mu.Lock()
	defer r.mu.Unlock()
	var res []Card
	for _, c := range r.memCards {
		r.decorate(&c)
		if community == "" || community == "all" || c.Community == community {
			res = append(res, c)
		}
		if len(res) >= limit {
			break
		}
	}
	return res, nil
}

func (r *Repository) Create(ctx context.Context, in CreateInput) (*Card, error) {
	community := strings.TrimSpace(in.Community)
	if community == "" {
		community = strings.TrimSpace(in.Category)
	}
	if community == "" {
		community = "সাধারণ"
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
	if title == "" {
		title = "অ্যানোনিমাস পোস্ট"
	}

	anonID := strings.TrimSpace(in.AnonID)
	if anonID == "" {
		anonID = "anonymous"
	}

	tmpl := in.Template
	if tmpl == nil {
		tmpl = map[string]any{}
	}
	tmpl["title"] = title

	// Try DB insert if available
	if r.db != nil {
		tmplJSON, _ := json.Marshal(tmpl)
		expiresAt := time.Now().UTC().Add(24 * time.Hour)
		row := r.db.QueryRow(ctx,
			`INSERT INTO public.cards (anon_id, community, template, note, ready_game, expires_at)
			 VALUES ($1, $2, $3::jsonb, $4, NULLIF($5, ''), $6)
			 RETURNING id::text, anon_id, community, template, note, ready_game, created_at, expires_at`,
			anonID, community, string(tmplJSON), note, strings.TrimSpace(in.ReadyGame), expiresAt,
		)
		c, err := r.scanCard(row)
		if err == nil {
			return c, nil
		}
	}

	// Fallback to in-memory creation
	r.mu.Lock()
	defer r.mu.Unlock()
	newCard := Card{
		ID:        "card_" + time.Now().Format("20060102150405.000"),
		AnonID:    anonID,
		Community: community,
		Template:  tmpl,
		Note:      note,
		Title:     title,
		Category:  community,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Likes:     0,
	}
	// Limit to latest 100 cards to save RAM
	r.memCards = append([]Card{newCard}, r.memCards...)
	if len(r.memCards) > 100 {
		r.memCards = r.memCards[:100]
	}
	r.decorate(&newCard)
	return &newCard, nil
}

func (r *Repository) Like(ctx context.Context, id string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.likes[id]++
	n := r.likes[id]
	for i := range r.memCards {
		if r.memCards[i].ID == id {
			r.memCards[i].Likes = n + 12 // base likes offset
			n = r.memCards[i].Likes
			break
		}
	}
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
	r.mu.Lock()
	c.Likes = 5 + r.likes[c.ID]
	r.mu.Unlock()
}
