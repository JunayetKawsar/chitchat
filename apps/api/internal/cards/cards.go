package cards

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Card struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Category  string    `json:"category"`
	Likes     int       `json:"likes"`
	CreatedAt time.Time `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, category string, limit int) ([]Card, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var rows interface{
		Next() bool
		Scan(dest ...any) error
		Err() error
		Close()
	}
	var err error

	if category != "" && category != "all" {
		rows, err = r.db.Query(ctx, 
			"SELECT id, title, content, category, likes, created_at FROM public.intro_cards WHERE category = $1 ORDER BY created_at DESC LIMIT $2",
			category, limit,
		)
	} else {
		rows, err = r.db.Query(ctx, 
			"SELECT id, title, content, category, likes, created_at FROM public.intro_cards ORDER BY created_at DESC LIMIT $1",
			limit,
		)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		var c Card
		if err := rows.Scan(&c.ID, &c.Title, &c.Content, &c.Category, &c.Likes, &c.CreatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func (r *Repository) Create(ctx context.Context, title, content, category string) (*Card, error) {
	if title == "" || content == "" {
		return nil, errors.New("title and content are required")
	}
	if category == "" {
		category = "general"
	}

	var c Card
	err := r.db.QueryRow(ctx,
		"INSERT INTO public.intro_cards (title, content, category) VALUES ($1, $2, $3) RETURNING id, title, content, category, likes, created_at",
		title, content, category,
	).Scan(&c.ID, &c.Title, &c.Content, &c.Category, &c.Likes, &c.CreatedAt)

	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Like(ctx context.Context, id string) (int, error) {
	var likes int
	err := r.db.QueryRow(ctx,
		"UPDATE public.intro_cards SET likes = likes + 1 WHERE id = $1 RETURNING likes",
		id,
	).Scan(&likes)
	if err != nil {
		return 0, err
	}
	return likes, nil
}
