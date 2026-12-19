package testutil

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/store"
)

func isTestDatabaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	name := strings.TrimPrefix(u.Path, "/")
	return strings.HasSuffix(name, "_test") && len(name) > len("_test")
}

// NewTestPool devolve um pool conectado ao banco de teste (TEST_DATABASE_URL),
// com migrações aplicadas e tabelas truncadas. Pula o teste se a variável não existir.
func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL não definido")
	}
	if !isTestDatabaseURL(dbURL) {
		t.Fatalf("TEST_DATABASE_URL deve apontar para um banco terminado em _test (recusado para proteger o banco de desenvolvimento)")
	}
	ctx := context.Background()
	pool, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	// Serializa testes que compartilham o banco entre pacotes: cada teste segura
	// um advisory lock exclusivo desde antes das migrações até o cleanup.
	lockConn, err := pool.Acquire(ctx)
	if err != nil {
		pool.Close()
		t.Fatalf("acquire lock conn: %v", err)
	}
	const lockKey int64 = 847362519
	if _, err := lockConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil {
		lockConn.Release()
		pool.Close()
		t.Fatalf("advisory lock: %v", err)
	}
	if err := store.Migrate(ctx, dbURL, "up"); err != nil {
		_, _ = lockConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		lockConn.Release()
		pool.Close()
		t.Fatalf("migrate up: %v", err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE households, users, sessions, invites, household_members,
		categories, bank_accounts, credit_cards, purchases, transactions, card_payments,
		future_incomes, debts, debt_balance_updates, idempotency_keys, alerts, health_score_snapshots, chat_threads, chat_messages, llm_usage RESTART IDENTITY CASCADE`); err != nil {
		_, _ = lockConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		lockConn.Release()
		pool.Close()
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(func() {
		_, _ = lockConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		lockConn.Release()
		pool.Close()
	})
	return pool
}
