//go:build js && wasm

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/memory"
)

func main() {
	store := memory.New()
	routes := api.NewHandler(store, store, prometheus.NewRegistry()).Routes()

	js.Global().Set("rocketsRequest", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return serve(routes, args[0].String(), args[1].String(), args[2].String())
	}))
	select {}
}

func serve(routes http.Handler, method, path, body string) map[string]any {
	req, err := http.NewRequest(method, path, strings.NewReader(body))
	if err != nil {
		return map[string]any{"status": http.StatusBadRequest, "body": err.Error()}
	}
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req)
	return map[string]any{"status": rec.Code, "body": rec.Body.String()}
}
