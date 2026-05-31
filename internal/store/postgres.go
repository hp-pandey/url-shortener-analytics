package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type URL struct {
	ID        int64     `json:"id"`
	ShortCode string    `json:"short_code"`
	LongURL   string    `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Clicks    int64     `json:"clicks"`
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS urls (
			id         BIGSERIAL PRIMARY KEY,
			short_code VARCHAR(12) NOT NULL UNIQUE,
			long_url   TEXT        NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			expires_at TIMESTAMPTZ,
			clicks     BIGINT      NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);
	`)
	return err
}

func (s *PostgresStore) Save(ctx context.Context, code, longURL string, expiresAt *time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO urls (short_code, long_url, expires_at) VALUES ($1, $2, $3)`,
		code, longURL, expiresAt,
	)
	return err
}

func (s *PostgresStore) FindByCode(ctx context.Context, code string) (*URL, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, short_code, long_url, created_at, expires_at, clicks FROM urls WHERE short_code = $1`,
		code,
	)
	u := &URL{}
	if err := row.Scan(&u.ID, &u.ShortCode, &u.LongURL, &u.CreatedAt, &u.ExpiresAt, &u.Clicks); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (s *PostgresStore) IncrementClicks(ctx context.Context, code string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE urls SET clicks = clicks + 1 WHERE short_code = $1`, code,
	)
	return err
}

func (s *PostgresStore) Stats(ctx context.Context, code string) (*URL, error) {
	return s.FindByCode(ctx, code)
}
