package mux

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHostMatchIgnoresCase(t *testing.T) {
	tests := []struct {
		name        string
		routeHost   string
		requestHost string
		wantVar     string
	}{
		{
			name:        "static host",
			routeHost:   "www.example.com",
			requestHost: "WWW.EXAMPLE.COM",
		},
		{
			name:        "variable preserves original value",
			routeHost:   "{subdomain}.example.com",
			requestHost: "WWW.EXAMPLE.COM",
			wantVar:     "WWW",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			var gotVar string
			router.Host(tt.routeHost).Path("/").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				gotVar = Vars(req)["subdomain"]
				w.WriteHeader(http.StatusNoContent)
			})

			rw := httptest.NewRecorder()
			router.ServeHTTP(rw, newRequestHost(http.MethodGet, "/", tt.requestHost))

			if rw.Code != http.StatusNoContent {
				t.Errorf("response status = %d, want %d", rw.Code, http.StatusNoContent)
			}
			if gotVar != tt.wantVar {
				t.Errorf("subdomain = %q, want %q", gotVar, tt.wantVar)
			}
		})
	}
}
