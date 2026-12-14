package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteProblem(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		detail   string
		wantBody string
	}{
		{
			name:     "bad request with detail",
			status:   http.StatusBadRequest,
			detail:   `"by" must not be negative, was -1`,
			wantBody: `{"type":"about:blank","title":"Bad Request","status":400,"detail":"\"by\" must not be negative, was -1","instance":"/messages"}` + "\n",
		},
		{
			name:     "empty detail is omitted",
			status:   http.StatusNotFound,
			detail:   "",
			wantBody: `{"type":"about:blank","title":"Not Found","status":404,"instance":"/messages"}` + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/messages", nil)
			rec := httptest.NewRecorder()

			writeProblem(rec, req, tt.status, tt.detail)

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/problem+json")
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body =\n %s\nwant\n %s", got, tt.wantBody)
			}
		})
	}
}
