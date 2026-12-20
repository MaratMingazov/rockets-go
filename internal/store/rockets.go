package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MaratMingazov/rockets-go/internal/domain"
)

const rocketColumns = `channel, status, type, mission, speed, explosion_reason,
          launched_at, updated_at, last_applied_message_number`

func (s *Store) FindRocket(ctx context.Context, channel string) (domain.Rocket, error) {
	row := s.db.QueryRow(ctx,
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

	rows, err := s.db.Query(ctx, sql, args...)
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

func (s *Store) LockOrCreate(ctx context.Context, channel string) (domain.Rocket, error) {
	_, err := s.db.Exec(ctx,
		`INSERT INTO rockets (channel, status) VALUES ($1, $2) ON CONFLICT (channel) DO NOTHING`,
		channel, domain.StatusPending)
	if err != nil {
		return domain.Rocket{}, fmt.Errorf("lock rocket %s: %w", channel, err)
	}

	row := s.db.QueryRow(ctx,
		`SELECT `+rocketColumns+` FROM rockets WHERE channel = $1 FOR UPDATE`,
		channel)
	rocket, err := scanRocket(row)
	if err != nil {
		return domain.Rocket{}, fmt.Errorf("lock rocket %s: %w", channel, err)
	}
	return rocket, nil
}

func (s *Store) Update(ctx context.Context, r domain.Rocket) error {
	tag, err := s.db.Exec(ctx, `UPDATE rockets SET status = $2, type = $3, mission = $4, speed = $5, explosion_reason = $6, launched_at = $7, updated_at = $8, last_applied_message_number = $9 WHERE channel = $1`,
		r.Channel, r.Status, nullText(r.Type), nullText(r.Mission),
		pgtype.Int8{Int64: r.Speed, Valid: r.Status != domain.StatusPending},
		nullText(r.ExplosionReason), nullTime(r.LaunchedAt), nullTime(r.UpdatedAt),
		r.LastAppliedMessageNumber)
	if err != nil {
		return fmt.Errorf("update rocket %s: %w", r.Channel, err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("update rocket %s: rocket does not exist", r.Channel)
	}
	return nil
}

func nullText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func nullTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}
