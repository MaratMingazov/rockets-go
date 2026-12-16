package main

import (
	"log"
	"net/http"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// logReceiver only logs incoming messages. The in-memory store replaces it in step 4.2.
type logReceiver struct{}

func (logReceiver) Receive(msg domain.ReceivedMessage) error {
	log.Printf("received %+v", msg)
	return nil
}

// noRockets lists no rockets. The PostgreSQL store replaces it in step 5.
type noRockets struct{}

func (noRockets) ListRockets(domain.RocketQuery) ([]domain.Rocket, error) {
	return nil, nil
}

func main() {
	handler := api.NewHandler(logReceiver{}, noRockets{})

	addr := ":8088"
	log.Printf("rockets listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler.Routes()))
}
