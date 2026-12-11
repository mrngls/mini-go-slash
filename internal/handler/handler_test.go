package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mrngls/mini-go-slash/internal/links"
)

type linkServiceStub struct {
	resolve func(ctx context.Context, alias string) (string, error)
	get     func(ctx context.Context, alias string) (links.Link, error)
	create  func(ctx context.Context, alias string, destination string) error
	update  func(ctx context.Context, alias, destination string) error
	delete  func(ctx context.Context, alias string) error
	list    func(ctx context.Context) ([]links.Link, error)
}

func (s linkServiceStub) Resolve(ctx context.Context, alias string) (string, error) {
	return s.resolve(ctx, alias)
}

func (s linkServiceStub) Get(ctx context.Context, alias string) (links.Link, error) {
	return s.get(ctx, alias)
}

func (s linkServiceStub) Create(ctx context.Context, alias string, destination string) error {
	return s.create(ctx, alias, destination)
}

func (s linkServiceStub) Update(ctx context.Context, alias, destination string) error {
	return s.update(ctx, alias, destination)
}

func (s linkServiceStub) Delete(ctx context.Context, alias string) error {
	return s.delete(ctx, alias)
}

func (s linkServiceStub) List(ctx context.Context) ([]links.Link, error) {
	return s.list(ctx)
}

func TestRedirect(t *testing.T) {
	want := "https://go.dev/doc/"

	service := linkServiceStub{
		resolve: func(ctx context.Context, alias string) (string, error) {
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
		create: func(ctx context.Context, alias, destination string) error {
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
	files := fstest.MapFS{"index.html": {Data: []byte(`<div id="root"></div>`)}}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	newFrontendHandler(files).ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Errorf("status = %d, want %d", got, http.StatusOK)
	}

	if !strings.Contains(rec.Body.String(), `<div id="root">`) {
		t.Errorf("home body = %q, want React root", rec.Body.String())
	}
}

func TestFrontendAsset(t *testing.T) {
	const script = `console.log("hello");`
	files := fstest.MapFS{"assets/app.js": {Data: []byte(script)}}
	for _, tc := range []struct {
		path       string
		wantStatus int
	}{
		{"/assets/app.js", http.StatusOK},
		{"/assets/missing.js", http.StatusNotFound},
		{"/", http.StatusServiceUnavailable},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			newFrontendHandler(files).ServeHTTP(rec, req)
			if got := rec.Code; got != tc.wantStatus {
				t.Fatalf("status = %d, want %d", got, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK && rec.Body.String() != script {
				t.Errorf("body = %q, want %q", rec.Body.String(), script)
			}
		})
	}
}

func TestListLinks(t *testing.T) {
	for _, tc := range []struct {
		name string
		list []links.Link
		want []map[string]string
	}{
		{
			name: "links",
			list: []links.Link{{Alias: "docs", Destination: "https://go.dev/"}, {Alias: "example", Destination: "https://example.com/"}},
			want: []map[string]string{{"alias": "docs", "url": "https://go.dev/"}, {"alias": "example", "url": "https://example.com/"}},
		},
		{"empty", []links.Link{}, []map[string]string{}},
		{"nil", nil, []map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := linkServiceStub{list: func(ctx context.Context) ([]links.Link, error) { return tc.list, nil }}
			req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
			rec := httptest.NewRecorder()
			NewHandler(service).Routes().ServeHTTP(rec, req)

			if got := rec.Code; got != http.StatusOK {
				t.Fatalf("status = %d, want %d", got, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			var got []map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("body = %s, want %v", rec.Body.String(), tc.want)
			}
		})
	}
}

func TestListLinksStoreError(t *testing.T) {
	service := linkServiceStub{list: func(ctx context.Context) ([]links.Link, error) { return nil, errors.New("storage unavailable") }}
	req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
	rec := httptest.NewRecorder()
	NewHandler(service).Routes().ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", got, http.StatusInternalServerError)
	}
	if got := rec.Body.String(); got != "internal server error\n" {
		t.Errorf("body = %q, want %q", got, "internal server error\n")
	}
}

func TestGetLink(t *testing.T) {
	want := links.Link{Alias: "docs", Destination: "https://go.dev/"}
	calls := 0
	service := linkServiceStub{get: func(ctx context.Context, alias string) (links.Link, error) {
		calls++
		if alias != want.Alias {
			t.Errorf("Get() alias = %q, want %q", alias, want.Alias)
		}
		return want, nil
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/links/docs", nil)
	rec := httptest.NewRecorder()
	NewHandler(service).Routes().ServeHTTP(rec, req)

	if got := rec.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	wantBody := map[string]string{"alias": "docs", "url": "https://go.dev/"}
	if !reflect.DeepEqual(got, wantBody) {
		t.Errorf("body = %v, want %v", got, wantBody)
	}
	if calls != 1 {
		t.Errorf("Get() calls = %d, want 1", calls)
	}
}

func TestGetLinkErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"missing_alias", links.ErrLinkNotFound, http.StatusNotFound},
		{"store_error", errors.New("storage unavailable"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := linkServiceStub{get: func(ctx context.Context, alias string) (links.Link, error) { return links.Link{}, tc.err }}
			req := httptest.NewRequest(http.MethodGet, "/api/links/docs", nil)
			rec := httptest.NewRecorder()
			NewHandler(service).Routes().ServeHTTP(rec, req)
			if got := rec.Code; got != tc.wantStatus {
				t.Errorf("status = %d, want %d", got, tc.wantStatus)
			}
		})
	}
}

