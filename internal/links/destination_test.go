package links

import (
	"errors"
	"testing"
)

func TestValidateDestination(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "relative_url", input: "/docs", wantErr: ErrInvalidDestination},
		{name: "valid_https", input: "https://go.dev/docs", wantErr: nil},
		{name: "valid_http", input: "http://go.dev/docs", wantErr: nil},
		{name: "missing_host", input: "https://", wantErr: ErrInvalidDestination},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validateDestination(tc.input)
			if !errors.Is(got, tc.wantErr) {
				t.Errorf("validateDestination(%q) = %v, want %v", tc.input, got, tc.wantErr)
			}
		})
	}
}
