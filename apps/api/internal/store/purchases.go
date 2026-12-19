package store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type Purchase struct {
	ID                uuid.UUID
	HouseholdID       uuid.UUID
	CreditCardID      uuid.UUID
	CreditCardName    string
	Description       string
	CategoryID        uuid.UUID
	Category          Category
	TotalAmountCents  int64
	InstallmentsCount int
	PurchaseDate      time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type PurchaseInput struct {
	CreditCardID      uuid.UUID
	Description       string
	CategoryID        uuid.UUID
	TotalAmountCents  int64
	InstallmentsCount int
	PurchaseDate      time.Time
}

type PurchaseUpdate struct {
	CreditCardID      *uuid.UUID
	Description       *string
	CategoryID        *uuid.UUID
	TotalAmountCents  *int64
	InstallmentsCount *int
	PurchaseDate      *time.Time
}

type PurchaseFilter struct {
	From, To     *time.Time
	CreditCardID *uuid.UUID
	CategoryID   *uuid.UUID
	Search       string
	Limit        int
	Cursor       string
}

type InstallmentItem struct {
	PurchaseID        uuid.UUID
	Description       string
	Category          Category
	InstallmentNumber int
	InstallmentsCount int
	AmountCents       int64
	PurchaseDate      time.Time
}

type Invoice struct {
	ClosingDate      time.Time
	DueDate          time.Time
	TotalCents       int64
	PaidCents        int64
	OutstandingCents int64
	IsClosed         bool
	Items            []InstallmentItem
}

const purchaseSelect = `
SELECT p.id, p.household_id, p.credit_card_id, cc.name, p.description, p.category_id,
       c.name, c.kind, c.color, c.icon, c.archived_at, c.created_at,
       p.total_amount_cents, p.installments_count, p.purchase_date, p.created_at, p.updated_at
  FROM purchases p
  JOIN credit_cards cc ON cc.id = p.credit_card_id
  JOIN categories c ON c.id = p.category_id`

func scanPurchase(row pgx.Row) (Purchase, error) {
	var p Purchase
	var c Category
	err := row.Scan(&p.ID, &p.HouseholdID, &p.CreditCardID, &p.CreditCardName, &p.Description, &p.CategoryID,
		&c.Name, &c.Kind, &c.Color, &c.Icon, &c.ArchivedAt, &c.CreatedAt,
		&p.TotalAmountCents, &p.InstallmentsCount, &p.PurchaseDate, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return Purchase{}, err
	}
	c.ID = p.CategoryID
	c.HouseholdID = p.HouseholdID
	p.Category = c
	return p, nil
}

func GetPurchase(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) (Purchase, error) {
	p, err := scanPurchase(pool.QueryRow(ctx, purchaseSelect+" WHERE p.household_id = $1 AND p.id = $2", householdID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Purchase{}, ErrNotFound
	}
	return p, err
}

func ListPurchases(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, f PurchaseFilter) ([]Purchase, string, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	where := []string{"p.household_id = $1"}
	args := []any{householdID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.From != nil {
		add("p.purchase_date >= $%d::date", *f.From)
	}
	if f.To != nil {
		add("p.purchase_date <= $%d::date", *f.To)
	}
	if f.CreditCardID != nil {
		add("p.credit_card_id = $%d", *f.CreditCardID)
	}
	if f.CategoryID != nil {
		add("p.category_id = $%d", *f.CategoryID)
	}
	if f.Search != "" {
		add(`p.description ILIKE $%d ESCAPE '\'`, "%"+escapeLike(f.Search)+"%")
	}
	if f.Cursor != "" {
		d, c, i, err := DecodeCursor(f.Cursor)
		if err != nil {
			return nil, "", err
		}
		args = append(args, d, c, i)
		n := len(args)
		where = append(where, fmt.Sprintf("(p.purchase_date, p.created_at, p.id) < ($%d::date, $%d::timestamptz, $%d::uuid)", n-2, n-1, n))
	}
	q := purchaseSelect + " WHERE " + strings.Join(where, " AND ") +
		fmt.Sprintf(" ORDER BY p.purchase_date DESC, p.created_at DESC, p.id DESC LIMIT %d", limit+1)
	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := make([]Purchase, 0, limit+1)
	for rows.Next() {
		p, err := scanPurchase(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		out = out[:limit]
		last := out[len(out)-1]
		next = EncodeCursor(last.PurchaseDate, last.CreatedAt, last.ID)
	}
	return out, next, nil
}

func CreatePurchase(ctx context.Context, pool *pgxpool.Pool, householdID, createdBy uuid.UUID, in PurchaseInput) (Purchase, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO purchases (id, household_id, credit_card_id, description, category_id, total_amount_cents, installments_count, purchase_date, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		id, householdID, in.CreditCardID, in.Description, in.CategoryID, in.TotalAmountCents, in.InstallmentsCount, in.PurchaseDate, createdBy)
	if err != nil {
		return Purchase{}, err
	}
	return GetPurchase(ctx, pool, householdID, id)
}

func purchaseHasPaidInvoice(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, p Purchase) (bool, error) {
	var closingDay int
	err := pool.QueryRow(ctx,
		`SELECT closing_day FROM credit_cards WHERE household_id = $1 AND id = $2`,
		householdID, p.CreditCardID).Scan(&closingDay)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	for _, closing := range finance.PurchaseInvoiceClosings(p.PurchaseDate, closingDay, p.InstallmentsCount) {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM card_payments WHERE household_id = $1 AND credit_card_id = $2 AND closing_date = $3)`,
			householdID, p.CreditCardID, closing).Scan(&exists); err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

func UpdatePurchase(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID, up PurchaseUpdate) (Purchase, error) {
	p, err := GetPurchase(ctx, pool, householdID, id)
	if err != nil {
		return Purchase{}, err
	}
	if paid, err := purchaseHasPaidInvoice(ctx, pool, householdID, p); err != nil {
		return Purchase{}, err
	} else if paid {
		return Purchase{}, ErrPurchasePaid
	}
	if up.CreditCardID != nil {
		p.CreditCardID = *up.CreditCardID
	}
	if up.Description != nil {
		p.Description = *up.Description
	}
	if up.CategoryID != nil {
		p.CategoryID = *up.CategoryID
	}
	if up.TotalAmountCents != nil {
		p.TotalAmountCents = *up.TotalAmountCents
	}
	if up.InstallmentsCount != nil {
		p.InstallmentsCount = *up.InstallmentsCount
	}
	if up.PurchaseDate != nil {
		p.PurchaseDate = *up.PurchaseDate
	}
	_, err = pool.Exec(ctx,
		`UPDATE purchases
		    SET credit_card_id = $3, description = $4, category_id = $5, total_amount_cents = $6,
		        installments_count = $7, purchase_date = $8, updated_at = now()
		  WHERE household_id = $1 AND id = $2`,
		householdID, id, p.CreditCardID, p.Description, p.CategoryID, p.TotalAmountCents, p.InstallmentsCount, p.PurchaseDate)
	if err != nil {
		return Purchase{}, err
	}
	return GetPurchase(ctx, pool, householdID, id)
}

func DeletePurchase(ctx context.Context, pool *pgxpool.Pool, householdID, id uuid.UUID) error {
	p, err := GetPurchase(ctx, pool, householdID, id)
	if err != nil {
		return err
	}
	if paid, err := purchaseHasPaidInvoice(ctx, pool, householdID, p); err != nil {
		return err
	} else if paid {
		return ErrPurchasePaid
	}
	ct, err := pool.Exec(ctx, `DELETE FROM purchases WHERE household_id = $1 AND id = $2`, householdID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CardInvoices deriva as faturas de um cartão a partir das compras e pagamentos.
func CardInvoices(ctx context.Context, pool *pgxpool.Pool, householdID, cardID uuid.UUID, today time.Time) ([]Invoice, error) {
	card, err := GetCreditCard(ctx, pool, householdID, cardID)
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx,
		purchaseSelect+" WHERE p.household_id = $1 AND p.credit_card_id = $2", householdID, cardID)
	if err != nil {
		return nil, err
	}
	purchases := make([]Purchase, 0)
	for rows.Next() {
		p, err := scanPurchase(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		purchases = append(purchases, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	byClosing := map[string]*Invoice{}
	getInv := func(c time.Time) *Invoice {
		key := finance.FormatDate(c)
		if inv, ok := byClosing[key]; ok {
			return inv
		}
		inv := &Invoice{
			ClosingDate: c,
			DueDate:     finance.InvoiceDueDate(c, card.ClosingDay, card.DueDay),
			Items:       make([]InstallmentItem, 0),
		}
		byClosing[key] = inv
		return inv
	}

	for _, p := range purchases {
		amounts := finance.Installments(p.TotalAmountCents, p.InstallmentsCount)
		closings := finance.PurchaseInvoiceClosings(p.PurchaseDate, card.ClosingDay, p.InstallmentsCount)
		for i, closing := range closings {
			inv := getInv(closing)
			inv.TotalCents += amounts[i]
			inv.Items = append(inv.Items, InstallmentItem{
				PurchaseID:        p.ID,
				Description:       p.Description,
				Category:          p.Category,
				InstallmentNumber: i + 1,
				InstallmentsCount: p.InstallmentsCount,
				AmountCents:       amounts[i],
				PurchaseDate:      p.PurchaseDate,
			})
		}
	}

	paidBy := map[string]int64{}
	payRows, err := pool.Query(ctx,
		`SELECT closing_date, COALESCE(SUM(amount_cents), 0)
		   FROM card_payments WHERE household_id = $1 AND credit_card_id = $2
		  GROUP BY closing_date`, householdID, cardID)
	if err != nil {
		return nil, err
	}
	for payRows.Next() {
		var d time.Time
		var sum int64
		if err := payRows.Scan(&d, &sum); err != nil {
			payRows.Close()
			return nil, err
		}
		key := finance.FormatDate(d)
		paidBy[key] = sum
		if _, ok := byClosing[key]; !ok {
			if cd, perr := finance.ParseDate(key); perr == nil {
				getInv(cd)
			}
		}
	}
	if err := payRows.Err(); err != nil {
		payRows.Close()
		return nil, err
	}
	payRows.Close()

	// o ciclo corrente aparece sempre (mesmo sem itens/pagamentos)
	getInv(finance.InvoiceClosingDate(today, card.ClosingDay))

	out := make([]Invoice, 0, len(byClosing))
	for key, inv := range byClosing {
		inv.PaidCents = paidBy[key]
		inv.OutstandingCents = inv.TotalCents - inv.PaidCents
		if inv.OutstandingCents < 0 {
			inv.OutstandingCents = 0
		}
		inv.IsClosed = inv.ClosingDate.Before(today)
		out = append(out, *inv)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ClosingDate.Before(out[j].ClosingDate) })
	return out, nil
}
