package links

import "testing"

func TestServiceCreateAndResolve(t *testing.T) {
	service := NewService()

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
