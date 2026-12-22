package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serveRecovered(h http.HandlerFunc) (rec *httptest.ResponseRecorder, panicked any) {
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	defer func() {
		panicked = recover()
	}()
	recoverPanics(h).ServeHTTP(rec, req)
	return rec, nil
}

func TestRecoverPanicsBeforeResponse(t *testing.T) {
	rec, panicked := serveRecovered(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	if panicked != nil {
		t.Fatalf("panic escaped: %v", panicked)
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/problem+json")
	}
	if got := rec.Body.String(); !strings.Contains(got, `"detail":"Internal error"`) {
		t.Errorf("body = %s, want detail %q", got, "Internal error")
	}
}

func TestRecoverPanicsAfterResponseStarted(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "after WriteHeader",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				panic("boom")
			},
		},
		{
			name: "after Write",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"rockets":[`))
				panic("boom")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec, panicked := serveRecovered(tt.handler)

			if panicked != http.ErrAbortHandler {
				t.Fatalf("panicked = %v, want http.ErrAbortHandler", panicked)
			}
			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
			}
		})
	}
}

func TestRecoverPanicsPassesAbortHandler(t *testing.T) {
	rec, panicked := serveRecovered(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})

	if panicked != http.ErrAbortHandler {
		t.Fatalf("panicked = %v, want http.ErrAbortHandler", panicked)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %s, want empty", rec.Body)
	}
}
