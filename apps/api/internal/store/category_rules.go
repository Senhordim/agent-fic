package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRule struct {
	ID          uuid.UUID
	HouseholdID uuid.UUID
	Kind        string
	MatchKey    string
	CategoryID  uuid.UUID
	Category    *Category
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const categoryRuleSelect = `SELECT r.id, r.household_id, r.kind, r.match_key, r.category_id,
       c.name, c.kind, c.color, c.icon, c.archived_at, c.created_at,
       r.created_at, r.updated_at
  FROM category_rules r
  JOIN categories c ON c.id = r.category_id`

func scanCategoryRule(row pgx.Row) (CategoryRule, error) {
	var r CategoryRule
	var cName, cKind, cColor, cIcon string
	var cArchived *time.Time
	var cCreated time.Time
	err := row.Scan(&r.ID, &r.HouseholdID, &r.Kind, &r.MatchKey, &r.CategoryID,
		&cName, &cKind, &cColor, &cIcon, &cArchived, &cCreated,
		&r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return CategoryRule{}, err
	}
	r.Category = &Category{
		ID: r.CategoryID, HouseholdID: r.HouseholdID, Name: cName, Kind: cKind,
		Color: cColor, Icon: cIcon, ArchivedAt: cArchived, CreatedAt: cCreated,
	}
	return r, nil
}

func ListCategoryRules(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, kind string) ([]CategoryRule, error) {
	q := categoryRuleSelect + ` WHERE r.household_id = $1`
	args := []any{householdID}
	if kind != "" {
		q += ` AND r.kind = $2`
		args = append(args, kind)
	}
	q += ` ORDER BY r.updated_at DESC, r.id DESC`
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CategoryRule, 0)
	for rows.Next() {
		r, err := scanCategoryRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func UpsertCategoryRule(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, kind, matchKey string, categoryID uuid.UUID, now time.Time) (CategoryRule, error) {
	var id uuid.UUID
	err := pool.QueryRow(ctx,
		`INSERT INTO category_rules (id, household_id, kind, match_key, category_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$6)
		 ON CONFLICT (household_id, kind, match_key)
		 DO UPDATE SET category_id = EXCLUDED.category_id, updated_at = EXCLUDED.updated_at
		 RETURNING id`,
		uuid.New(), householdID, kind, matchKey, categoryID, now.UTC(),
	).Scan(&id)
	if err != nil {
		return CategoryRule{}, err
	}
	return scanCategoryRule(pool.QueryRow(ctx,
		categoryRuleSelect+` WHERE r.household_id = $1 AND r.id = $2`, householdID, id))
}

func DeleteCategoryRule(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM category_rules WHERE household_id = $1 AND id = $2`, householdID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// FindCategoryRule devolve a regra pela chave de favorecido (kind + match_key),
// ou ErrNotFound quando não existe.
func FindCategoryRule(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, kind, matchKey string) (CategoryRule, error) {
	r, err := scanCategoryRule(pool.QueryRow(ctx,
		categoryRuleSelect+` WHERE r.household_id = $1 AND r.kind = $2 AND r.match_key = $3`,
		householdID, kind, matchKey))
	if errors.Is(err, pgx.ErrNoRows) {
		return CategoryRule{}, ErrNotFound
	}
	return r, err
}
