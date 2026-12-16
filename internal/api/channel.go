package api

import (
	"fmt"

	"github.com/google/uuid"
)

func parseChannel(s string) (string, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return "", fmt.Errorf("%q must be a UUID, was %q", "channel", s)
	}
	return id.String(), nil
}
