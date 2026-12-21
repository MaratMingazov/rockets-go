package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestPostMessageRecoversPanic(t *testing.T) {
	rec := serve(panickingReceiver{}, http.MethodPost, "/messages", messageBody)

	p := checkProblem(t, rec, http.StatusInternalServerError)
	if p.Detail != "Internal error" {
		t.Errorf("detail = %q, want %q", p.Detail, "Internal error")
	}
}

func TestMetrics(t *testing.T) {
	h := newHandler(&recordingReceiver{}, &recordingReader{})
	serveHandler(h, http.MethodGet, "/health", "")
	serveHandler(h, http.MethodGet, "/health", "")
	serveHandler(h, http.MethodGet, "/rockets/193270a9-c9cf-404a-8f83-838e71d9ae67", "")
	serveHandler(h, http.MethodGet, "/nope", "")
	serveHandler(h, http.MethodPost, "/health", "")

	rec := serveHandler(h, http.MethodGet, "/metrics", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want text/plain", got)
	}
	checkMetrics(t, rec.Body.String(),
		`http_server_requests_seconds_count{method="GET",status="200",uri="/health"} 2`,
		`http_server_requests_seconds_count{method="GET",status="404",uri="/rockets/{channel}"} 1`,
		`http_server_requests_seconds_count{method="GET",status="404",uri="UNKNOWN"} 1`,
		`http_server_requests_seconds_count{method="POST",status="405",uri="UNKNOWN"} 1`,
		`http_server_requests_seconds_bucket{method="GET",status="200",uri="/health",le="+Inf"} 2`,
	)
}

func TestMetricsSeePanicAs500(t *testing.T) {
	h := newHandler(panickingReceiver{}, &recordingReader{})
	serveHandler(h, http.MethodPost, "/messages", messageBody)

	rec := serveHandler(h, http.MethodGet, "/metrics", "")

	checkMetrics(t, rec.Body.String(),
		`http_server_requests_seconds_count{method="POST",status="500",uri="/messages"} 1`,
	)
}

func TestMetricsExcludeGoRuntime(t *testing.T) {
	rec := serve(&recordingReceiver{}, http.MethodGet, "/metrics", "")

	if body := rec.Body.String(); strings.Contains(body, "go_goroutines") {
		t.Errorf("metrics contain go_goroutines, want only the registry passed to NewHandler:\n%s", body)
	}
}

func checkMetrics(t *testing.T, body string, lines ...string) {
	t.Helper()
	for _, want := range lines {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("metrics do not contain line\n%s\ngot:\n%s", want, body)
		}
	}
}
