package api

import (
	"net/http"
)

// problem is an error response body in the RFC 9457 Problem Details format.
type problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// writeProblem writes an error response with the given status
// and a human-readable detail as RFC 9457 Problem Details.
func writeProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	p := problem{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: r.URL.Path,
	}
	writeBody(w, status, "application/problem+json", p)
}
