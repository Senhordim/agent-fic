package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type Household struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
}

type Member struct {
	UserID   uuid.UUID
	Name     string
	Email    string
	Role     string
	JoinedAt time.Time
}

// ResetHousehold apaga todos os dados da casa (contas, cartões, lançamentos,
// dívidas, alertas, conversas, uso etc.), preserva id/nome/criada_em e os
// membros com seus papéis, e recria as categorias padrão.
func ResetHousehold(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var name string
	var createdAt time.Time
	err = tx.QueryRow(ctx, `SELECT name, created_at FROM households WHERE id = $1 FOR UPDATE`, householdID).
		Scan(&name, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	type memberRow struct {
		userID   uuid.UUID
		role     string
		joinedAt time.Time
	}
	memberRows, err := tx.Query(ctx,
		`SELECT user_id, role, joined_at FROM household_members WHERE household_id = $1`, householdID)
	if err != nil {
		return err
	}
	members := make([]memberRow, 0)
	for memberRows.Next() {
		var m memberRow
		if err := memberRows.Scan(&m.userID, &m.role, &m.joinedAt); err != nil {
			memberRows.Close()
			return err
		}
		members = append(members, m)
	}
	if err := memberRows.Err(); err != nil {
		memberRows.Close()
		return err
	}
	memberRows.Close()

	// Delete em cascata remove todos os dados e vínculos da casa.
	if _, err := tx.Exec(ctx, `DELETE FROM households WHERE id = $1`, householdID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO households (id, name, created_at) VALUES ($1,$2,$3)`, householdID, name, createdAt); err != nil {
		return err
	}
	for _, m := range members {
		if _, err := tx.Exec(ctx,
			`INSERT INTO household_members (household_id, user_id, role, joined_at) VALUES ($1,$2,$3,$4)`,
			householdID, m.userID, m.role, m.joinedAt); err != nil {
			return err
		}
	}
	for _, dc := range finance.DefaultCategories {
		if _, err := tx.Exec(ctx,
			`INSERT INTO categories (id, household_id, name, kind, color, icon) VALUES ($1,$2,$3,$4,$5,$6)`,
			uuid.New(), householdID, dc.Name, dc.Kind, dc.Color, dc.Icon); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func CreateHouseholdWithOwner(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, name string) (Household, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Household{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	h := Household{ID: uuid.New(), Name: name}
	if err := tx.QueryRow(ctx,
		`INSERT INTO households (id, name) VALUES ($1,$2) RETURNING created_at`, h.ID, h.Name,
	).Scan(&h.CreatedAt); err != nil {
		return Household{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO household_members (household_id, user_id, role) VALUES ($1,$2,'owner')`, h.ID, userID,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Household{}, ErrAlreadyInHousehold
		}
		return Household{}, err
	}
	for _, dc := range finance.DefaultCategories {
		if _, err := tx.Exec(ctx,
			`INSERT INTO categories (id, household_id, name, kind, color, icon) VALUES ($1,$2,$3,$4,$5,$6)`,
			uuid.New(), h.ID, dc.Name, dc.Kind, dc.Color, dc.Icon); err != nil {
			return Household{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Household{}, err
	}
	return h, nil
}

func GetCurrentHousehold(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (Household, string, []Member, error) {
	var h Household
	var role string
	err := pool.QueryRow(ctx,
		`SELECT h.id, h.name, h.created_at, hm.role
		   FROM household_members hm
		   JOIN households h ON h.id = hm.household_id
		  WHERE hm.user_id = $1`, userID,
	).Scan(&h.ID, &h.Name, &h.CreatedAt, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Household{}, "", nil, ErrNotFound
	}
	if err != nil {
		return Household{}, "", nil, err
	}

	rows, err := pool.Query(ctx,
		`SELECT u.id, u.name, u.email, hm.role, hm.joined_at
		   FROM household_members hm
		   JOIN users u ON u.id = hm.user_id
		  WHERE hm.household_id = $1
		  ORDER BY (hm.role = 'owner') DESC, hm.joined_at ASC, u.id ASC`, h.ID)
	if err != nil {
		return Household{}, "", nil, err
	}
	defer rows.Close()

	members := make([]Member, 0)
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.Role, &m.JoinedAt); err != nil {
			return Household{}, "", nil, err
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return Household{}, "", nil, err
	}
	return h, role, members, nil
}

func CreateInvite(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy uuid.UUID, codeHash []byte, expiresAt time.Time) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO invites (id, household_id, code_hash, created_by, expires_at) VALUES ($1,$2,$3,$4,$5)`,
		uuid.New(), householdID, codeHash, createdBy, expiresAt)
	return err
}

func AcceptInvite(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, codeHash []byte, now time.Time) (Household, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Household{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var inviteID, householdID uuid.UUID
	var expiresAt time.Time
	var usedAt *time.Time
	err = tx.QueryRow(ctx,
		`SELECT id, household_id, expires_at, used_at FROM invites WHERE code_hash = $1 FOR UPDATE`, codeHash,
	).Scan(&inviteID, &householdID, &expiresAt, &usedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Household{}, ErrInviteInvalid
	}
	if err != nil {
		return Household{}, err
	}
	if usedAt != nil {
		return Household{}, ErrInviteInvalid
	}
	if !expiresAt.After(now) {
		return Household{}, ErrInviteExpired
	}

	if _, err := tx.Exec(ctx, `UPDATE invites SET used_at = $2, used_by = $3 WHERE id = $1`, inviteID, now, userID); err != nil {
		return Household{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO household_members (household_id, user_id, role) VALUES ($1,$2,'member')`, householdID, userID,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Household{}, ErrAlreadyInHousehold
		}
		return Household{}, err
	}

	var h Household
	if err := tx.QueryRow(ctx, `SELECT id, name, created_at FROM households WHERE id = $1`, householdID).
		Scan(&h.ID, &h.Name, &h.CreatedAt); err != nil {
		return Household{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Household{}, err
	}
	return h, nil
}

func RemoveMember(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM household_members WHERE household_id = $1 AND user_id = $2`, householdID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func DeleteHousehold(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM households WHERE id = $1`, householdID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
