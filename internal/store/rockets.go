package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

const rocketColumns = `channel, status, type, mission, speed, explosion_reason,
          launched_at, updated_at, last_applied_message_number`

func (s *Store) FindRocket(ctx context.Context, channel string) (domain.Rocket, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+rocketColumns+` FROM rockets WHERE channel = $1 AND status <> $2`,
		channel, domain.StatusPending)

	rocket, err := scanRocket(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Rocket{}, fmt.Errorf("find rocket %s: %w", channel, domain.ErrRocketNotFound)
	}
	if err != nil {
		return domain.Rocket{}, fmt.Errorf("find rocket %s: %w", channel, err)
	}
	return rocket, nil
}

func scanRocket(row pgx.Row) (domain.Rocket, error) {
	var (
		r               domain.Rocket
		typ             pgtype.Text
		mission         pgtype.Text
		speed           pgtype.Int8
		explosionReason pgtype.Text
		launchedAt      pgtype.Timestamptz
		updatedAt       pgtype.Timestamptz
	)
	err := row.Scan(
		&r.Channel, &r.Status, &typ, &mission, &speed, &explosionReason,
		&launchedAt, &updatedAt, &r.LastAppliedMessageNumber,
	)
	if err != nil {
		return domain.Rocket{}, err
	}

	r.Type = typ.String
	r.Mission = mission.String
	r.Speed = speed.Int64
	r.ExplosionReason = explosionReason.String
	r.LaunchedAt = launchedAt.Time.UTC()
	r.UpdatedAt = updatedAt.Time.UTC()
	return r, nil
}
