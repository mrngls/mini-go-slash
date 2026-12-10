package links

import (
	"errors"
	"testing"
)

func TestServiceCreateAndResolve(t *testing.T) {
	service := NewService(NewMemoryStore())

	alias := "docs"
	want := "https://go.dev/doc/"

	if err := service.Create(alias, want); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := service.Resolve(alias)

	if err != nil {
		t.Fatalf("Resolve(%q) error = %v, want nil", alias, err)
	}

	if got != want {
		t.Errorf("Resolve(%q) = %q, want %q", alias, got, want)
	}
}

func TestServiceCreateInvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		alias       string
		destination string
		wantErr     error
	}{
		{"invalid_destination", "docs", "/docs", ErrInvalidDestination},
		{"empty_alias", "", "https://go.dev", ErrInvalidAlias},
		{"alias_with_slash", "go/docs", "https://go.dev", ErrInvalidAlias},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := NewService(NewMemoryStore())

			got := service.Create(tc.alias, tc.destination)

			if !errors.Is(got, tc.wantErr) {
				t.Errorf("Create(%q, %q) = %v, want %v",
					tc.alias, tc.destination, got, tc.wantErr)
			}
		})
	}
}

func TestServiceDoesNotSaveDuplicates(t *testing.T) {
	service := NewService(NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"
	secondDest := "https://example.com/"

	err := service.Create(alias, dest)

	if err != nil {
		t.Fatalf("Create(%q, %q) error: %v", alias, dest, err)
	}

	if err := service.Create(alias, secondDest); err != ErrAliasAlreadyUsed {
		t.Error("Should return an error")
	}
	got, _ := service.Resolve(alias)
	if got != dest {
		t.Error("Should keep the first destination")
	}
}

func TestServiceErrorsOnMisingAlias(t *testing.T) {
	service := NewService(NewMemoryStore())
	fakeAlias := "docs"

	if _, err := service.Resolve(fakeAlias); err != ErrLinkNotFound {
		t.Error("Should return a link not found error")
	}

}

type failingStore struct {
	err error
}

func (s failingStore) Insert(alias, destination string) error {
	return s.err
}

func (s failingStore) Find(alias string) (string, error) {
	return "", s.err
}

func (s failingStore) Update(alias, destination string) error {
	return s.err
}

func (s failingStore) Delete(alias string) error {
	return s.err
}

func (s failingStore) List() ([]Link, error) {
	return nil, s.err
}

func TestServicePropagatesStoreErrorOnCreate(t *testing.T) {
	want := errors.New("storage unavailable")

	service := NewService(failingStore{err: want})

	got := service.Create("docs", "https://go.dev/doc/")

	if !errors.Is(got, want) {
		t.Errorf("Create() error = %v, want %v", got, want)
	}
}

func TestServicePropagatesStoreErrorOnResolve(t *testing.T) {
	want := errors.New("storage unavailable")

	service := NewService(failingStore{err: want})

	_, got := service.Resolve("docs")

	if !errors.Is(got, want) {
		t.Errorf("Create() error = %v, want %v", got, want)
	}
}

type storeSpy struct {
	insertCalls int
	alias       string
	destination string
}

func (s *storeSpy) Insert(alias, destination string) error {
	s.insertCalls++
	s.alias = alias
	s.destination = destination
	return nil
}

func (s *storeSpy) Find(alias string) (string, error) {
	return "", ErrLinkNotFound
}

func (s *storeSpy) Update(alias, destination string) error {
	return nil
}

func (s *storeSpy) Delete(alias string) error {
	return ErrLinkNotFound
}

func (s *storeSpy) List() ([]Link, error) {
	return nil, nil
}

func TestServiceCreateDoesNotWriteInvalidDestination(t *testing.T) {
	store := &storeSpy{}
	service := NewService(store)

	got := service.Create("docs", "/docs")

	if !errors.Is(got, ErrInvalidDestination) {
		t.Fatalf("Create() = %v, want %v",
			got, ErrInvalidDestination)
	}

	if store.insertCalls != 0 {
		t.Errorf("Insert() calls = %d, want 0",
			store.insertCalls)
	}
}

func TestServiceCreateCallsStore(t *testing.T) {
	store := &storeSpy{}
	service := NewService(store)
	wantAlias := "docs"
	wantDest := "https://go.dev/doc/"

	got := service.Create(wantAlias, wantDest)

	if got != nil {
		t.Error("Should not return an error")
	}
	if store.insertCalls != 1 {
		t.Errorf("Insert() calls = %d, want 1", store.insertCalls)
	}
	if store.alias != wantAlias {
		t.Errorf("Wrong alias, want %q, get %q", wantAlias, store.alias)
	}
	if store.destination != wantDest {
		t.Errorf("Wrong destination, want %q, get %q", wantDest, store.destination)
	}
}

func TestServiceUpdate(t *testing.T) {
	service := NewService(NewMemoryStore())

	alias := "docs"
	want := "https://go.dev/doc/"

	if err := service.Create(alias, "https://old/dest"); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, want, err)
	}

	if err := service.Update(alias, want); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := service.Resolve(alias)

	if err != nil {
		t.Fatalf("Resolve(%q) error = %v, want nil", alias, err)
	}

	if got != want {
		t.Errorf("Resolve(%q) = %q, want %q", alias, got, want)
	}
}

func TestServiceNotUpdateInvalidArgs(t *testing.T) {
	service := NewService(NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"
	badAlias := "?"
	badDest := "test"

	if err := service.Update(badAlias, dest); !errors.Is(err, ErrInvalidAlias) {
		t.Fatalf("Update(%q, %q) = %v, want ErrInvalidAlias", badAlias, dest, err)
	}

	if err := service.Update(alias, badDest); !errors.Is(err, ErrInvalidDestination) {
		t.Fatalf("Update(%q, %q) = %v, want ErrInvalidDestination", alias, badDest, err)
	}
}

func TestServiceDelete(t *testing.T) {
	service := NewService(NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"

	if err := service.Create(alias, dest); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, dest, err)
	}

	if err := service.Delete(alias); err != nil {
		t.Fatalf("Delete(%q) = %v, want nil", alias, err)
	}

	if _, err := service.Resolve(alias); !errors.Is(err, ErrLinkNotFound) {
		t.Errorf("Delete(%q) error = %v, want nil", alias, err)
	}
}
