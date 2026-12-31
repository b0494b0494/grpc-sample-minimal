package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGreetHandlerRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name, method, body string
		want               int
	}{
		{"wrong method", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"broken JSON", http.MethodPost, "{", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			GreetHandler(rec, httptest.NewRequest(tt.method, "/api/greet", strings.NewReader(tt.body)))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
