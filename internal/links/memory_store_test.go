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
