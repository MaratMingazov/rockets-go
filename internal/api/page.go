package api

import (
	"net/http"

	"github.com/MaratMingazov/rockets-go/internal/web"
)

func index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(web.Index)
}
