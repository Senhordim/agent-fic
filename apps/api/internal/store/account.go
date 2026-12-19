package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DeleteUserAccount apaga o usuário em cascata. Se for dono de uma casa, a casa
// (e todos os dados/membros) também é apagada na mesma transação.
func DeleteUserAccount(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ownedHousehold uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT household_id FROM household_members WHERE user_id = $1 AND role = 'owner'`,
		userID).Scan(&ownedHousehold)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		if _, err := tx.Exec(ctx, `DELETE FROM households WHERE id = $1`, ownedHousehold); err != nil {
			return err
		}
	}
	ct, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}
