package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"agentfic/api/internal/testutil"
)

type simTimelineDTO struct {
	Month             int   `json:"month"`
	TotalBalanceCents int64 `json:"total_balance_cents"`
	InterestCents     int64 `json:"interest_cents"`
	PaidCents         int64 `json:"paid_cents"`
}

type simDebtDTO struct {
	DebtID             string `json:"debt_id"`
	Name               string `json:"name"`
	PayoffMonth        int    `json:"payoff_month"`
	TotalInterestCents int64  `json:"total_interest_cents"`
	TotalPaidCents     int64  `json:"total_paid_cents"`
}

type simStrategyDTO struct {
	Strategy           string           `json:"strategy"`
	Order              []string         `json:"order"`
	Months             int              `json:"months"`
	TotalInterestCents int64            `json:"total_interest_cents"`
	TotalPaidCents     int64            `json:"total_paid_cents"`
	Unpayable          bool             `json:"unpayable"`
	Timeline           []simTimelineDTO `json:"timeline"`
	Debts              []simDebtDTO     `json:"debts"`
}

type simulateResponseDTO struct {
	Assumptions    []string                  `json:"assumptions"`
	Alert          *string                   `json:"alert"`
	ExtraRequested int64                     `json:"extra_monthly_cents_requested"`
	ExtraUsed      int64                     `json:"extra_monthly_cents_used"`
	Strategies     map[string]simStrategyDTO `json:"strategies"`
	Comparison     struct {
		BestByTotalInterest string `json:"best_by_total_interest"`
		BestByMonths        string `json:"best_by_months"`
		InterestSavedCents  int64  `json:"interest_saved_cents"`
	} `json:"comparison"`
}

func postSimulate(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) simulateResponseDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/debt-strategies/simulate", body, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("simulate = %d %s", rec.Code, rec.Body.String())
	}
	var out simulateResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode simulate: %v", err)
	}
	return out
}

func TestSimulateAvalancheVsSnowball(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	caro := createDebtAPI(t, h, cookie, map[string]any{"name": "Caro", "kind": "loan", "outstanding_balance_cents": 100000, "interest_rate_monthly_bps": 1000, "installment_amount_cents": 15000})
	barato := createDebtAPI(t, h, cookie, map[string]any{"name": "Barato", "kind": "loan", "outstanding_balance_cents": 50000, "interest_rate_monthly_bps": 200, "installment_amount_cents": 10000})

	res := postSimulate(t, h, cookie, map[string]any{"strategy": "avalanche", "extra_monthly_cents": 0})
	if res.Alert != nil {
		t.Errorf("alert = %q, want null", *res.Alert)
	}
	if res.Assumptions == nil || len(res.Assumptions) != 0 {
		t.Errorf("assumptions = %#v, want []", res.Assumptions)
	}
	if res.ExtraRequested != 0 || res.ExtraUsed != 0 {
		t.Errorf("extra = %d/%d", res.ExtraRequested, res.ExtraUsed)
	}
	av, okAv := res.Strategies["avalanche"]
	sn, okSn := res.Strategies["snowball"]
	if !okAv || !okSn {
		t.Fatalf("strategies = %v", res.Strategies)
	}
	if _, hasCustom := res.Strategies["custom"]; hasCustom {
		t.Error("custom não deveria estar presente sem custom_order")
	}
	if len(av.Order) != 2 || av.Order[0] != caro.ID || av.Order[1] != barato.ID {
		t.Errorf("ordem avalanche = %v, want [%s %s]", av.Order, caro.ID, barato.ID)
	}
	if len(sn.Order) != 2 || sn.Order[0] != barato.ID || sn.Order[1] != caro.ID {
		t.Errorf("ordem snowball = %v, want [%s %s]", sn.Order, barato.ID, caro.ID)
	}
	if av.Unpayable || sn.Unpayable {
		t.Fatalf("não deveriam ser impagáveis")
	}
	if av.Strategy != "avalanche" || sn.Strategy != "snowball" {
		t.Errorf("strategy fields = %q/%q", av.Strategy, sn.Strategy)
	}
	if av.TotalInterestCents > sn.TotalInterestCents {
		t.Errorf("juros avalanche (%d) > snowball (%d)", av.TotalInterestCents, sn.TotalInterestCents)
	}
	if res.Comparison.BestByTotalInterest != "avalanche" {
		t.Errorf("best_by_total_interest = %q, want avalanche", res.Comparison.BestByTotalInterest)
	}
	if len(av.Timeline) != av.Months || len(av.Debts) != 2 || av.Debts[0].Name == "" {
		t.Errorf("timeline/debts inconsistentes: %+v / %+v", av.Timeline, av.Debts)
	}
	if res.Comparison.InterestSavedCents != sn.TotalInterestCents-av.TotalInterestCents {
		t.Errorf("interest_saved = %d, want %d", res.Comparison.InterestSavedCents, sn.TotalInterestCents-av.TotalInterestCents)
	}
}

