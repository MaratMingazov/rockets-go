// Package api is the HTTP layer of the service: routing, request parsing and responses.
package api

import "net/http"

// Handler serves the HTTP API.
type Handler struct {
	messages MessageReceiver
	rockets  RocketLister
}

// NewHandler returns a Handler that passes incoming messages to messages.
func NewHandler(messages MessageReceiver, rockets RocketLister) *Handler {
	return &Handler{messages: messages, rockets: rockets}
}

// Routes returns an http.Handler with all endpoints registered.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /messages", h.postMessage)
	mux.HandleFunc("GET /rockets", h.listRockets)
	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"UP"}`))
}
