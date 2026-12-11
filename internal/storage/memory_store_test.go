package storage

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/mrngls/mini-go-slash/internal/links"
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

			results[index] = store.Insert(t.Context(), "docs", destination)

			got, err := store.Find(t.Context(), "docs")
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
		case errors.Is(err, links.ErrAliasAlreadyUsed):
		default:
			t.Errorf("Unexpected error: %v", err)
		}
	}

	if successes != 1 {
		t.Errorf("Successful inserts = %d, want 1", successes)
	}
}

func TestMemoryStoreConcurrentCRUD(t *testing.T) {
	store := NewMemoryStore()
	const workers = 8
	const initial = "https://go.dev/"
	const updated = "https://go.dev/doc/"

	for i := 0; i < workers; i++ {
		alias := fmt.Sprintf("link-%d", i)
		if err := store.Insert(t.Context(), alias, initial); err != nil {
			t.Fatalf("Insert(%q) = %v, want nil", alias, err)
		}
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wg.Done()
			<-start

			alias := fmt.Sprintf("link-%d", index)
			if err := store.Update(t.Context(), alias, updated); err != nil {
				t.Errorf("Update(%q) = %v, want nil", alias, err)
				return
			}

			got, err := store.Find(t.Context(), alias)
			if err != nil || got != updated {
				t.Errorf("Find(%q) = (%q, %v), want (%q, nil)", alias, got, err, updated)
			}

			items, err := store.List(t.Context())
			want := links.Link{Alias: alias, Destination: updated}
			if err != nil || !slices.Contains(items, want) {
				t.Errorf("List() = (%v, %v), want slice containing %v and nil", items, err, want)
			}

			if err := store.Delete(t.Context(), alias); err != nil {
				t.Errorf("Delete(%q) = %v, want nil", alias, err)
			}
		}(i)
	}

	close(start)
	wg.Wait()

	got, err := store.List(t.Context())
	if err != nil || len(got) != 0 {
		t.Errorf("List() = (%v, %v), want empty slice and nil", got, err)
	}
}

func TestMemoryStoreUpdateExisting(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Insert(t.Context(), alias, "https://go.dev/"); err != nil {
		t.Fatalf("Insert(%q) = %v, want nil", alias, err)
	}

	want := "https://go.dev/doc/"

	if err := store.Update(t.Context(), alias, want); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := store.Find(t.Context(), alias)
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

	if err := store.Update(t.Context(), alias, dest); !errors.Is(err, links.ErrLinkNotFound) {
		t.Errorf("Update(%q, %q) = %v, want ErrLinkNotFound", alias, dest, err)
	}
}

func TestMemoryStoreDeleteExisting(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Insert(t.Context(), alias, "https://go.dev/"); err != nil {
		t.Fatalf("Insert(%q) = %v, want nil", alias, err)
	}

	want := "https://go.dev/doc/"

	if err := store.Delete(t.Context(), alias); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	_, err := store.Find(t.Context(), alias)
	if !errors.Is(err, links.ErrLinkNotFound) {
		t.Errorf("Find(%q) error = %v, want ErrLinkNotFound", alias, err)
	}
}

func TestMemoryStoreDeleteMissing(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"

	if err := store.Delete(t.Context(), alias); !errors.Is(err, links.ErrLinkNotFound) {
		t.Errorf("Delete(%q) = %v, want ErrLinkNotFound", alias, err)
	}
}

func TestMemoryStoreListEmpty(t *testing.T) {
	store := NewMemoryStore()
	slice, err := store.List(t.Context())

	if err != nil {
		t.Fatalf("List()= %v, want nil", err)
	}
	var emptySlice []links.Link
	if !slices.Equal(slice, emptySlice) {
		t.Errorf("List() on empty should give empty slice, got %q", slice)
	}
}

func TestMemoryStoreListExisting(t *testing.T) {
	store := NewMemoryStore()

	aliasFirstAlpha := "a"
	dest1 := "https://example.com/"
	aliasSecondAlpha := "b"
	dest2 := "https://example.com/"
	aliasThirdAlpha := "c"
	dest3 := "https://example.com/"
	if err := store.Insert(t.Context(), aliasFirstAlpha, dest1); err != nil {
		t.Fatalf("Insert() = %v, want nil", err)
	}
	if err := store.Insert(t.Context(), aliasThirdAlpha, dest3); err != nil {
		t.Fatalf("Insert() = %v, want nil", err)
	}
	if err := store.Insert(t.Context(), aliasSecondAlpha, dest3); err != nil {
		t.Fatalf("Insert() = %v, want nil", err)
	}

	slice, err := store.List(t.Context())

	if err != nil {
		t.Fatalf("List()= %v, want nil", err)
	}
	want := []links.Link{{Alias: aliasFirstAlpha, Destination: dest1}, {Alias: aliasSecondAlpha, Destination: dest2}, {Alias: aliasThirdAlpha, Destination: dest3}}
	if !slices.Equal(slice, want) {
		t.Errorf("List() on empty should give empty slice, got %q", slice)
	}
}

func TestMemoryStoreChangingSlice(t *testing.T) {
	store := NewMemoryStore()
	alias := "docs"
	dest := "https://go.dev/doc/"

	if err := store.Insert(t.Context(), alias, dest); err != nil {
		t.Fatalf("Insert() = %v, want nil", err)
	}

	slice, err := store.List(t.Context())
	if err != nil {
		t.Fatalf("List()= %v, want nil", err)
	}
	slice[0] = links.Link{Alias: "wrongAlias", Destination: dest}
	newSlice, _ := store.List(t.Context())
	want := []links.Link{{Alias: alias, Destination: dest}}
	if !slices.Equal(newSlice, want) {
		t.Errorf("Changing Slice should not change value in storage: %q", newSlice)
	}
}
