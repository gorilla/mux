package mux

import (
	"net/http"
	"testing"
)

func TestURLValidationAlternation(t *testing.T) {
	r := NewRouter()
	route := r.HandleFunc("/{type:cat|dog}", func(w http.ResponseWriter, req *http.Request) {})

	for _, valid := range []string{"cat", "dog"} {
		u, err := route.URL("type", valid)
		if err != nil {
			t.Fatalf("expected valid value %q to succeed, got error: %v", valid, err)
		}
		if got, want := u.Path, "/"+valid; got != want {
			t.Fatalf("got path %q, want %q", got, want)
		}
	}

	for _, invalid := range []string{"cat/../../admin", "../../evil/dog"} {
		if u, err := route.URL("type", invalid); err == nil {
			t.Fatalf("expected error for invalid value %q, got URL %q", invalid, u.String())
		}
	}
}
