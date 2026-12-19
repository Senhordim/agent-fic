package intel

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

type SpendingItem struct {
	Category         store.Category
	TotalCents       int64
	PreviousAvgCents int64
	ChangePct        *float64
	SharePct         float64
}

func sumByCategory(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time, dst map[uuid.UUID]int64) error {
	rows, err := pool.Query(ctx,
		`SELECT t.category_id, COALESCE(SUM(t.amount_cents), 0) FROM transactions t
		  WHERE t.household_id = $1 AND t.kind = 'expense' AND t.category_id IS NOT NULL AND t.debt_id IS NULL
		    AND `+store.NonFlowCondition("t")+`
		    AND t.occurred_on BETWEEN $2::date AND $3::date GROUP BY t.category_id`, householdID, from, to)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid uuid.UUID
		var sum int64
		if err := rows.Scan(&cid, &sum); err != nil {
			rows.Close()
			return err
		}
		dst[cid] += sum
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	pRows, err := pool.Query(ctx,
		`SELECT category_id, COALESCE(SUM(total_amount_cents), 0) FROM purchases
		  WHERE household_id = $1 AND purchase_date BETWEEN $2::date AND $3::date GROUP BY category_id`, householdID, from, to)
	if err != nil {
		return err
	}
	for pRows.Next() {
		var cid uuid.UUID
		var sum int64
		if err := pRows.Scan(&cid, &sum); err != nil {
			pRows.Close()
			return err
		}
		dst[cid] += sum
	}
	if err := pRows.Err(); err != nil {
		pRows.Close()
		return err
	}
	pRows.Close()
	return nil
}

// SpendingByCategory devolve gastos por categoria no período [from,to], com média
// dos 3 meses completos anteriores ao mês de from e variação percentual.
func SpendingByCategory(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, from, to time.Time) ([]SpendingItem, int64, error) {
	cur := map[uuid.UUID]int64{}
	if err := sumByCategory(ctx, pool, householdID, from, to, cur); err != nil {
		return nil, 0, err
	}
	prevTotal := map[uuid.UUID]int64{}
	prevMonths := map[uuid.UUID]int{}
	monthFirst, _ := finance.MonthRange(from)
	for i := 1; i <= 3; i++ {
		first := finance.AddMonths(monthFirst, -i)
		_, last := finance.MonthRange(first)
		monthTotals := map[uuid.UUID]int64{}
		if err := sumByCategory(ctx, pool, householdID, first, last, monthTotals); err != nil {
			return nil, 0, err
		}
		for cid, v := range monthTotals {
			if v > 0 {
				prevMonths[cid]++
				prevTotal[cid] += v
			}
		}
	}

	if len(cur) == 0 {
		return make([]SpendingItem, 0), 0, nil
	}

	cats, err := store.ListCategories(ctx, pool, householdID, "expense", true)
	if err != nil {
		return nil, 0, err
	}
	byID := make(map[uuid.UUID]store.Category, len(cats))
	for _, c := range cats {
		byID[c.ID] = c
	}

	var total int64
	for _, v := range cur {
		total += v
	}

	items := make([]SpendingItem, 0, len(cur))
	for cid, v := range cur {
		if v <= 0 {
			continue
		}
		divisor := int64(prevMonths[cid])
		if divisor < 1 {
			divisor = 1
		}
		avg := prevTotal[cid] / divisor
		var change *float64
		if avg > 0 {
			pct := math.Round((float64(v-avg)/float64(avg))*1000) / 10
			change = &pct
		}
		share := 0.0
		if total > 0 {
			share = math.Round((float64(v)/float64(total))*1000) / 10
		}
		items = append(items, SpendingItem{
			Category: byID[cid], TotalCents: v, PreviousAvgCents: avg, ChangePct: change, SharePct: share,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].TotalCents != items[j].TotalCents {
			return items[i].TotalCents > items[j].TotalCents
		}
		return items[i].Category.Name < items[j].Category.Name
	})
	return items, total, nil
}
