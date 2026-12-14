package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/MaratMingazov/rockets-go/internal/codec"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

// messageRequest is the body of POST /messages.
type messageRequest struct {
	Metadata messageMetadata `json:"metadata"`
	Message  json.RawMessage `json:"message"`
}

type messageMetadata struct {
	Channel       string    `json:"channel"`
	MessageNumber int64     `json:"messageNumber"`
	MessageTime   time.Time `json:"messageTime"`
	MessageType   string    `json:"messageType"`
}

// parseMessageRequest reads the body of POST /messages, validates it and
// converts it into a domain message. Every error it returns is the client's fault.
func parseMessageRequest(body io.Reader) (domain.ReceivedMessage, error) {
	var req messageRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return domain.ReceivedMessage{}, fmt.Errorf("malformed request body: %v", err)
	}
	m := req.Metadata

	channel, err := uuid.Parse(m.Channel)
	if err != nil {
		return domain.ReceivedMessage{}, fmt.Errorf("%q must be a UUID, was %q", "channel", m.Channel)
	}
	if m.MessageNumber < 1 {
		return domain.ReceivedMessage{}, fmt.Errorf("%q must be at least 1, was %d", "messageNumber", m.MessageNumber)
	}
	if m.MessageTime.IsZero() {
		return domain.ReceivedMessage{}, errors.New(`"messageTime" is missing or null`)
	}
	event, err := codec.Parse(m.MessageType, req.Message)
	if err != nil {
		return domain.ReceivedMessage{}, err
	}

	return domain.ReceivedMessage{
		Channel:       channel.String(),
		MessageNumber: m.MessageNumber,
		MessageTime:   m.MessageTime.UTC(),
		Event:         event,
	}, nil
}
