package domain_test

import (
	"testing"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

func TestNewPendingRocket(t *testing.T) {
	got := domain.NewPendingRocket("193270a9-c9cf-404a-8f83-838e71d9ae67")

	want := domain.Rocket{
		Channel: "193270a9-c9cf-404a-8f83-838e71d9ae67",
		Status:  domain.StatusPending,
	}
	if got != want {
		t.Errorf("NewPendingRocket() = %+v, want %+v", got, want)
	}
}
