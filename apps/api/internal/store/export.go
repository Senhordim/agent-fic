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

// HouseholdExport contém todos os dados da casa em JSON, sem hashes/segredos.
type HouseholdExport struct {
	Version              int             `json:"version"`
	ExportedAt           string          `json:"exported_at"`
	Household            json.RawMessage `json:"household"`
	Members              json.RawMessage `json:"members"`
	Categories           json.RawMessage `json:"categories"`
	CategoryRules        json.RawMessage `json:"category_rules"`
	BankAccounts         json.RawMessage `json:"bank_accounts"`
	Transactions         json.RawMessage `json:"transactions"`
	CreditCards          json.RawMessage `json:"credit_cards"`
	Purchases            json.RawMessage `json:"purchases"`
	CardPayments         json.RawMessage `json:"card_payments"`
	FutureIncomes        json.RawMessage `json:"future_incomes"`
	Debts                json.RawMessage `json:"debts"`
	DebtBalanceUpdates   json.RawMessage `json:"debt_balance_updates"`
	Alerts               json.RawMessage `json:"alerts"`
	HealthScoreSnapshots json.RawMessage `json:"health_score_snapshots"`
	ChatThreads          json.RawMessage `json:"chat_threads"`
	ChatMessages         json.RawMessage `json:"chat_messages"`
	LLMUsage             json.RawMessage `json:"llm_usage"`
}

// ExportHousehold monta o JSON completo da casa (todas as listas filtradas por household_id).
func ExportHousehold(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID, now time.Time) (HouseholdExport, error) {
	out := HouseholdExport{Version: 1, ExportedAt: now.UTC().Format(time.RFC3339)}

	var householdRaw []byte
	if err := pool.QueryRow(ctx,
		`SELECT json_build_object('id', id, 'name', name, 'created_at', created_at)
		   FROM households WHERE id = $1`, householdID).Scan(&householdRaw); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return HouseholdExport{}, ErrNotFound
		}
		return HouseholdExport{}, err
	}
	out.Household = json.RawMessage(householdRaw)

	type listQuery struct {
		dst   *json.RawMessage
		query string
	}
	queries := []listQuery{
		{&out.Members, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT u.id, u.name, u.email, hm.role, hm.joined_at
			  FROM household_members hm JOIN users u ON u.id = hm.user_id
			 WHERE hm.household_id = $1
			 ORDER BY (hm.role = 'owner') DESC, hm.joined_at ASC, u.id ASC) t`},
		{&out.Categories, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, name, kind, color, icon, archived_at, created_at
			  FROM categories WHERE household_id = $1 ORDER BY kind, name, id) t`},
		{&out.CategoryRules, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, kind, match_key, category_id, created_at, updated_at
			  FROM category_rules WHERE household_id = $1 ORDER BY created_at, id) t`},
		{&out.BankAccounts, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, name, institution, type, initial_balance_cents, archived_at, created_at, updated_at
			  FROM bank_accounts WHERE household_id = $1 ORDER BY created_at, id) t`},
		{&out.Transactions, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, kind, amount_cents, occurred_on, description, category_id, bank_account_id,
			       transfer_group_id, card_payment_id, future_income_id, debt_id, created_by, created_at, updated_at
			  FROM transactions WHERE household_id = $1 ORDER BY occurred_on DESC, created_at DESC, id) t`},
		{&out.CreditCards, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, name, issuer, limit_cents, closing_day, due_day, payment_account_id, archived_at, created_at, updated_at
			  FROM credit_cards WHERE household_id = $1 ORDER BY created_at, id) t`},
		{&out.Purchases, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, credit_card_id, description, category_id, total_amount_cents, installments_count,
			       purchase_date, created_by, created_at, updated_at
			  FROM purchases WHERE household_id = $1 ORDER BY purchase_date DESC, created_at DESC, id) t`},
		{&out.CardPayments, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, credit_card_id, closing_date, bank_account_id, amount_cents, paid_on, created_by, created_at
			  FROM card_payments WHERE household_id = $1 ORDER BY paid_on DESC, created_at DESC, id) t`},
		{&out.FutureIncomes, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, description, amount_cents, expected_on, category_id, recurrence, status,
			       received_transaction_id, created_by, created_at, updated_at
			  FROM future_incomes WHERE household_id = $1 ORDER BY expected_on, created_at, id) t`},
		{&out.Debts, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, name, creditor, kind, outstanding_balance_cents, interest_rate_monthly_bps,
			       installment_amount_cents, installments_remaining, due_day, status, notes, created_at, updated_at
			  FROM debts WHERE household_id = $1 ORDER BY created_at, id) t`},
		{&out.DebtBalanceUpdates, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT u.id, u.debt_id, u.previous_balance_cents, u.new_balance_cents, u.note, u.created_at
			  FROM debt_balance_updates u JOIN debts d ON d.id = u.debt_id
			 WHERE d.household_id = $1 ORDER BY u.created_at, u.id) t`},
		{&out.Alerts, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, type, severity, title, body, data, dedupe_key, period, read_at, created_at
			  FROM alerts WHERE household_id = $1 ORDER BY created_at DESC, id) t`},
		{&out.HealthScoreSnapshots, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT period, score, band, computed_at
			  FROM health_score_snapshots WHERE household_id = $1 ORDER BY period, computed_at) t`},
	}
	for _, q := range queries {
		var raw []byte
		if err := pool.QueryRow(ctx, q.query, householdID).Scan(&raw); err != nil {
			return HouseholdExport{}, err
		}
		if len(raw) == 0 {
			raw = []byte("[]")
		}
		*q.dst = json.RawMessage(raw)
	}
	personalQueries := []struct {
		dst   *json.RawMessage
		query string
	}{
		{&out.ChatThreads, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, user_id, title, created_at, updated_at
			  FROM chat_threads WHERE household_id = $1 AND user_id = $2 ORDER BY created_at, id) t`},
		{&out.ChatMessages, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT m.id, m.thread_id, m.message_id, m.seq, m.role, m.parts, m.created_at
			  FROM chat_messages m JOIN chat_threads ct ON ct.id = m.thread_id
			 WHERE ct.household_id = $1 AND ct.user_id = $2 ORDER BY ct.created_at, m.seq, m.id) t`},
		{&out.LLMUsage, `SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (
			SELECT id, user_id, thread_id, model, input_tokens, output_tokens, cost_usd, latency_ms, created_at
			  FROM llm_usage WHERE household_id = $1 AND user_id = $2 ORDER BY created_at, id) t`},
	}
	for _, q := range personalQueries {
		var raw []byte
		if err := pool.QueryRow(ctx, q.query, householdID, userID).Scan(&raw); err != nil {
			return HouseholdExport{}, err
		}
		if len(raw) == 0 {
			raw = []byte("[]")
		}
		*q.dst = json.RawMessage(raw)
	}
	return out, nil
}