func TestSimulateCustomOrder(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	a := createDebtAPI(t, h, cookie, map[string]any{"name": "A", "kind": "loan", "outstanding_balance_cents": 100000, "interest_rate_monthly_bps": 1000, "installment_amount_cents": 15000})
	b := createDebtAPI(t, h, cookie, map[string]any{"name": "B", "kind": "loan", "outstanding_balance_cents": 50000, "interest_rate_monthly_bps": 200, "installment_amount_cents": 10000})
	other := createDebtAPI(t, h, cookieB, map[string]any{"name": "Outra", "kind": "loan", "outstanding_balance_cents": 50000})

	res := postSimulate(t, h, cookie, map[string]any{"strategy": "custom", "custom_order": []string{b.ID, a.ID}})
	cu, ok := res.Strategies["custom"]
	if !ok {
		t.Fatal("custom deveria estar presente")
	}
	if len(cu.Order) != 2 || cu.Order[0] != b.ID || cu.Order[1] != a.ID || cu.Strategy != "custom" {
		t.Errorf("custom order = %v", cu.Order)
	}

	bad := []map[string]any{
		{"strategy": "custom"},
		{"strategy": "custom", "custom_order": []string{b.ID}},
		{"strategy": "custom", "custom_order": []string{b.ID, b.ID}},
		{"strategy": "custom", "custom_order": []string{other.ID, b.ID}},
		{"strategy": "avalanche", "custom_order": []string{b.ID}},
	}
	for i, body := range bad {
		rec, _ := do(t, h, http.MethodPost, "/v1/debt-strategies/simulate", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: %d %s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
}

func TestSimulateTaxaAusente(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	createDebtAPI(t, h, cookie, map[string]any{"name": "Sem taxa", "kind": "personal", "outstanding_balance_cents": 10000, "installment_amount_cents": 5000})

	res := postSimulate(t, h, cookie, map[string]any{"strategy": "avalanche"})
	found := false
	for _, a := range res.Assumptions {
		if a == "taxa_ausente" {
			found = true
		}
	}
	if !found {
		t.Errorf("assumptions = %v, want taxa_ausente", res.Assumptions)
	}
	av := res.Strategies["avalanche"]
	if av.Months != 2 || av.TotalInterestCents != 0 || av.TotalPaidCents != 10000 {
		t.Errorf("avalanche com taxa ausente = %+v", av)
	}
}

func TestSimulateExtraAndFolgaAlert(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()

	// Casa 1: renda ref = 300000/3 = 100000; despesas médias = 150000/3 = 50000; folga 50000
	// parcela da dívida 60000 > 50000 → alerta e extra forçado a 0
	cookie1, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie1, "Casa 1")
	acc1 := createAccountAPI(t, h, cookie1, map[string]any{"name": "Nubank", "type": "checking"})
	salario := categoryIDByName(t, h, cookie1, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie1, "Mercado", "expense")
	createTxAPI(t, h, cookie1, map[string]any{"kind": "income", "amount_cents": 300000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario, "bank_account_id": acc1.ID})
	createTxAPI(t, h, cookie1, map[string]any{"kind": "expense", "amount_cents": 150000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado, "bank_account_id": acc1.ID})
	createDebtAPI(t, h, cookie1, map[string]any{"name": "Grande", "kind": "loan", "outstanding_balance_cents": 200000, "installment_amount_cents": 200000})
	res1 := postSimulate(t, h, cookie1, map[string]any{"strategy": "avalanche", "extra_monthly_cents": 50000})
	if res1.Alert == nil || *res1.Alert == "" {
		t.Fatal("esperava alerta de folga")
	}
	if res1.ExtraRequested != 50000 || res1.ExtraUsed != 0 {
		t.Errorf("extra = request %d used %d, want 50000/0", res1.ExtraRequested, res1.ExtraUsed)
	}

	// Casa 2: renda ref 100000; despesas médias 20000; folga 80000; parcela 30000 → sem alerta, extra 20000 usado
	cookie2, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookie2, "Casa 2")
	acc2 := createAccountAPI(t, h, cookie2, map[string]any{"name": "Itaú", "type": "checking"})
	salario2 := categoryIDByName(t, h, cookie2, "Salário", "income")
	mercado2 := categoryIDByName(t, h, cookie2, "Mercado", "expense")
	createTxAPI(t, h, cookie2, map[string]any{"kind": "income", "amount_cents": 300000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario2, "bank_account_id": acc2.ID})
	createTxAPI(t, h, cookie2, map[string]any{"kind": "expense", "amount_cents": 60000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado2, "bank_account_id": acc2.ID})
	createDebtAPI(t, h, cookie2, map[string]any{"name": "Pequena", "kind": "loan", "outstanding_balance_cents": 30000, "installment_amount_cents": 30000})
	res2 := postSimulate(t, h, cookie2, map[string]any{"strategy": "avalanche", "extra_monthly_cents": 20000})
	if res2.Alert != nil {
		t.Errorf("alert = %q, want null", *res2.Alert)
	}
	if res2.ExtraRequested != 20000 || res2.ExtraUsed != 20000 {
		t.Errorf("extra = request %d used %d, want 20000/20000", res2.ExtraRequested, res2.ExtraUsed)
	}
	if av := res2.Strategies["avalanche"]; av.Months != 1 || av.TotalPaidCents != 30000 {
		t.Errorf("avalanche casa 2 = %+v", av)
	}
}

func TestSimulateValidationAndHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	bad := []map[string]any{
		{"strategy": "invalida"},
		{"strategy": "avalanche", "extra_monthly_cents": -1},
	}
	for i, body := range bad {
		rec, _ := do(t, h, http.MethodPost, "/v1/debt-strategies/simulate", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: %d %s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}

	// sem dívidas ativas → resultados zerados
	empty := postSimulate(t, h, cookie, map[string]any{"strategy": "avalanche", "extra_monthly_cents": 1000})
	if av := empty.Strategies["avalanche"]; av.Months != 0 || av.Unpayable || len(av.Order) != 0 || len(av.Timeline) != 0 || len(av.Debts) != 0 {
		t.Errorf("sem dívidas = %+v", av)
	}

	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	rec, _ := do(t, h, http.MethodPost, "/v1/debt-strategies/simulate", map[string]any{"strategy": "avalanche"}, cookieNoHouse)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("sem casa = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
}
