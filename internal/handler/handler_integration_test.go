package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mrngls/mini-go-slash/internal/handler"
	"github.com/mrngls/mini-go-slash/internal/links"
	"github.com/mrngls/mini-go-slash/internal/storage"
)

func TestIntegrationCRUD(t *testing.T) {
	store := storage.NewMemoryStore()
	service := links.NewService(store)
	router := handler.NewHandler(service).Routes()

	// Every step uses the same router and store to exercise the complete lifecycle.
	steps := []struct {
		name         string
		method       string
		path         string
		body         string
		wantStatus   int
		wantJSON     string
		wantLocation string
	}{
		{name: "empty_list", method: http.MethodGet, path: "/api/links", wantStatus: http.StatusOK, wantJSON: `[]`},
		{name: "create", method: http.MethodPost, path: "/api/links/docs", body: `{"url":"https://go.dev/"}`, wantStatus: http.StatusCreated},
		{name: "duplicate", method: http.MethodPost, path: "/api/links/docs", body: `{"url":"https://example.com/"}`, wantStatus: http.StatusConflict},
		{name: "get", method: http.MethodGet, path: "/api/links/docs", wantStatus: http.StatusOK, wantJSON: `{"alias":"docs","url":"https://go.dev/"}`},
		{name: "list", method: http.MethodGet, path: "/api/links", wantStatus: http.StatusOK, wantJSON: `[{"alias":"docs","url":"https://go.dev/"}]`},
		{name: "update", method: http.MethodPut, path: "/api/links/docs", body: `{"url":"https://go.dev/doc/"}`, wantStatus: http.StatusNoContent},
		{name: "reject_invalid_update", method: http.MethodPut, path: "/api/links/docs", body: `{"url":"/invalid"}`, wantStatus: http.StatusBadRequest},
		{name: "get_updated", method: http.MethodGet, path: "/api/links/docs", wantStatus: http.StatusOK, wantJSON: `{"alias":"docs","url":"https://go.dev/doc/"}`},
		{name: "redirect_updated", method: http.MethodGet, path: "/docs", wantStatus: http.StatusFound, wantLocation: "https://go.dev/doc/"},
		{name: "delete", method: http.MethodDelete, path: "/api/links/docs", wantStatus: http.StatusNoContent},
		{name: "get_deleted", method: http.MethodGet, path: "/api/links/docs", wantStatus: http.StatusNotFound},
		{name: "redirect_deleted", method: http.MethodGet, path: "/docs", wantStatus: http.StatusNotFound},
		{name: "list_after_delete", method: http.MethodGet, path: "/api/links", wantStatus: http.StatusOK, wantJSON: `[]`},
	}

	for _, step := range steps {
		if !t.Run(step.name, func(t *testing.T) {
			req := httptest.NewRequest(step.method, step.path, strings.NewReader(step.body))
			if step.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if got := rec.Code; got != step.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", got, step.wantStatus, rec.Body.String())
			}
			if step.wantJSON != "" {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				var got, want any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if err := json.Unmarshal([]byte(step.wantJSON), &want); err != nil {
					t.Fatalf("decode expected JSON: %v", err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %s, want %s", rec.Body.String(), step.wantJSON)
				}
			}
			if got := rec.Header().Get("Location"); got != step.wantLocation {
				t.Errorf("Location = %q, want %q", got, step.wantLocation)
			}
			if step.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("body = %q, want empty body", rec.Body.String())
			}
		}) {
			// The following steps depend on the previous ones succeeding.
			return
		}
	}
}
