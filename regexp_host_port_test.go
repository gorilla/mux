package mux

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHostMatcherRejectsNonNumericPortSuffix(t *testing.T) {
	r := NewRouter()
	matched := false
	r.Host("admin.example.com").Path("/secret").HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		matched = true
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/secret", nil)
	req.Host = "admin.example.com:@evil.com"
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if matched {
		t.Fatalf("Host matcher bypassed: matched Host %q (status %d)", req.Host, rr.Code)
	}
}
