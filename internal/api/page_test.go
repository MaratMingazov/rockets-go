package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestIndex(t *testing.T) {
	h := newHandler(&recordingReceiver{}, &recordingReader{})

	rec := serveHandler(h, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if !strings.Contains(rec.Body.String(), "<title>Rockets</title>") {
		t.Error("body does not contain the page title")
	}

	if rec := serveHandler(h, http.MethodGet, "/foo", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /foo status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
