// Package api is the HTTP layer of the service: routing, request parsing and responses.
package api

import "net/http"

// Routes returns an http.Handler with all endpoints registered.
func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"UP"}`))
}
