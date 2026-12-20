package store

import (
	"context"
	"fmt"

	"github.com/MaratMingazov/rockets-go/internal/codec"
	"github.com/MaratMingazov/rockets-go/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Store) InsertEventIfAbsent(ctx context.Context, msg domain.ReceivedMessage) (bool, error) {
	messageType, payload, err := codec.Encode(msg.Event)
	if err != nil {
		return false, fmt.Errorf("insert event %s #%d: %w", msg.Channel, msg.MessageNumber, err)
	}

	tag, err := s.db.Exec(ctx, `                                                                                        
                  INSERT INTO rocket_events (channel, message_number, message_type, message_time, payload)                    
                  VALUES ($1, $2, $3, $4, $5)                                                                                 
                  ON CONFLICT (channel, message_number) DO NOTHING`,
		msg.Channel, msg.MessageNumber, messageType, msg.MessageTime, payload)
	if err != nil {
		return false, fmt.Errorf("insert event %s #%d: %w", msg.Channel, msg.MessageNumber, err)
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) EventsAfter(ctx context.Context, channel string, after int64) ([]domain.ReceivedMessage, error) {
	rows, err := s.db.Query(ctx, `                                                                                 
                  SELECT message_number, message_type, message_time, payload                                             
                  FROM rocket_events                                                                                     
                  WHERE channel = $1 AND message_number > $2                                                             
                  ORDER BY message_number`,
		channel, after)
	if err != nil {
		return nil, fmt.Errorf("events after %s #%d: %w", channel, after, err)
	}

	messages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ReceivedMessage, error) {
		msg := domain.ReceivedMessage{Channel: channel}
		var (
			messageType string
			payload     []byte
		)
		if err := row.Scan(&msg.MessageNumber, &messageType, &msg.MessageTime, &payload); err != nil {
			return domain.ReceivedMessage{}, err
		}
		event, err := codec.Parse(messageType, payload)
		if err != nil {
			return domain.ReceivedMessage{}, fmt.Errorf("stored message #%d: %w", msg.MessageNumber, err)
		}
		msg.Event = event
		msg.MessageTime = msg.MessageTime.UTC()
		return msg, nil
	})
	if err != nil {
		return nil, fmt.Errorf("events after %s #%d: %w", channel, after, err)
	}
	return messages, nil
}
