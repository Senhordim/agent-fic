package store

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IdemState struct {
	Completed  bool
	StatusCode int
	Body       string
}

const idemClaimTTL = 60 * time.Second

// ClaimIdempotencyKey tenta reservar a chave. won=true significa que esta
// requisição deve executar o handler; won=false com Completed=true é replay.
// Conflitos (hash diferente, ou claim em andamento) retornam ErrConflict.
func ClaimIdempotencyKey(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, key string, requestHash []byte, now time.Time) (state IdemState, won bool, err error) {
	insert := `INSERT INTO idempotency_keys (household_id, key, request_hash, claimed_at)
	           VALUES ($1,$2,$3,$4)
	           ON CONFLICT (household_id, key) DO NOTHING`
	ct, err := pool.Exec(ctx, insert, householdID, key, requestHash, now)
	if err != nil {
		return IdemState{}, false, err
	}
	if ct.RowsAffected() == 1 {
		return IdemState{}, true, nil
	}

	var dbHash []byte
	var status *int
	var body *string
	var claimedAt time.Time
	err = pool.QueryRow(ctx,
		`SELECT request_hash, status_code, response_body, claimed_at
		   FROM idempotency_keys WHERE household_id = $1 AND key = $2`, householdID, key,
	).Scan(&dbHash, &status, &body, &claimedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// liberada entre o INSERT e o SELECT: tenta reservar mais uma vez
		ct2, err2 := pool.Exec(ctx, insert, householdID, key, requestHash, now)
		if err2 != nil {
			return IdemState{}, false, err2
		}
		if ct2.RowsAffected() == 1 {
			return IdemState{}, true, nil
		}
		return IdemState{}, false, ErrConflict
	}
	if err != nil {
		return IdemState{}, false, err
	}
	if !bytes.Equal(dbHash, requestHash) {
		return IdemState{}, false, ErrConflict
	}
	if status != nil {
		b := ""
		if body != nil {
			b = *body
		}
		return IdemState{Completed: true, StatusCode: *status, Body: b}, false, nil
	}
	if now.Sub(claimedAt) < idemClaimTTL {
		return IdemState{}, false, ErrConflict
	}
	// claim expirado: retoma
	ct3, err := pool.Exec(ctx,
		`UPDATE idempotency_keys SET request_hash = $3, claimed_at = $4
		  WHERE household_id = $1 AND key = $2 AND status_code IS NULL`,
		householdID, key, requestHash, now)
	if err != nil {
		return IdemState{}, false, err
	}
	if ct3.RowsAffected() == 1 {
		return IdemState{}, true, nil
	}
	return IdemState{}, false, ErrConflict
}

func CompleteIdempotencyKey(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, key string, status int, body string) error {
	_, err := pool.Exec(ctx,
		`UPDATE idempotency_keys SET status_code = $3, response_body = $4
		  WHERE household_id = $1 AND key = $2`, householdID, key, status, body)
	return err
}

func ReleaseIdempotencyKey(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, key string) error {
	_, err := pool.Exec(ctx,
		`DELETE FROM idempotency_keys WHERE household_id = $1 AND key = $2 AND status_code IS NULL`, householdID, key)
	return err
}
