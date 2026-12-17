package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MaratMingazov/rockets-go/internal/api"
	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

type logReceiver struct{}

func (logReceiver) Receive(ctx context.Context, msg domain.ReceivedMessage) error {
	log.Printf("received %+v", msg)
	return nil
}

type noRockets struct{}

func (noRockets) ListRockets(context.Context, domain.RocketQuery) ([]domain.Rocket, error) {
	return nil, nil
}

func (noRockets) FindRocket(context.Context, string) (domain.Rocket, error) {
	return domain.Rocket{}, domain.ErrRocketNotFound
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	if err := store.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	handler := api.NewHandler(logReceiver{}, noRockets{})

	addr := ":8088"
	log.Printf("rockets listening on %s", addr)
	return http.ListenAndServe(addr, handler.Routes())
}
