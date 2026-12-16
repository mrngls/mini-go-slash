package config

import (
	"errors"
	"os"
)

type StoreKind string

var ErrMissingCredentilas = errors.New("missing credentials")
var ErrInvalidStoreKind = errors.New("invalid store kind")

const (
	StoreMemory   StoreKind = "memory"
	StorePostgres StoreKind = "postgres"
)

type Config struct {
	Store       StoreKind
	Addr        string
	DatabaseURL string
}

func Load() (Config, error) {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	store := StoreKind(os.Getenv("APP_STORE"))
	if store == "" {
		store = StorePostgres
	}
	url := os.Getenv("DATABASE_URL")

	switch store {
	case StorePostgres, StoreMemory:
		if store == StorePostgres && url == "" {
			return Config{}, ErrMissingCredentilas
		}
		return Config{
			Store:       store,
			Addr:        addr,
			DatabaseURL: url,
		}, nil
	default:
		return Config{}, ErrInvalidStoreKind
	}

}
