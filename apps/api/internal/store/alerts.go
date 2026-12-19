package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Alert struct {
	ID          uuid.UUID
	HouseholdID uuid.UUID
	Type        string
	Severity    string
	Title       string
	Body        string
	Data        []byte
	DedupeKey   string
	Period      string
	ReadAt      *time.Time
	CreatedAt   time.Time
}

type AlertInput struct {
	Type      string
	Severity  string
	Title     string
	Body      string
	Data      any
	DedupeKey string
	Period    string
}

// InsertAlert insere um alerta com dedupe por (household, dedupe_key, period).
// Retorna true se inseriu; false se já existia.
func InsertAlert(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, in AlertInput, now time.Time) (bool, error) {
	data := []byte("{}")
	if in.Data != nil {
		raw, err := json.Marshal(in.Data)
		if err != nil {
			return false, err
		}
		data = raw
	}
	ct, err := pool.Exec(ctx,
		`INSERT INTO alerts (id, household_id, type, severity, title, body, data, dedupe_key, period, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT (household_id, dedupe_key, period) DO NOTHING`,
		uuid.New(), householdID, in.Type, in.Severity, in.Title, in.Body, data, in.DedupeKey, in.Period, now.UTC())
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

const alertSelect = `SELECT id, household_id, type, severity, title, body, data, dedupe_key, period, read_at, created_at FROM alerts`

func scanAlert(row pgx.Row) (Alert, error) {
	var a Alert
	err := row.Scan(&a.ID, &a.HouseholdID, &a.Type, &a.Severity, &a.Title, &a.Body, &a.Data, &a.DedupeKey, &a.Period, &a.ReadAt, &a.CreatedAt)
	return a, err
}

func ListAlerts(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, unreadOnly bool) ([]Alert, error) {
	q := alertSelect + " WHERE household_id = $1"
	if unreadOnly {
		q += " AND read_at IS NULL"
	}
	q += " ORDER BY created_at DESC, id DESC"
	rows, err := pool.Query(ctx, q, householdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Alert, 0)
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func CountUnreadAlerts(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) (int, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE household_id = $1 AND read_at IS NULL`, householdID).Scan(&n)
	return n, err
}

func MarkAlertRead(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, now time.Time) (Alert, error) {
	a, err := scanAlert(pool.QueryRow(ctx,
		alertSelect+` WHERE household_id = $1 AND id = $2`, householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Alert{}, ErrNotFound
	}
	if err != nil {
		return Alert{}, err
	}
	if a.ReadAt == nil {
		if _, err := pool.Exec(ctx, `UPDATE alerts SET read_at = $3 WHERE household_id = $1 AND id = $2 AND read_at IS NULL`, householdID, id, now.UTC()); err != nil {
			return Alert{}, err
		}
		t := now.UTC()
		a.ReadAt = &t
	}
	return a, nil
}

func MarkAllAlertsRead(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, now time.Time) (int64, error) {
	ct, err := pool.Exec(ctx, `UPDATE alerts SET read_at = $2 WHERE household_id = $1 AND read_at IS NULL`, householdID, now.UTC())
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}
