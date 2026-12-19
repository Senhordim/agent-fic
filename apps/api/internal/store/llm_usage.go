package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertLLMUsage(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID, threadID *uuid.UUID, model string, inputTokens, outputTokens int, costUSD float64, latencyMs int, now time.Time) (uuid.UUID, error) {
	id := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO llm_usage (id, household_id, user_id, thread_id, model, input_tokens, output_tokens, cost_usd, latency_ms, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		id, householdID, userID, threadID, model, inputTokens, outputTokens, costUSD, latencyMs, now.UTC())
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func CountLLMUsageSince(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, since time.Time) (int, error) {
	var n int
	err := pool.QueryRow(ctx,
		`SELECT count(*) FROM llm_usage WHERE user_id = $1 AND created_at >= $2`, userID, since.UTC()).Scan(&n)
	return n, err
}

func LLMUsageSummary(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time) (calls, inputTokens, outputTokens int, costUSD float64, err error) {
	err = pool.QueryRow(ctx,
		`SELECT count(*), COALESCE(SUM(input_tokens), 0), COALESCE(SUM(output_tokens), 0), COALESCE(SUM(cost_usd), 0)
		   FROM llm_usage WHERE household_id = $1 AND created_at >= $2 AND created_at < $3`,
		householdID, from.UTC(), to.UTC()).Scan(&calls, &inputTokens, &outputTokens, &costUSD)
	return
}
