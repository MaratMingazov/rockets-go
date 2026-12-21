package api

import (
	"log"
	"net/http"
	"runtime/debug"
)

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &trackingWriter{ResponseWriter: w}
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			log.Printf("panic on %s %s: %v\n%s", r.Method, r.URL.Path, v, debug.Stack())
			if tw.status != 0 {
				panic(http.ErrAbortHandler)
			}
			writeProblem(w, r, http.StatusInternalServerError, "Internal error")
		}()
		next.ServeHTTP(tw, r)
	})
}
