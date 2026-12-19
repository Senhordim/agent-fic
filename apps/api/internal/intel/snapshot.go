package intel

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

// Snapshot é a fotografia financeira da casa num instante: fluxo do mês,
// insumos do score e saúde financeira, todos calculados uma única vez e
// compartilhados pela Home, Alertas e tools do agente (via endpoints).
type Snapshot struct {
	ComputedAt time.Time
	Today      time.Time
	MonthFirst time.Time
	MonthLast  time.Time
	MonthFlow  store.FlowBreakdown
	Inputs     ScoreInputs
	Health     HealthScoreResult
}

// MonthFlow é a porta única para o fluxo realizado de um intervalo.
func MonthFlow(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time) (store.FlowBreakdown, error) {
	return store.FlowBetween(ctx, pool, householdID, from, to)
}

// SnapshotFor monta o snapshot financeiro consistente para o instante now.
func SnapshotFor(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, now time.Time) (Snapshot, error) {
	today := finance.Today(now)
	monthFirst, monthLast := finance.MonthRange(today)
	flow, err := MonthFlow(ctx, pool, householdID, monthFirst, monthLast)
	if err != nil {
		return Snapshot{}, err
	}
	inputs, err := ScoreInputsFor(ctx, pool, householdID, today)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		ComputedAt: now.UTC(),
		Today:      today,
		MonthFirst: monthFirst,
		MonthLast:  monthLast,
		MonthFlow:  flow,
		Inputs:     inputs,
		Health:     healthScoreFromInputs(inputs, now),
	}, nil
}
