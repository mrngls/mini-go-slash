package links

import (
	"errors"
	"sync"
	"testing"
)

func TestMemoryStoreConcurrentInsert(t *testing.T) {
	store := NewMemoryStore()
	const workers = 8
	const destination = "https://go.dev/doc/"

	var wg sync.WaitGroup
	var results [workers]error

	wg.Add(workers)

	for i := range results {
		go func(index int) {
			defer wg.Done()

			results[index] = store.Insert("docs", destination)

			got, err := store.Find("docs")
			if err != nil || got != destination {
				t.Errorf("Find() = (%q, %v), want (%q, nil)",
					got, err, destination)
			}
		}(i)
	}

	wg.Wait()

	successes := 0

	for _, err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrAliasAlreadyUsed):
		default:
			t.Errorf("Unexpected error: %v", err)
		}
	}

	if successes != 1 {
		t.Errorf("Successful inserts = %d, want 1", successes)
	}
}

func TestMemoryStoreUpdateExisting(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Insert(alias, "https://go.dev/"); err != nil {
		t.Fatalf("Insert(%q) = %v, want nil", alias, err)
	}

	want := "https://go.dev/doc/"

	if err := store.Update(alias, want); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := store.Find(alias)
	if err != nil {
		t.Fatalf("Find(%q) error = %v, want nil", alias, err)
	}

	if got != want {
		t.Errorf("Find(%q) = %q, want %q", alias, got, want)
	}
}

func TestMemoryStoreUpdateMissingAlias(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"
	dest := "https://go.dev/doc/"

	if err := store.Update(alias, dest); !errors.Is(err, ErrLinkNotFound) {
		t.Errorf("Update(%q, %q) = %v, want ErrLinkNotFound", alias, dest, err)
	}
}

func TestMemoryStoreDeleteExisting(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Insert(alias, "https://go.dev/"); err != nil {
		t.Fatalf("Insert(%q) = %v, want nil", alias, err)
	}

	want := "https://go.dev/doc/"

	if err := store.Delete(alias); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	_, err := store.Find(alias)
	if !errors.Is(err, ErrLinkNotFound) {
		t.Errorf("Find(%q) error = %v, want ErrLinkNotFound", alias, err)
	}
}

func TestMemoryStoreDeleteMissing(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Delete(alias); !errors.Is(err, ErrLinkNotFound) {
		t.Errorf("Delete(%q) = %v, want ErrLinkNotFound", alias, err)
	}
}
