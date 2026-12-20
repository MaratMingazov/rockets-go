package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Database (pool) or Transaction
type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Store struct {
	db DBTX // either Pool or Transaction
}

func New(db DBTX) *Store {
	return &Store{db: db}
}
