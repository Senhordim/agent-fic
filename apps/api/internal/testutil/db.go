package testutil

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/store"
)

// NewTestPool devolve um pool conectado ao banco de teste (TEST_DATABASE_URL),
// com migrações aplicadas e tabelas truncadas. Pula o teste se a variável não existir.
func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definido")
	}
	ctx := context.Background()
	if err := store.Migrate(ctx, url, "up"); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := store.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE households, users, sessions, invites, household_members,
		categories, bank_accounts, credit_cards, purchases, transactions, card_payments,
		future_incomes, debts, debt_balance_updates, idempotency_keys, alerts, health_score_snapshots, chat_threads, chat_messages, llm_usage RESTART IDENTITY CASCADE`); err != nil {
		pool.Close()
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
