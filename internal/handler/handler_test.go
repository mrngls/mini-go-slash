package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type linkServiceStub struct {
	resolve func(alias string) (string, error)
	create  func(alias string, destination string) error
}

func (s linkServiceStub) Resolve(alias string) (string, error) {
	return s.resolve(alias)
}

func (s linkServiceStub) Create(alias string, destination string) error {
	return s.create(alias, destination)
}

func TestRedirect(t *testing.T) {
	want := "https://go.dev/doc/"

	service := linkServiceStub{
		resolve: func(alias string) (string, error) {
			if alias != "docs" {
				t.Errorf("Resolve() alias = %q, want %q", alias, "docs")
			}
			return want, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/docs", nil)
	rec := httptest.NewRecorder()

	NewHandler(service).Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusFound)
	}

	if got := rec.Header().Get("Location"); got != want {
		t.Errorf("Location = %q, want %q", got, want)
	}
}

func TestCreateLink(t *testing.T) {
	calls := 0

	service := linkServiceStub{
		create: func(alias, destination string) error {
			calls++

			if alias != "docs" || destination != "https://go.dev/doc/" {
				t.Errorf("Create(%q, %q), want (%q, %q)",
					alias, destination, "docs", "https://go.dev/doc/")
			}

			return nil
		},
	}

	body := strings.NewReader(`{"url":"https://go.dev/doc/"}`)

	req := httptest.NewRequest(http.MethodPost, "/api/links/docs", body)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	NewHandler(service).Routes().ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusCreated {
		t.Errorf("status = %d, want %d", got, http.StatusCreated)
	}

	if calls != 1 {
		t.Errorf("Create() calls = %d, want 1", calls)
	}
}

func TestHome(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewHandler(linkServiceStub{}).Routes().ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Errorf("status = %d, want %d", got, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), `<form id="create-link">`) {
		t.Errorf("home body = %q, want link creation form", rec.Body.String())
	}
}
