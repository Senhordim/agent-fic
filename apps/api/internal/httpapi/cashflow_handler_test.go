package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type cashflowEventDTO struct {
	Date        string `json:"date"`
	Type        string `json:"type"`
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
	CountsAs    string `json:"counts_as"`
}

type cashflowDTO struct {
	Days                 int     `json:"days"`
	From                 string  `json:"from"`
	To                   string  `json:"to"`
	StartingBalanceCents int64   `json:"starting_balance_cents"`
	EndingBalanceCents   int64   `json:"ending_balance_cents"`
	LowestBalanceCents   int64   `json:"lowest_balance_cents"`
	LowestBalanceDate    string  `json:"lowest_balance_date"`
	FirstNegativeDate    *string `json:"first_negative_date"`
	Buckets              []struct {
		Date          string `json:"date"`
		IncomesCents  int64  `json:"incomes_cents"`
		OutflowsCents int64  `json:"outflows_cents"`
		BalanceCents  int64  `json:"balance_cents"`
	} `json:"buckets"`
	Events []cashflowEventDTO `json:"events"`
}

func getCashflow(t *testing.T, h http.Handler, cookie *http.Cookie, q string) cashflowDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/cashflow"+q, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET cashflow%s = %d %s", q, rec.Code, rec.Body.String())
	}
	var out cashflowDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode cashflow: %v", err)
	}
	return out
}

func TestCashflowEventsAndBuckets(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")

	// cartão fecha dia 10, vence dia 15 → compra de 2026-12-11 cai na fatura 2027-01-10 (vence 2027-01-15)
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 15})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 30000, "installments_count": 1, "purchase_date": "2026-12-11"})
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Bônus", "amount_cents": 20000, "expected_on": "2026-12-25", "category_id": outros, "recurrence": "once"})
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Atrasada", "amount_cents": 5000, "expected_on": "2026-12-10", "category_id": outros, "recurrence": "once"})
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Mensal", "amount_cents": 30000, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "monthly"})
	createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida 1", "kind": "loan", "outstanding_balance_cents": 100000, "installment_amount_cents": 20000, "installments_remaining": 2, "due_day": 5})
	createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida 2", "kind": "loan", "outstanding_balance_cents": 15000, "installment_amount_cents": 20000, "installments_remaining": 5, "due_day": 10})

	cf := getCashflow(t, h, cookie, "?days=30")
	if cf.Days != 30 || cf.From != "2026-12-19" || cf.To != "2027-01-17" {
		t.Fatalf("janela = days %d %s..%s", cf.Days, cf.From, cf.To)
	}
	if len(cf.Buckets) != 30 || cf.Buckets[0].Date != "2026-12-19" || cf.Buckets[29].Date != "2027-01-17" {
		t.Fatalf("buckets = %d, first=%s last=%s", len(cf.Buckets), cf.Buckets[0].Date, cf.Buckets[len(cf.Buckets)-1].Date)
	}

	wantEvents := []cashflowEventDTO{
		{Date: "2026-12-19", Type: "future_income", Description: "Entrada prevista: Atrasada", AmountCents: 5000, CountsAs: "income"},
		{Date: "2026-12-20", Type: "future_income", Description: "Entrada prevista: Mensal", AmountCents: 30000, CountsAs: "income"},
		{Date: "2026-12-25", Type: "future_income", Description: "Entrada prevista: Bônus", AmountCents: 20000, CountsAs: "income"},
		{Date: "2027-01-05", Type: "debt_installment", Description: "Parcela dívida: Dívida 1", AmountCents: 20000, CountsAs: "outflow"},
		{Date: "2027-01-10", Type: "debt_installment", Description: "Parcela dívida: Dívida 2", AmountCents: 15000, CountsAs: "outflow"},
		{Date: "2027-01-15", Type: "card_invoice", Description: "Fatura Cartão 10/01", AmountCents: 30000, CountsAs: "outflow"},
	}
	if len(cf.Events) != len(wantEvents) {
		t.Fatalf("eventos = %d, want %d: %+v", len(cf.Events), len(wantEvents), cf.Events)
	}
	for i, w := range wantEvents {
		if cf.Events[i] != w {
			t.Errorf("evento[%d] = %+v, want %+v", i, cf.Events[i], w)
		}
	}

	if cf.StartingBalanceCents != 100000 || cf.EndingBalanceCents != 90000 {
		t.Errorf("start=%d end=%d, want 100000/90000", cf.StartingBalanceCents, cf.EndingBalanceCents)
	}
	if cf.LowestBalanceCents != 90000 || cf.LowestBalanceDate != "2027-01-15" {
		t.Errorf("lowest=%d em %s, want 90000 em 2027-01-15", cf.LowestBalanceCents, cf.LowestBalanceDate)
	}
	if cf.FirstNegativeDate != nil {
		t.Errorf("first_negative_date = %v, want null", *cf.FirstNegativeDate)
	}
	byDate := map[string]int{}
	for i, b := range cf.Buckets {
		byDate[b.Date] = i
	}
	checks := []struct {
		date         string
		incomes, out int64
		balance      int64
	}{
		{"2026-12-19", 5000, 0, 105000},
		{"2026-12-20", 30000, 0, 135000},
		{"2026-12-25", 20000, 0, 155000},
		{"2027-01-05", 0, 20000, 135000},
		{"2027-01-10", 0, 15000, 120000},
		{"2027-01-15", 0, 30000, 90000},
		{"2027-01-17", 0, 0, 90000},
	}
	for _, c := range checks {
		i, ok := byDate[c.date]
		if !ok {
			t.Fatalf("bucket %s ausente", c.date)
		}
		b := cf.Buckets[i]
		if b.IncomesCents != c.incomes || b.OutflowsCents != c.out || b.BalanceCents != c.balance {
			t.Errorf("bucket %s = %+v, want incomes=%d outflows=%d balance=%d", c.date, b, c.incomes, c.out, c.balance)
		}
	}
}

