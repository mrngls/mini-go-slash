package inspector

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckHTTPStatus(t *testing.T) {
	for _, want := range []int{http.StatusOK, http.StatusNotFound} {
		t.Run(http.StatusText(want), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(want)
				},
			))
			defer server.Close()

			inspector := NewInspector(server.Client())

			got, err := inspector.Check(context.Background(), server.URL+"/docs")

			if err != nil {
				t.Fatalf("Check() error = %v, want nil", err)
			}
			if got != want {
				t.Errorf("status = %d, want %d", got, want)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCheckNetworkError(t *testing.T) {
	want := errors.New("network unavailable")

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return nil, want
		}),
	}

	inspector := NewInspector(client)
	_, got := inspector.Check(context.Background(), "https://example.com")

	if !errors.Is(got, want) {
		t.Errorf("Check() error = %v, want %v", got, want)
	}
}
