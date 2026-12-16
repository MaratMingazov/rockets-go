package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON writes v as a JSON response body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	writeBody(w, status, "application/json", v)
}

// writeBody writes v encoded as JSON with the given status and Content-Type.
// The response is complete afterwards: the caller must not write to w again.
func writeBody(w http.ResponseWriter, status int, contentType string, v any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write %s response: %v", contentType, err)
	}
}
