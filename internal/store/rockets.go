package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func (s *Store) ListRockets(ctx context.Context, q domain.RocketQuery) ([]domain.Rocket, error) {
	column, err := sortColumn(q.Sort)
	if err != nil {
		return nil, err
	}
	direction, err := sortDirection(q.Order)
	if err != nil {
		return nil, err
	}

	conditions := []string{"status <> $1"}
	args := []any{domain.StatusPending}
	where := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if q.Status != "" {
		where("status = $%d", q.Status)
	}
	if q.MinSpeed != nil {
		where("speed >= $%d", *q.MinSpeed)
	}
	if q.MaxSpeed != nil {
		where("speed <= $%d", *q.MaxSpeed)
	}

	sql := `SELECT ` + rocketColumns + ` FROM rockets` +
		` WHERE ` + strings.Join(conditions, " AND ") +
		` ORDER BY ` + column + ` ` + direction + `, channel`

	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list rockets: %w", err)
	}
	defer rows.Close()

	var rockets []domain.Rocket
	for rows.Next() {
		r, err := scanRocket(rows)
		if err != nil {
			return nil, fmt.Errorf("list rockets: %w", err)
		}
		rockets = append(rockets, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list rockets: %w", err)
	}
	return rockets, nil
}

func sortColumn(field domain.SortField) (string, error) {
	switch field {
	case domain.SortBySpeed:
		return "speed", nil
	case domain.SortByType:
		return "type", nil
	case domain.SortByMission:
		return "mission", nil
	case domain.SortByStatus:
		return "status", nil
	case domain.SortByLaunchedAt:
		return "launched_at", nil
	default:
		return "", fmt.Errorf("unknown sort field %q", field)
	}
}

func sortDirection(order domain.SortOrder) (string, error) {
	switch order {
	case domain.OrderAsc:
		return "ASC", nil
	case domain.OrderDesc:
		return "DESC", nil
	default:
		return "", fmt.Errorf("unknown sort order %q", order)
	}
}
