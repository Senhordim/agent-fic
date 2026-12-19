package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Category struct {
	ID          uuid.UUID
	HouseholdID uuid.UUID
	Name        string
	Kind        string
	Color       string
	Icon        string
	ArchivedAt  *time.Time
	CreatedAt   time.Time
}

type CategoryUpdate struct {
	Name     *string
	Color    *string
	Icon     *string
	Archived *bool
}

func scanCategory(row pgx.Row) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.HouseholdID, &c.Name, &c.Kind, &c.Color, &c.Icon, &c.ArchivedAt, &c.CreatedAt)
	return c, err
}

func ListCategories(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, kind string, includeArchived bool) ([]Category, error) {
	q := `SELECT id, household_id, name, kind, color, icon, archived_at, created_at
	        FROM categories WHERE household_id = $1`
	args := []any{householdID}
	if kind != "" {
		args = append(args, kind)
		q += fmt.Sprintf(" AND kind = $%d", len(args))
	}
	if !includeArchived {
		q += " AND archived_at IS NULL"
	}
	q += " ORDER BY kind, lower(name)"

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func GetCategory(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (Category, error) {
	row := pool.QueryRow(ctx,
		`SELECT id, household_id, name, kind, color, icon, archived_at, created_at
		   FROM categories WHERE household_id = $1 AND id = $2`, householdID, id)
	c, err := scanCategory(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return c, err
}

func CreateCategory(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, name, kind, color, icon string) (Category, error) {
	c := Category{ID: uuid.New(), HouseholdID: householdID, Name: name, Kind: kind, Color: color, Icon: icon}
	err := pool.QueryRow(ctx,
		`INSERT INTO categories (id, household_id, name, kind, color, icon)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING created_at`,
		c.ID, c.HouseholdID, c.Name, c.Kind, c.Color, c.Icon,
	).Scan(&c.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Category{}, ErrDuplicate
		}
		return Category{}, err
	}
	return c, nil
}

func UpdateCategory(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up CategoryUpdate) (Category, error) {
	c, err := GetCategory(ctx, pool, householdID, id)
	if err != nil {
		return Category{}, err
	}
	if up.Name != nil {
		c.Name = *up.Name
	}
	if up.Color != nil {
		c.Color = *up.Color
	}
	if up.Icon != nil {
		c.Icon = *up.Icon
	}
	if up.Archived != nil {
		if *up.Archived {
			if c.ArchivedAt == nil {
				now := time.Now().UTC()
				c.ArchivedAt = &now
			}
		} else {
			c.ArchivedAt = nil
		}
	}
	_, err = pool.Exec(ctx,
		`UPDATE categories SET name = $3, color = $4, icon = $5, archived_at = $6
		  WHERE household_id = $1 AND id = $2`,
		householdID, id, c.Name, c.Color, c.Icon, c.ArchivedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Category{}, ErrDuplicate
		}
		return Category{}, err
	}
	return c, nil
}

func DeleteCategory(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM categories WHERE household_id = $1 AND id = $2`, householdID, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrInUse
		}
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// FindCategoryByNameKind busca uma categoria da casa por nome (case-insensitive) e kind.
func FindCategoryByNameKind(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, name, kind string) (uuid.UUID, error) {
	var id uuid.UUID
	err := pool.QueryRow(ctx,
		`SELECT id FROM categories WHERE household_id = $1 AND kind = $2 AND lower(name) = lower($3)
		  ORDER BY archived_at IS NULL DESC, created_at ASC LIMIT 1`, householdID, kind, name).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return id, err
}