func TestCashflowNegativeBalance(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 100000, "installment_amount_cents": 50000, "due_day": 25})

	cf := getCashflow(t, h, cookie, "")
	if cf.FirstNegativeDate == nil || *cf.FirstNegativeDate != "2026-12-25" {
		t.Fatalf("first_negative_date = %v, want 2026-12-25", cf.FirstNegativeDate)
	}
	if cf.LowestBalanceCents != -50000 || cf.LowestBalanceDate != "2026-12-25" {
		t.Errorf("lowest=%d em %s, want -50000 em 2026-12-25", cf.LowestBalanceCents, cf.LowestBalanceDate)
	}
	if cf.EndingBalanceCents != -50000 {
		t.Errorf("ending = %d, want -50000", cf.EndingBalanceCents)
	}
}

func TestCashflowMonthlyFutureIncome(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Mensal", "amount_cents": 1000, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "monthly"})

	cf := getCashflow(t, h, cookie, "?days=60")
	if cf.Days != 60 || cf.From != "2026-12-19" || cf.To != "2027-02-16" {
		t.Fatalf("janela = %+v", cf)
	}
	if len(cf.Events) != 2 || cf.Events[0].Date != "2026-12-20" || cf.Events[1].Date != "2027-01-20" {
		t.Fatalf("eventos mensais = %+v", cf.Events)
	}
	if cf.EndingBalanceCents != 2000 {
		t.Errorf("ending = %d, want 2000", cf.EndingBalanceCents)
	}
}

func TestCashflowDebtWithoutInstallmentIgnored(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	createDebtAPI(t, h, cookie, map[string]any{"name": "Sem parcela", "kind": "loan", "outstanding_balance_cents": 50000, "due_day": 5})
	createDebtAPI(t, h, cookie, map[string]any{"name": "Sem vencimento", "kind": "loan", "outstanding_balance_cents": 50000, "installment_amount_cents": 1000})

	cf := getCashflow(t, h, cookie, "")
	if len(cf.Events) != 0 {
		t.Errorf("eventos = %+v, want vazio", cf.Events)
	}
	if cf.EndingBalanceCents != cf.StartingBalanceCents {
		t.Errorf("saldo final deveria igualar inicial")
	}
}

func TestCashflowValidationAndHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	bad, _ := do(t, h, http.MethodGet, "/v1/cashflow?days=45", nil, cookie)
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Errorf("days=45 = %d %s, want 400 validation_error", bad.Code, bad.Body.String())
	}
	if cf := getCashflow(t, h, cookie, "?days=90"); len(cf.Buckets) != 90 {
		t.Errorf("days=90 buckets = %d", len(cf.Buckets))
	}

	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	rec, _ := do(t, h, http.MethodGet, "/v1/cashflow", nil, cookieNoHouse)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("sem casa = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
}
