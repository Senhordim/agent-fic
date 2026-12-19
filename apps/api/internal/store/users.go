package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           uuid.UUID
	Email        string
	Name         string
	PasswordHash string
	CreatedAt    time.Time
}

func CreateUser(ctx context.Context, pool *pgxpool.Pool, email, name, passwordHash string) (User, error) {
	u := User{ID: uuid.New(), Email: email, Name: name, PasswordHash: passwordHash}
	err := pool.QueryRow(ctx,
		`INSERT INTO users (id, email, name, password_hash) VALUES ($1,$2,$3,$4) RETURNING created_at`,
		u.ID, u.Email, u.Name, u.PasswordHash,
	).Scan(&u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	return u, nil
}

func GetUserByEmail(ctx context.Context, pool *pgxpool.Pool, email string) (User, error) {
	return getUser(ctx, pool, `SELECT id, email, name, password_hash, created_at FROM users WHERE email = $1`, email)
}

func GetUserByID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (User, error) {
	return getUser(ctx, pool, `SELECT id, email, name, password_hash, created_at FROM users WHERE id = $1`, id)
}

func getUser(ctx context.Context, pool *pgxpool.Pool, query string, arg any) (User, error) {
	var u User
	err := pool.QueryRow(ctx, query, arg).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return u, nil
}

func GetHouseholdName(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID) (string, error) {
	var name string
	err := pool.QueryRow(ctx, `SELECT name FROM households WHERE id = $1`, householdID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// UpdatePasswordAndRevokeSessions troca o hash da senha e invalida todas as sessões
// do usuário (o handler cria uma sessão nova para manter o usuário logado).
func UpdatePasswordAndRevokeSessions(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, newHash string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ct, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, newHash)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
