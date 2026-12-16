package main

import (
	"log"
	"net/http"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

type logReceiver struct{}

func (logReceiver) Receive(msg domain.ReceivedMessage) error {
	log.Printf("received %+v", msg)
	return nil
}

type noRockets struct{}

func (noRockets) ListRockets(domain.RocketQuery) ([]domain.Rocket, error) {
	return nil, nil
}

func (noRockets) FindRocket(string) (domain.Rocket, error) {
	return domain.Rocket{}, domain.ErrRocketNotFound
}

func main() {
	handler := api.NewHandler(logReceiver{}, noRockets{})

	addr := ":8088"
	log.Printf("rockets listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler.Routes()))
}
