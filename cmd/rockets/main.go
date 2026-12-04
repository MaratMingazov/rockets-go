package main

import (
	"log"
	"net/http"

	"github.com/MaratMingazov/rockets-go/internal/api"
)

func main() {
	addr := ":8088"
	log.Printf("rockets listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, api.Routes()))
}
