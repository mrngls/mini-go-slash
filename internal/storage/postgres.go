package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var ErrPostgresInit = errors.New("db init error")

func OpenPostgres(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPostgresInit, err)
	}
	if err := db.PingContext(ctx); err != nil {
		if err := db.Close(); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrPostgresInit, err)
		}
		return nil, fmt.Errorf("%w: %w", ErrPostgresInit, err)
	}
	return db, nil
}
