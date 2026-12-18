package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionInfo struct {
	SessionID   uuid.UUID
	UserID      uuid.UUID
	HouseholdID *uuid.UUID
	Role        string
	ExpiresAt   time.Time
}

func CreateSession(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO sessions (id, token_hash, user_id, expires_at) VALUES ($1,$2,$3,$4)`,
		uuid.New(), tokenHash, userID, expiresAt)
	return err
}

func GetSessionByTokenHash(ctx context.Context, pool *pgxpool.Pool, tokenHash []byte, now time.Time) (SessionInfo, error) {
	var info SessionInfo
	err := pool.QueryRow(ctx,
		`SELECT s.id, s.user_id, s.expires_at, hm.household_id, COALESCE(hm.role, '')
		   FROM sessions s
		   LEFT JOIN household_members hm ON hm.user_id = s.user_id
		  WHERE s.token_hash = $1 AND s.expires_at > $2`,
		tokenHash, now,
	).Scan(&info.SessionID, &info.UserID, &info.ExpiresAt, &info.HouseholdID, &info.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionInfo{}, ErrNotFound
	}
	if err != nil {
		return SessionInfo{}, err
	}
	return info, nil
}

func DeleteSessionByTokenHash(ctx context.Context, pool *pgxpool.Pool, tokenHash []byte) error {
	_, err := pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func ExtendSession(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, expiresAt time.Time) error {
	ct, err := pool.Exec(ctx, `UPDATE sessions SET expires_at = $2 WHERE id = $1`, sessionID, expiresAt)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
