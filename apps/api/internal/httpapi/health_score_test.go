package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type healthScoreDTO struct {
	Status       string `json:"status"`
	Score        *int   `json:"score"`
	Band         string `json:"band"`
	ScoreVersion string `json:"score_version"`
	ComputedAt   string `json:"computed_at"`
	Components   []struct {
		Key         string  `json:"key"`
		Label       string  `json:"label"`
		Weight      int     `json:"weight"`
		Score       int     `json:"score"`
		Value       float64 `json:"value"`
		HasData     bool    `json:"has_data"`
		Explanation string  `json:"explanation"`
	} `json:"components"`
	Inputs *struct {
		MonthlyIncomeCents           int64  `json:"monthly_income_cents"`
		IncomeSource                 string `json:"income_source"`
		MonthlyExpenseCents          int64  `json:"monthly_expense_cents"`
		MonthlyDebtInstallmentsCents int64  `json:"monthly_debt_installments_cents"`
		MinCardPaymentCents          int64  `json:"min_card_payment_cents"`
		CardOutstandingCents         int64  `json:"card_outstanding_cents"`
		DebtOutstandingCents         int64  `json:"debt_outstanding_cents"`
		BalanceTotalCents            int64  `json:"balance_total_cents"`
	} `json:"inputs"`
	Missing []string `json:"missing"`
}

func fixedNow() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }

func getHealthScore(t *testing.T, h http.Handler, cookie *http.Cookie) healthScoreDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/health-score", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET health-score = %d %s", rec.Code, rec.Body.String())
	}
	var out healthScoreDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode health-score: %v", err)
	}
	return out
}

func TestHealthScoreInsufficientData(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	hs := getHealthScore(t, h, cookie)
	if hs.Status != "insufficient_data" {
		t.Fatalf("status = %q, want insufficient_data", hs.Status)
	}
	if hs.Score != nil {
		t.Errorf("score deveria ser omitido, veio %d", *hs.Score)
	}
	if len(hs.Missing) == 0 || hs.Missing[0] == "" {
		t.Errorf("missing deveria explicar o que falta: %+v", hs.Missing)
	}
	if hs.ScoreVersion != "v1" || hs.ComputedAt == "" {
		t.Errorf("score_version/computed_at ausentes: %+v", hs)
	}
}

func TestHealthScoreWithHistory(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 300000})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 600000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 150000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID})
	createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 120000, "installment_amount_cents": 10000})

	hs := getHealthScore(t, h, cookie)
	if hs.Status != "ok" || hs.Score == nil {
		t.Fatalf("status = %q score = %v", hs.Status, hs.Score)
	}
	if *hs.Score != 100 {
		t.Errorf("score = %d, want 100 (%+v)", *hs.Score, hs.Components)
	}
	if hs.Band != "saudavel" {
		t.Errorf("band = %q, want saudavel", hs.Band)
	}
	if len(hs.Components) != 4 {
		t.Fatalf("components = %d, want 4", len(hs.Components))
	}
	byKey := map[string]int{}
	for _, c := range hs.Components {
		byKey[c.Key] = c.Score
		if c.Label == "" || c.Explanation == "" || c.Weight == 0 {
			t.Errorf("componente incompleto: %+v", c)
		}
	}
	if byKey["comprometimento_renda"] != 100 || byKey["folga_mensal"] != 100 || byKey["liquidez"] != 100 || byKey["peso_dividas"] != 98 {
		t.Errorf("scores por componente = %+v", byKey)
	}
	in := hs.Inputs
	if in == nil {
		t.Fatal("inputs ausente")
	}
	if in.MonthlyIncomeCents != 600000 || in.IncomeSource != "history" || in.MonthlyExpenseCents != 150000 ||
		in.MonthlyDebtInstallmentsCents != 10000 || in.MinCardPaymentCents != 0 ||
		in.CardOutstandingCents != 0 || in.DebtOutstandingCents != 120000 || in.BalanceTotalCents != 750000 {
		t.Errorf("inputs = %+v", in)
	}
}

func TestHealthScoreFutureIncomesFallback(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 60000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID})
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Freela 1", "amount_cents": 100000, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "once"})
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Freela 2", "amount_cents": 200000, "expected_on": "2026-12-28", "category_id": outros, "recurrence": "once"})

	hs := getHealthScore(t, h, cookie)
	if hs.Status != "ok" || hs.Score == nil {
		t.Fatalf("status = %q score = %v", hs.Status, hs.Score)
	}
	if hs.Inputs == nil || hs.Inputs.MonthlyIncomeCents != 300000 || hs.Inputs.IncomeSource != "future_incomes" {
		t.Errorf("inputs = %+v", hs.Inputs)
	}
	// Sem dívidas/cartões, os componentes de dívida ficam sem dados.
	byKey := map[string]bool{}
	for _, c := range hs.Components {
		byKey[c.Key] = c.HasData
	}
	if byKey["comprometimento_renda"] || byKey["peso_dividas"] {
		t.Errorf("componentes de dívida deveriam ficar sem dados: %+v", hs.Components)
	}
}

func TestHealthScoreNoDataComponents(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 500000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 500000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID})

	hs := getHealthScore(t, h, cookie)
	if hs.Status != "ok" || hs.Score == nil {
		t.Fatalf("status = %q score = %v", hs.Status, hs.Score)
	}
	if *hs.Score != 15 {
		t.Errorf("score = %d, want 15 (%+v)", *hs.Score, hs.Components)
	}
	if len(hs.Components) != 4 {
		t.Fatalf("components = %d, want 4", len(hs.Components))
	}
	byKey := map[string]struct {
		hasData bool
		score   int
	}{}
	for _, c := range hs.Components {
		byKey[c.Key] = struct {
			hasData bool
			score   int
		}{c.HasData, c.Score}
	}
	if byKey["comprometimento_renda"].hasData || byKey["peso_dividas"].hasData {
		t.Errorf("componentes de dívida deveriam ficar sem dados: %+v", hs.Components)
	}
	if !byKey["folga_mensal"].hasData || !byKey["liquidez"].hasData {
		t.Errorf("folga/liquidez deveriam ter dados: %+v", hs.Components)
	}
}

func TestHealthScoreAllNoData(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Freela", "amount_cents": 300000, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "once"})

	hs := getHealthScore(t, h, cookie)
	if hs.Status != "insufficient_data" || hs.Score != nil {
		t.Fatalf("status = %q score = %v, want insufficient_data", hs.Status, hs.Score)
	}
	if len(hs.Missing) == 0 || hs.Missing[0] == "" {
		t.Errorf("missing deveria explicar o que falta: %+v", hs.Missing)
	}
}

func TestHealthScoreNoHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "semcasa@example.com")
	rec, _ := do(t, h, http.MethodGet, "/v1/health-score", nil, cookie)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Fatalf("sem casa = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
}