func TestUpdateLink(t *testing.T) {
	const destination = "https://go.dev/doc/"
	for _, tc := range []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCalls  int
	}{
		{"success", `{"url":"https://go.dev/doc/"}`, nil, http.StatusNoContent, 1},
		{"invalid_json", `{`, nil, http.StatusBadRequest, 0},
		{"invalid_alias", `{"url":"https://go.dev/doc/"}`, links.ErrInvalidAlias, http.StatusBadRequest, 1},
		{"invalid_destination", `{"url":"https://go.dev/doc/"}`, links.ErrInvalidDestination, http.StatusBadRequest, 1},
		{"missing_alias", `{"url":"https://go.dev/doc/"}`, links.ErrLinkNotFound, http.StatusNotFound, 1},
		{"store_error", `{"url":"https://go.dev/doc/"}`, errors.New("storage unavailable"), http.StatusInternalServerError, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			service := linkServiceStub{update: func(ctx context.Context, alias, url string) error {
				calls++
				if alias != "docs" || url != destination {
					t.Errorf("Update(%q, %q), want (%q, %q)", alias, url, "docs", destination)
				}
				return tc.err
			}}
			req := httptest.NewRequest(http.MethodPut, "/api/links/docs", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			NewHandler(service).Routes().ServeHTTP(rec, req)
			if got := rec.Code; got != tc.wantStatus {
				t.Errorf("status = %d, want %d", got, tc.wantStatus)
			}
			if calls != tc.wantCalls {
				t.Errorf("Update() calls = %d, want %d", calls, tc.wantCalls)
			}
			if tc.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("body = %q, want empty body", rec.Body.String())
			}
		})
	}
}

func TestDeleteLink(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"success", nil, http.StatusNoContent},
		{"invalid_alias", links.ErrInvalidAlias, http.StatusBadRequest},
		{"missing_alias", links.ErrLinkNotFound, http.StatusNotFound},
		{"store_error", errors.New("storage unavailable"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			service := linkServiceStub{delete: func(ctx context.Context, alias string) error {
				calls++
				if alias != "docs" {
					t.Errorf("Delete() alias = %q, want %q", alias, "docs")
				}
				return tc.err
			}}
			req := httptest.NewRequest(http.MethodDelete, "/api/links/docs", nil)
			rec := httptest.NewRecorder()
			NewHandler(service).Routes().ServeHTTP(rec, req)
			if got := rec.Code; got != tc.wantStatus {
				t.Errorf("status = %d, want %d", got, tc.wantStatus)
			}
			if calls != 1 {
				t.Errorf("Delete() calls = %d, want 1", calls)
			}
			if tc.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("body = %q, want empty body", rec.Body.String())
			}
		})
	}
}
