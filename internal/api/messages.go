package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/MaratMingazov/rockets-go/internal/codec"
	"github.com/MaratMingazov/rockets-go/internal/domain"
)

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

func parseMessageRequest(body io.Reader) (domain.ReceivedMessage, error) {
	var req messageRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		return domain.ReceivedMessage{}, fmt.Errorf("malformed request body: %v", err)
	}
	m := req.Metadata

	channel, err := parseChannel(m.Channel)
	if err != nil {
		return domain.ReceivedMessage{}, err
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
		Channel:       channel,
		MessageNumber: m.MessageNumber,
		MessageTime:   m.MessageTime.UTC(),
		Event:         event,
	}, nil
}

type MessageReceiver interface {
	Receive(ctx context.Context, msg domain.ReceivedMessage) error
}

// maxMessageBytes limits the size of a POST /messages body.
const maxMessageBytes = 1 << 20 // 1 MiB

func (h *Handler) postMessage(w http.ResponseWriter, r *http.Request) {
	msg, err := parseMessageRequest(http.MaxBytesReader(w, r.Body, maxMessageBytes))
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.messages.Receive(r.Context(), msg); err != nil {
		log.Printf("receive message %s #%d: %v", msg.Channel, msg.MessageNumber, err)
		writeProblem(w, r, http.StatusInternalServerError, "Internal error")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
