// Package testdb provides isolated PostgreSQL schemas for tests.
package testdb

import (
	"context"
	"crypto/rand"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Share one container per test process. Ryuk removes it when the process exits.
var startPostgres = sync.OnceValues(func() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithPassword(rand.Text()),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", err
	}
	return container.ConnectionString(ctx, "sslmode=disable")
})

// SetupTestDatabase creates a fresh schema and returns a DSN scoped to it.
func SetupTestDatabase(t testing.TB) string {
	t.Helper()

	dsn, err := startPostgres()
	if err != nil {
		t.Fatalf("start PostgreSQL with Testcontainers: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	schema := "test_" + strings.ToLower(rand.Text())
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	return dsn + "&search_path=" + schema
}
