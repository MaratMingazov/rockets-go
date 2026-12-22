package api

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Handler struct {
	messages        MessageReceiver
	rockets         RocketReader
	registry        *prometheus.Registry
	requestDuration *prometheus.HistogramVec
}

func NewHandler(messages MessageReceiver, rockets RocketReader, registry *prometheus.Registry) *Handler {
	return &Handler{
		messages:        messages,
		rockets:         rockets,
		registry:        registry,
		requestDuration: newRequestDuration(registry),
	}
}

// Routes returns an http.Handler with all endpoints registered.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /metrics", promhttp.HandlerFor(h.registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("POST /messages", h.postMessage)
	mux.HandleFunc("GET /rockets", h.listRockets)
	mux.HandleFunc("GET /rockets/{channel}", h.getRocket)
	mux.HandleFunc("GET /{$}", index)
	return measureRequests(h.requestDuration, recoverPanics(mux))
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"UP"}`))
}
