package memory

import (
	"context"
	"sync"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

type Store struct {
	mu      sync.Mutex
	rockets map[string]domain.Rocket
	pending map[string]map[int64]domain.ReceivedMessage
}

func New() *Store {
	return &Store{
		rockets: make(map[string]domain.Rocket),
		pending: make(map[string]map[int64]domain.ReceivedMessage),
	}
}

func (s *Store) Receive(_ context.Context, msg domain.ReceivedMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	rocket, ok := s.rockets[msg.Channel]
	if !ok {
		rocket = domain.NewPendingRocket(msg.Channel)
	}
	if msg.MessageNumber <= rocket.LastAppliedMessageNumber {
		return nil
	}

	pending := s.pending[msg.Channel]
	if pending == nil {
		pending = make(map[int64]domain.ReceivedMessage)
		s.pending[msg.Channel] = pending
	}
	if _, ok := pending[msg.MessageNumber]; !ok {
		pending[msg.MessageNumber] = msg
	}

	for {
		next, ok := pending[rocket.LastAppliedMessageNumber+1]
		if !ok {
			return nil
		}
		var err error
		rocket, err = rocket.ApplyMessage(next)
		if err != nil {
			return err
		}
		s.rockets[msg.Channel] = rocket
		delete(pending, next.MessageNumber)
	}
}

func (s *Store) FindRocket(_ context.Context, channel string) (domain.Rocket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rocket, ok := s.rockets[channel]
	if !ok || rocket.Status == domain.StatusPending {
		return domain.Rocket{}, domain.ErrRocketNotFound
	}
	return rocket, nil
}

func (s *Store) ListRockets(_ context.Context, _ domain.RocketQuery) ([]domain.Rocket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rockets := make([]domain.Rocket, 0, len(s.rockets))
	for _, rocket := range s.rockets {
		if rocket.Status != domain.StatusPending {
			rockets = append(rockets, rocket)
		}
	}
	return rockets, nil
}
