package intel

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
)

func brl(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	reais := cents / 100
	rest := cents % 100
	s := strconv.FormatInt(reais, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	out := "R$ " + b.String() + "," + fmt.Sprintf("%02d", rest)
	if neg {
		out = "-" + out
	}
	return out
}

func dateBR(d time.Time) string { return d.Format("02/01/2006") }

func pctBR(ratio float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(ratio*100, 'f', 1, 64), ".", ",") + "%"
}

func latestSnapshotBefore(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, period string) (int, string, bool, error) {
	var score int
	var band string
	err := pool.QueryRow(ctx,
		`SELECT score, band FROM health_score_snapshots
		  WHERE household_id = $1 AND period < $2 ORDER BY period DESC LIMIT 1`, householdID, period,
	).Scan(&score, &band)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, err
	}
	return score, band, true, nil
}

func upsertSnapshot(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, period string, score int, band string, now time.Time) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO health_score_snapshots (household_id, period, score, band, computed_at)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (household_id, period) DO UPDATE
		   SET score = EXCLUDED.score, band = EXCLUDED.band, computed_at = EXCLUDED.computed_at`,
		householdID, period, score, band, now.UTC())
	return err
}

func periodOf(d time.Time) string { return finance.FormatDate(d)[:7] }

// Evaluate roda todas as regras de alerta para um household, grava os alertas novos
// (dedupe por household/dedupe_key/period) e atualiza o snapshot mensal do score.
// É idempotente: chamadas repetidas no mesmo período não duplicam alertas.
func Evaluate(ctx context.Context, pool *pgxpool.Pool, householdID uuid.UUID, now time.Time) (int, error) {
	today := finance.Today(now)
	period := periodOf(today)
	monthFirst, monthLast := finance.MonthRange(today)
	inserted := 0

	add := func(in store.AlertInput) error {
		ok, err := store.InsertAlert(ctx, pool, householdID, in, now)
		if err != nil {
			return err
		}
		if ok {
			inserted++
		}
		return nil
	}

	// --- Regras 1 e 2: faturas fechando em breve / vencidas ---
	cards, err := store.ListCreditCards(ctx, pool, householdID, false)
	if err != nil {
		return inserted, err
	}
	for _, c := range cards {
		invs, err := store.CardInvoices(ctx, pool, householdID, c.ID, today)
		if err != nil {
			return inserted, err
		}
		for _, inv := range invs {
			if inv.OutstandingCents <= 0 {
				continue
			}
			closing := finance.FormatDate(inv.ClosingDate)
			if !inv.ClosingDate.Before(today) && !inv.ClosingDate.After(today.AddDate(0, 0, 3)) {
				if err := add(store.AlertInput{
					Type: "invoice_closing_soon", Severity: "warning",
					Title:     "Fatura fecha em breve",
					Body:      fmt.Sprintf("A fatura do cartão %s fecha em %s e tem %s em aberto.", c.Name, dateBR(inv.ClosingDate), brl(inv.OutstandingCents)),
					Data:      map[string]any{"card_id": c.ID, "closing_date": closing, "outstanding_cents": inv.OutstandingCents},
					DedupeKey: "invoice_closing:" + c.ID.String() + ":" + closing, Period: closing,
				}); err != nil {
					return inserted, err
				}
			}
			if inv.DueDate.Before(today) {
				if err := add(store.AlertInput{
					Type: "invoice_overdue", Severity: "critical",
					Title:     "Fatura vencida",
					Body:      fmt.Sprintf("A fatura do cartão %s venceu em %s e tem %s em aberto.", c.Name, dateBR(inv.DueDate), brl(inv.OutstandingCents)),
					Data:      map[string]any{"card_id": c.ID, "closing_date": closing, "due_date": finance.FormatDate(inv.DueDate), "outstanding_cents": inv.OutstandingCents},
					DedupeKey: "invoice_overdue:" + c.ID.String() + ":" + closing, Period: closing,
				}); err != nil {
					return inserted, err
				}
			}
		}
	}

	// --- Regra 6: limite do cartão >= 80% ---
	for _, c := range cards {
		if c.LimitCents > 0 && c.UsedCents*100 >= c.LimitCents*80 {
			ratio := float64(c.UsedCents) / float64(c.LimitCents)
			if err := add(store.AlertInput{
				Type: "card_limit_high", Severity: "warning",
				Title:     "Limite do cartão quase no fim",
				Body:      fmt.Sprintf("O cartão %s está com %s de %s usados (%s).", c.Name, brl(c.UsedCents), brl(c.LimitCents), pctBR(ratio)),
				Data:      map[string]any{"card_id": c.ID, "used_cents": c.UsedCents, "limit_cents": c.LimitCents},
				DedupeKey: "card_limit_high:" + c.ID.String(), Period: period,
			}); err != nil {
				return inserted, err
			}
		}
	}

	// --- Insumos para regras 3, 4 e 8 ---
	inputs, err := ScoreInputsFor(ctx, pool, householdID, today)
	if err != nil {
		return inserted, err
	}

	// --- Regra 3: comprometimento de renda ---
	if inputs.HasIncome {
		minCard := finance.MinCardPayment(inputs.CardOutstandingCents)
		ratio := float64(inputs.MonthlyDebtInstallmentsCents+minCard) / float64(inputs.MonthlyIncomeCents)
		if ratio > 0.50 {
			if err := add(store.AlertInput{
				Type: "income_commitment_critical", Severity: "critical",
				Title:     "Comprometimento de renda crítico",
				Body:      fmt.Sprintf("Parcelas de dívidas e pagamento mínimo das faturas comprometem %s da renda mensal.", pctBR(ratio)),
				Data:      map[string]any{"ratio": ratio, "monthly_income_cents": inputs.MonthlyIncomeCents},
				DedupeKey: "income_commitment_critical", Period: period,
			}); err != nil {
				return inserted, err
			}
		} else if ratio > 0.30 {
			if err := add(store.AlertInput{
				Type: "income_commitment_high", Severity: "warning",
				Title:     "Comprometimento de renda alto",
				Body:      fmt.Sprintf("Parcelas de dívidas e pagamento mínimo das faturas comprometem %s da renda mensal.", pctBR(ratio)),
				Data:      map[string]any{"ratio": ratio, "monthly_income_cents": inputs.MonthlyIncomeCents},
				DedupeKey: "income_commitment_high", Period: period,
			}); err != nil {
				return inserted, err
			}
		}

		// --- Regra 8: queda de faixa do score + snapshot mensal ---
		sc := finance.Score(inputs.ScoreInputs)
		if sc.HasData {
			prevScore, prevBand, hasPrev, err := latestSnapshotBefore(ctx, pool, householdID, period)
			if err != nil {
				return inserted, err
			}
			if hasPrev && finance.BandRank(sc.Band) < finance.BandRank(prevBand) {
				if err := add(store.AlertInput{
					Type: "score_band_drop", Severity: "warning",
					Title:     "Sua saúde financeira piorou",
					Body:      fmt.Sprintf("O score caiu de %d (%s) para %d (%s) em relação ao último mês.", prevScore, prevBand, sc.Score, sc.Band),
					Data:      map[string]any{"previous_score": prevScore, "previous_band": prevBand, "score": sc.Score, "band": sc.Band},
					DedupeKey: "score_band_drop", Period: period,
				}); err != nil {
					return inserted, err
				}
			}
			if err := upsertSnapshot(ctx, pool, householdID, period, sc.Score, sc.Band, now); err != nil {
				return inserted, err
			}
		}
	}

	// --- Regra 4: fluxo de caixa negativo em 30 dias ---
	cf, err := Cashflow(ctx, pool, householdID, today, 30)
	if err != nil {
		return inserted, err
	}
	if cf.FirstNegativeDate != nil {
		firstNeg := *cf.FirstNegativeDate
		currentBalanceNegative := cf.StartingBalanceCents < 0
		negativeToday := !firstNeg.After(today)
		sev := "warning"
		if negativeToday || !firstNeg.After(today.AddDate(0, 0, 7)) {
			sev = "critical"
		}
		in := store.AlertInput{
			Type: "negative_cashflow", Severity: sev,
			DedupeKey: "negative_cashflow", Period: period,
			Data: map[string]any{
				"first_negative_date":   finance.FormatDate(firstNeg),
				"lowest_balance_cents":  cf.LowestBalanceCents,
				"current_balance_cents": cf.StartingBalanceCents,
				"currently_negative":    negativeToday,
			},
		}
		switch {
		case currentBalanceNegative:
			in.Title = "Sua conta está negativa"
			in.Body = fmt.Sprintf("O saldo total das contas está em %s. Evite novos gastos e priorize receitas.", brl(cf.StartingBalanceCents))
		case negativeToday:
			in.Title = "Sua conta fica negativa hoje"
			in.Body = fmt.Sprintf("Os compromissos de hoje deixam o saldo negativo (menor saldo %s em %s).", brl(cf.LowestBalanceCents), dateBR(cf.LowestBalanceDate))
		default:
			in.Title = "Saldo pode ficar negativo"
			in.Body = fmt.Sprintf("A projeção indica saldo negativo a partir de %s (menor saldo %s em %s).", dateBR(firstNeg), brl(cf.LowestBalanceCents), dateBR(cf.LowestBalanceDate))
		}
		if err := add(in); err != nil {
			return inserted, err
		}
	}

	// --- Regra 5: gasto de categoria acima do padrão ---
	cats, err := store.ListCategories(ctx, pool, householdID, "expense", true)
	if err != nil {
		return inserted, err
	}
	catName := make(map[uuid.UUID]string, len(cats))
	for _, c := range cats {
		catName[c.ID] = c.Name
	}
	monthSpend := map[uuid.UUID]int64{}
	prevTotal := map[uuid.UUID]int64{}
	for i := 3; i >= 0; i-- {
		first := finance.AddMonths(monthFirst, -i)
		_, last := finance.MonthRange(first)
		to := last
		if i == 0 {
			to = today
		}
		txRows, err := pool.Query(ctx,
			`SELECT t.category_id, COALESCE(SUM(t.amount_cents),0) FROM transactions t
			  WHERE t.household_id = $1 AND t.kind = 'expense' AND t.category_id IS NOT NULL AND t.debt_id IS NULL
			    AND `+store.NonFlowCondition("t")+`
			    AND t.occurred_on BETWEEN $2::date AND $3::date GROUP BY t.category_id`, householdID, first, to)
		if err != nil {
			return inserted, err
		}
		for txRows.Next() {
			var cid uuid.UUID
			var sum int64
			if err := txRows.Scan(&cid, &sum); err != nil {
				txRows.Close()
				return inserted, err
			}
			if i == 0 {
				monthSpend[cid] += sum
			} else {
				prevTotal[cid] += sum
			}
		}
		if err := txRows.Err(); err != nil {
			txRows.Close()
			return inserted, err
		}
		txRows.Close()

		pRows, err := pool.Query(ctx,
			`SELECT category_id, COALESCE(SUM(total_amount_cents),0) FROM purchases
			  WHERE household_id = $1 AND purchase_date BETWEEN $2::date AND $3::date GROUP BY category_id`, householdID, first, to)
		if err != nil {
			return inserted, err
		}
		for pRows.Next() {
			var cid uuid.UUID
			var sum int64
			if err := pRows.Scan(&cid, &sum); err != nil {
				pRows.Close()
				return inserted, err
			}
			if i == 0 {
				monthSpend[cid] += sum
			} else {
				prevTotal[cid] += sum
			}
		}
		if err := pRows.Err(); err != nil {
			pRows.Close()
			return inserted, err
		}
		pRows.Close()
	}
	for cid, cur := range monthSpend {
		avg := prevTotal[cid] / 3
		name := catName[cid]
		if strings.EqualFold(strings.TrimSpace(name), "Outros") || strings.EqualFold(strings.TrimSpace(name), "Outros ganhos") {
			continue
		}
		if avg > 0 && cur > 10000 && float64(cur) > 1.5*float64(avg) {
			if err := add(store.AlertInput{
				Type: "category_spike", Severity: "info",
				Title:     "Gasto acima do padrão",
				Body:      fmt.Sprintf("Os gastos com %s neste mês (%s) estão acima de 150%% da média dos últimos 3 meses (%s).", name, brl(cur), brl(avg)),
				Data:      map[string]any{"category_id": cid, "current_cents": cur, "average_cents": avg},
				DedupeKey: "category_spike:" + cid.String(), Period: period,
			}); err != nil {
				return inserted, err
			}
		}
	}

	// --- Categorização: movimentos sem categoria (nulos ou categoria "Outros") ---
	uncategorized, err := store.CountUncategorizedMovements(ctx, pool, householdID, monthFirst, monthLast)
	if err != nil {
		return inserted, err
	}
	if uncategorized > 0 {
		noun := "movimentos"
		if uncategorized == 1 {
			noun = "movimento"
		}
		if err := add(store.AlertInput{
			Type: "uncategorized_movements", Severity: "info",
			Title:     fmt.Sprintf("%d %s sem categoria", uncategorized, noun),
			Body:      "Categorize seus lançamentos para melhorar alertas e relatórios.",
			Data:      map[string]any{"count": uncategorized},
			DedupeKey: "uncategorized_movements", Period: period,
		}); err != nil {
			return inserted, err
		}
	}

	// --- Regra 7: entrada futura atrasada (> 3 dias) ---
	fis, err := store.ListFutureIncomes(ctx, pool, householdID, "expected")
	if err != nil {
		return inserted, err
	}
	for _, f := range fis {
		if f.ExpectedOn.AddDate(0, 0, 3).Before(today) {
			if err := add(store.AlertInput{
				Type: "future_income_overdue", Severity: "warning",
				Title:     "Entrada futura atrasada",
				Body:      fmt.Sprintf("A entrada prevista “%s” (%s) estava prevista para %s e ainda não foi recebida.", f.Description, brl(f.AmountCents), dateBR(f.ExpectedOn)),
				Data:      map[string]any{"future_income_id": f.ID, "expected_on": finance.FormatDate(f.ExpectedOn)},
				DedupeKey: "future_income_overdue:" + f.ID.String(), Period: finance.FormatDate(f.ExpectedOn),
			}); err != nil {
				return inserted, err
			}
		}
	}

	// --- Regra 9: dívida com due_day vencido e sem pagamento no mês ---
	debts, err := store.ListDebts(ctx, pool, householdID, "active")
	if err != nil {
		return inserted, err
	}
	for _, d := range debts {
		if d.DueDay == nil || *d.DueDay >= today.Day() {
			continue
		}
		var paid bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM transactions
			   WHERE household_id = $1 AND debt_id = $2 AND occurred_on BETWEEN $3::date AND $4::date)`,
			householdID, d.ID, monthFirst, monthLast).Scan(&paid); err != nil {
			return inserted, err
		}
		if !paid {
			if err := add(store.AlertInput{
				Type: "debt_overdue", Severity: "critical",
				Title:     "Parcela de dívida vencida",
				Body:      fmt.Sprintf("A dívida %s venceu no dia %d e não teve pagamento registrado neste mês.", d.Name, *d.DueDay),
				Data:      map[string]any{"debt_id": d.ID, "due_day": *d.DueDay, "outstanding_balance_cents": d.OutstandingBalanceCents},
				DedupeKey: "debt_overdue:" + d.ID.String(), Period: period,
			}); err != nil {
				return inserted, err
			}
		}
	}

	return inserted, nil
}

// RunJobs executa Evaluate para todos os households. Erros por household não
// interrompem os demais; o primeiro erro é devolvido ao final.
func RunJobs(ctx context.Context, pool *pgxpool.Pool, now time.Time) (households int, inserted int, firstErr error) {
	rows, err := pool.Query(ctx, `SELECT id FROM households ORDER BY id`)
	if err != nil {
		return 0, 0, err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, 0, err
	}
	rows.Close()

	for _, id := range ids {
		n, err := Evaluate(ctx, pool, id, now)
		households++
		inserted += n
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return households, inserted, firstErr
}
