package config

import (
	"errors"
	"testing"
)

func TestLoadMemoryDefaults(t *testing.T) {
	t.Setenv("APP_STORE", "memory")
	t.Setenv("APP_ADDR", "")
	t.Setenv("DATABASE_URL", "")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	want := Config{
		Store: StoreMemory,
		Addr:  "127.0.0.1:8080",
	}

	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadPostgresStorage(t *testing.T) {
	t.Setenv("APP_STORE", "")
	t.Setenv("APP_ADDR", "")
	t.Setenv("DATABASE_URL", "https://test-db.url")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	want := Config{
		Store:       StorePostgres,
		Addr:        "127.0.0.1:8080",
		DatabaseURL: "https://test-db.url",
	}

	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadPostgresMissingCreds(t *testing.T) {
	t.Setenv("APP_STORE", "postgres")
	t.Setenv("APP_ADDR", "")
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if !errors.Is(err, ErrMissingCredentilas) {
		t.Fatalf("Load() error = %v, want ErrMissingCredentilas", err)
	}
}

func TestLoadInvalidStorage(t *testing.T) {
	t.Setenv("APP_STORE", "invalid")
	t.Setenv("APP_ADDR", "")
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if !errors.Is(err, ErrInvalidStoreKind) {
		t.Fatalf("Load() error = %v, want ErrInvalidStoreKind", err)
	}
}
