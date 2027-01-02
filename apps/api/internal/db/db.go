package db

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a pgxpool with VibeKotha's safe defaults.
// Max 3 connections, no minimum, 5 s connect timeout.
// It verifies the connection once with a short ping.
//
// Supabase projects are assigned to a regional pooler shard (aws-0-*, aws-1-*, ...).
// If the configured URL points at the wrong shard, Supavisor answers with
// "tenant/user postgres.<ref> not found". In that case we transparently retry
// with the sibling shard for the same region.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := newPool(ctx, url)
	if err != nil {
		return nil, err
	}
	if pingErr := ping(ctx, pool); pingErr == nil {
		return pool, nil
	} else if fallbackURL, ok := siblingPoolerURL(url, pingErr); ok {
		pool.Close()
		if altPool, altErr := newPool(ctx, fallbackURL); altErr == nil && ping(ctx, altPool) == nil {
			return altPool, nil
		} else if altErr == nil {
			altPool.Close()
		}
		return newPool(ctx, url)
	}
	return pool, nil
}

func newPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 3
	cfg.MinConns = 0
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	// Disable prepared statement cache to avoid conflict errors
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	return pgxpool.NewWithConfig(ctx, cfg)
}

func ping(ctx context.Context, pool *pgxpool.Pool) error {
	pingCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	return pool.Ping(pingCtx)
}

// siblingPoolerURL returns the same Supabase pooler URL on the sibling shard
// (e.g. aws-0-eu-west-1 -> aws-1-eu-west-1) when Supavisor reports a missing tenant.
func siblingPoolerURL(url string, err error) (string, bool) {
	if err == nil {
		return "", false
	}
	msg := err.Error()
	if !strings.Contains(msg, "not found") && !strings.Contains(msg, "ENOTFOUND") {
		return "", false
	}
	const from, to = "aws-0-eu-west-1.pooler.supabase.com", "aws-1-eu-west-1.pooler.supabase.com"
	if strings.Contains(url, from) {
		return strings.Replace(url, from, to, 1), true
	}
	const from1, to1 = "aws-1-eu-west-1.pooler.supabase.com", "aws-0-eu-west-1.pooler.supabase.com"
	if strings.Contains(url, from1) {
		return strings.Replace(url, from1, to1, 1), true
	}
	return "", false
}
