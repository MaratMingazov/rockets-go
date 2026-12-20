package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/MaratMingazov/rockets-go/internal/store"
)

const txTimeout = 5 * time.Second

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Receive(ctx context.Context, msg domain.ReceivedMessage) error {
	ctx, cancel := context.WithTimeout(ctx, txTimeout)
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("receive %s #%d: begin: %w", msg.Channel, msg.MessageNumber, err)
	}
	defer tx.Rollback(ctx)

	if err := receive(ctx, store.New(tx), msg); err != nil {
		return fmt.Errorf("receive %s #%d: %w", msg.Channel, msg.MessageNumber, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("receive %s #%d: commit: %w", msg.Channel, msg.MessageNumber, err)
	}
	return nil
}

func receive(ctx context.Context, st *store.Store, msg domain.ReceivedMessage) error {
	rocket, err := st.LockOrCreate(ctx, msg.Channel)
	if err != nil {
		return err
	}
	next := rocket.LastAppliedMessageNumber + 1

	if msg.MessageNumber < next {
		return nil
	}

	inserted, err := st.InsertEventIfAbsent(ctx, msg)
	if err != nil {
		return err
	}
	if !inserted || msg.MessageNumber > next {
		return nil
	}

	rocket, err = rocket.ApplyMessage(msg)
	if err != nil {
		return err
	}

	buffered, err := st.EventsAfter(ctx, rocket.Channel, rocket.LastAppliedMessageNumber)
	if err != nil {
		return err
	}
	for _, m := range buffered {
		if m.MessageNumber != rocket.LastAppliedMessageNumber+1 {
			break
		}
		rocket, err = rocket.ApplyMessage(m)
		if err != nil {
			return err
		}
	}
	return st.Update(ctx, rocket)
}
