package storage

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/mrngls/mini-go-slash/internal/testdb"
)

func TestPostgresOpen(t *testing.T) {
	t.Parallel()
	dsn := testdb.SetupTestDatabase(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	db, err := OpenPostgres(ctx, dsn)
	if err != nil {
		t.Fatalf("OpenPostgres() error = %v, want nil", err)
	}
	if db == nil {
		t.Fatal("OpenPostgres() = nil, want a database pool")
	}
	closeTestPool(t, db)

	var got int
	if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Errorf("SELECT 1 = %d, want 1", got)
	}
}

func TestPostgresSchemaIsolation(t *testing.T) {
	for _, want := range []int{1, 2} {
		t.Run(fmt.Sprint(want), func(t *testing.T) {
			t.Parallel()
			dsn := testdb.SetupTestDatabase(t)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			db, err := sql.Open("pgx", dsn)
			if err != nil {
				t.Fatal(err)
			}
			closeTestPool(t, db)

			if _, err := db.ExecContext(ctx, "CREATE TABLE links (value INTEGER NOT NULL)"); err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(ctx, "INSERT INTO links VALUES ($1)", want); err != nil {
				t.Fatal(err)
			}

			// A second pool must also select this schema from the DSN.
			reader, err := sql.Open("pgx", dsn)
			if err != nil {
				t.Fatal(err)
			}
			closeTestPool(t, reader)

			var got, count int
			if err := reader.QueryRowContext(ctx, "SELECT min(value), count(*) FROM links").Scan(&got, &count); err != nil {
				t.Fatal(err)
			}
			if got != want || count != 1 {
				t.Errorf("links = (value %d, count %d), want (value %d, count 1)", got, count, want)
			}
		})
	}
}

func closeTestPool(t *testing.T, db *sql.DB) {
	t.Helper()
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Close() error = %v, want nil", err)
		}
	})
}
