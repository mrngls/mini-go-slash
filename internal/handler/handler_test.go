package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type linkServiceStub struct {
	resolve func(alias string) (string, error)
}

func (s linkServiceStub) Resolve(alias string) (string, error) {
	return s.resolve(alias)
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
