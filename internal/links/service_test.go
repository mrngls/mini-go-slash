package links_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mrngls/mini-go-slash/internal/links"
	"github.com/mrngls/mini-go-slash/internal/storage"
)

func TestServiceCreateAndResolve(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())

	alias := "docs"
	want := "https://go.dev/doc/"

	if err := service.Create(t.Context(), alias, want); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := service.Resolve(t.Context(), alias)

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
		{"invalid_destination", "docs", "/docs", links.ErrInvalidDestination},
		{"empty_alias", "", "https://go.dev", links.ErrInvalidAlias},
		{"alias_with_slash", "go/docs", "https://go.dev", links.ErrInvalidAlias},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := links.NewService(storage.NewMemoryStore())

			got := service.Create(t.Context(), tc.alias, tc.destination)

			if !errors.Is(got, tc.wantErr) {
				t.Errorf("Create(%q, %q) = %v, want %v",
					tc.alias, tc.destination, got, tc.wantErr)
			}
		})
	}
}

func TestServiceDoesNotSaveDuplicates(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"
	secondDest := "https://example.com/"

	err := service.Create(t.Context(), alias, dest)

	if err != nil {
		t.Fatalf("Create(%q, %q) error: %v", alias, dest, err)
	}

	if err := service.Create(t.Context(), alias, secondDest); err != links.ErrAliasAlreadyUsed {
		t.Error("Should return an error")
	}
	got, _ := service.Resolve(t.Context(), alias)
	if got != dest {
		t.Error("Should keep the first destination")
	}
}

func TestServiceErrorsOnMisingAlias(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())
	fakeAlias := "docs"

	if _, err := service.Resolve(t.Context(), fakeAlias); err != links.ErrLinkNotFound {
		t.Error("Should return a link not found error")
	}

}

type failingStore struct {
	err error
}

func (s failingStore) Insert(_ context.Context, alias, destination string) error {
	return s.err
}

func (s failingStore) Find(_ context.Context, alias string) (string, error) {
	return "", s.err
}

func (s failingStore) Update(_ context.Context, alias, destination string) error {
	return s.err
}

func (s failingStore) Delete(_ context.Context, alias string) error {
	return s.err
}

func (s failingStore) List(_ context.Context) ([]links.Link, error) {
	return nil, s.err
}

func TestServicePropagatesStoreErrorOnCreate(t *testing.T) {
	want := errors.New("storage unavailable")

	service := links.NewService(failingStore{err: want})

	got := service.Create(t.Context(), "docs", "https://go.dev/doc/")

	if !errors.Is(got, want) {
		t.Errorf("Create() error = %v, want %v", got, want)
	}
}

func TestServicePropagatesStoreErrorOnResolve(t *testing.T) {
	want := errors.New("storage unavailable")

	service := links.NewService(failingStore{err: want})

	_, got := service.Resolve(t.Context(), "docs")

	if !errors.Is(got, want) {
		t.Errorf("Create() error = %v, want %v", got, want)
	}
}

type storeSpy struct {
	insertCalls int
	updateCalls int
	alias       string
	destination string
}

func (s *storeSpy) Insert(_ context.Context, alias, destination string) error {
	s.insertCalls++
	s.alias = alias
	s.destination = destination
	return nil
}

func (s *storeSpy) Find(_ context.Context, alias string) (string, error) {
	return "", links.ErrLinkNotFound
}

func (s *storeSpy) Update(_ context.Context, alias, destination string) error {
	s.updateCalls++
	s.alias = alias
	s.destination = destination
	return nil
}

func (s *storeSpy) Delete(_ context.Context, alias string) error {
	return links.ErrLinkNotFound
}

func (s *storeSpy) List(_ context.Context) ([]links.Link, error) {
	return nil, nil
}

func TestServiceCreateDoesNotWriteInvalidDestination(t *testing.T) {
	store := &storeSpy{}
	service := links.NewService(store)

	got := service.Create(t.Context(), "docs", "/docs")

	if !errors.Is(got, links.ErrInvalidDestination) {
		t.Fatalf("Create() = %v, want %v",
			got, links.ErrInvalidDestination)
	}

	if store.insertCalls != 0 {
		t.Errorf("Insert() calls = %d, want 0",
			store.insertCalls)
	}
}

func TestServiceCreateCallsStore(t *testing.T) {
	store := &storeSpy{}
	service := links.NewService(store)
	wantAlias := "docs"
	wantDest := "https://go.dev/doc/"

	got := service.Create(t.Context(), wantAlias, wantDest)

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
	service := links.NewService(storage.NewMemoryStore())

	alias := "docs"
	want := "https://go.dev/doc/"

	if err := service.Create(t.Context(), alias, "https://old/dest"); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, want, err)
	}

	if err := service.Update(t.Context(), alias, want); err != nil {
		t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
	}

	got, err := service.Resolve(t.Context(), alias)

	if err != nil {
		t.Fatalf("Resolve(%q) error = %v, want nil", alias, err)
	}

	if got != want {
		t.Errorf("Resolve(%q) = %q, want %q", alias, got, want)
	}
}

