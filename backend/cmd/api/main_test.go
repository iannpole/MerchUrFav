package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"merchurfav/internal/auth"
)

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	routes(&auth.Auth{}).ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