func TestServiceNotUpdateInvalidArgs(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"
	badAlias := "?"
	badDest := "test"

	if err := service.Create(t.Context(), alias, dest); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, dest, err)
	}

	if err := service.Update(t.Context(), badAlias, dest); !errors.Is(err, links.ErrInvalidAlias) {
		t.Fatalf("Update(%q, %q) = %v, want ErrInvalidAlias", badAlias, dest, err)
	}

	if err := service.Update(t.Context(), alias, badDest); !errors.Is(err, links.ErrInvalidDestination) {
		t.Fatalf("Update(%q, %q) = %v, want ErrInvalidDestination", alias, badDest, err)
	}
	got, err := service.Resolve(t.Context(), alias)
	if err != nil || got != dest {
		t.Errorf("Resolve(%q) = (%q, %v), want (%q, nil)", alias, got, err, dest)
	}
}

func TestServiceDelete(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())

	alias := "docs"
	dest := "https://go.dev/doc/"

	if err := service.Create(t.Context(), alias, dest); err != nil {
		t.Fatalf("Create(%q, %q) = %v, want nil", alias, dest, err)
	}

	if err := service.Delete(t.Context(), alias); err != nil {
		t.Fatalf("Delete(%q) = %v, want nil", alias, err)
	}

	if _, err := service.Resolve(t.Context(), alias); !errors.Is(err, links.ErrLinkNotFound) {
		t.Errorf("Resolve(%q) error = %v, want ErrLinkNotFound", alias, err)
	}
}

func TestServiceUpdateMissingAlias(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())
	if got := service.Update(t.Context(), "docs", "https://go.dev/"); !errors.Is(got, links.ErrLinkNotFound) {
		t.Errorf("Update() error = %v, want ErrLinkNotFound", got)
	}
}

func TestServiceUpdateDoesNotWriteInvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		alias       string
		destination string
		wantErr     error
	}{
		{"invalid_alias", "?", "https://go.dev/", links.ErrInvalidAlias},
		{"invalid_destination", "docs", "/docs", links.ErrInvalidDestination},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := &storeSpy{}
			service := links.NewService(store)
			if got := service.Update(t.Context(), tc.alias, tc.destination); !errors.Is(got, tc.wantErr) {
				t.Errorf("Update() error = %v, want %v", got, tc.wantErr)
			}
			if got := store.updateCalls; got != 0 {
				t.Errorf("Update() calls = %d, want 0", got)
			}
		})
	}
}

func TestServiceDeleteErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		alias   string
		wantErr error
	}{
		{"invalid_alias", "?", links.ErrInvalidAlias},
		{"missing_alias", "docs", links.ErrLinkNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := links.NewService(storage.NewMemoryStore())
			if got := service.Delete(t.Context(), tc.alias); !errors.Is(got, tc.wantErr) {
				t.Errorf("Delete(%q) error = %v, want %v", tc.alias, got, tc.wantErr)
			}
		})
	}
}

func TestServiceList(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())
	want := []links.Link{
		{Alias: "docs", Destination: "https://go.dev/"},
		{Alias: "example", Destination: "https://example.com/"},
	}
	for i := len(want) - 1; i >= 0; i-- {
		link := want[i]
		if err := service.Create(t.Context(), link.Alias, link.Destination); err != nil {
			t.Fatalf("Create(%q) error = %v, want nil", link.Alias, err)
		}
	}
	got, err := service.List(t.Context())
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("List() = (%v, %v), want (%v, nil)", got, err, want)
	}
}

func TestServiceGet(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())
	want := links.Link{Alias: "docs", Destination: "https://go.dev/"}
	if err := service.Create(t.Context(), want.Alias, want.Destination); err != nil {
		t.Fatalf("Create(%q) error = %v, want nil", want.Alias, err)
	}
	got, err := service.Get(t.Context(), want.Alias)
	if err != nil || got != want {
		t.Errorf("Get(%q) = (%v, %v), want (%v, nil)", want.Alias, got, err, want)
	}
}

func TestServiceGetMissingAlias(t *testing.T) {
	service := links.NewService(storage.NewMemoryStore())
	if _, got := service.Get(t.Context(), "docs"); !errors.Is(got, links.ErrLinkNotFound) {
		t.Errorf("Get(%q) error = %v, want ErrLinkNotFound", "docs", got)
	}
}

func TestServicePropagatesCRUDErrors(t *testing.T) {
	want := errors.New("storage unavailable")
	service := links.NewService(failingStore{err: want})
	tests := []struct {
		name string
		call func() error
	}{
		{"Get", func() error { _, err := service.Get(t.Context(), "docs"); return err }},
		{"List", func() error { _, err := service.List(t.Context()); return err }},
		{"Update", func() error { return service.Update(t.Context(), "docs", "https://go.dev/") }},
		{"Delete", func() error { return service.Delete(t.Context(), "docs") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.call(); !errors.Is(got, want) {
				t.Errorf("%s() error = %v, want %v", tc.name, got, want)
			}
		})
	}
}
