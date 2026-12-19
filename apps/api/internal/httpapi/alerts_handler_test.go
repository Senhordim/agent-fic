package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/intel"
	"agentfic/api/internal/testutil"
)

type alertDTO struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Severity  string         `json:"severity"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Data      map[string]any `json:"data"`
	DedupeKey string         `json:"dedupe_key"`
	Period    string         `json:"period"`
	ReadAt    *string        `json:"read_at"`
	CreatedAt string         `json:"created_at"`
}

type alertsResponseDTO struct {
	Items       []alertDTO `json:"items"`
	UnreadCount int        `json:"unread_count"`
	ComputedAt  string     `json:"computed_at"`
}

func getAlerts(t *testing.T, h http.Handler, cookie *http.Cookie, q string) alertsResponseDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/alerts"+q, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/alerts%s = %d %s", q, rec.Code, rec.Body.String())
	}
	var out alertsResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode alerts: %v", err)
	}
	return out
}

func findAlert(items []alertDTO, typ string) *alertDTO {
	for i := range items {
		if items[i].Type == typ {
			return &items[i]
		}
	}
	return nil
}

func TestAlertsGetIsIdempotentAndDeduped(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Atrasada", "amount_cents": 5000, "expected_on": "2026-12-14", "category_id": outros, "recurrence": "once"})

	first := getAlerts(t, h, cookie, "")
	if len(first.Items) != 1 || first.UnreadCount != 1 {
		t.Fatalf("primeira leitura = %+v, want 1 alerta não lido", first)
	}
	if first.ComputedAt == "" {
		t.Error("alerts.computed_at ausente")
	}
	a := first.Items[0]
	if a.Type != "future_income_overdue" || a.Severity != "warning" || a.Period != "2026-12-14" || a.ReadAt != nil || a.Title == "" || a.Body == "" {
		t.Errorf("alerta = %+v", a)
	}

	second := getAlerts(t, h, cookie, "")
	if len(second.Items) != 1 || second.UnreadCount != 1 {
		t.Fatalf("segunda leitura não deveria duplicar: %+v", second)
	}

	readRec, _ := do(t, h, http.MethodPost, "/v1/alerts/"+a.ID+"/read", nil, cookie)
	if readRec.Code != http.StatusOK {
		t.Fatalf("marcar lido = %d %s", readRec.Code, readRec.Body.String())
	}
	var readAlert alertDTO
	_ = json.Unmarshal(readRec.Body.Bytes(), &readAlert)
	if readAlert.ReadAt == nil {
		t.Error("read_at deveria estar preenchido")
	}

	afterRead := getAlerts(t, h, cookie, "")
	if len(afterRead.Items) != 1 || afterRead.UnreadCount != 0 || afterRead.Items[0].ReadAt == nil {
		t.Errorf("após ler = %+v", afterRead)
	}
	// nova leitura não recria o alerta lido
	if again := getAlerts(t, h, cookie, ""); len(again.Items) != 1 || again.UnreadCount != 0 {
		t.Errorf("leitura após lido = %+v", again)
	}
	if unread := getAlerts(t, h, cookie, "?unread=true"); len(unread.Items) != 0 || unread.UnreadCount != 0 {
		t.Errorf("filtro unread=true = %+v", unread)
	}
}

func TestAlertRules(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()

	t.Run("invoice_closing_soon", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a1@example.com")
		createHousehold(t, h, cookie, "Casa 1")
		createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 500000})
		mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
		card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 21, "due_day": 28})
		createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-10"})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 {
			t.Fatalf("itens = %+v", res.Items)
		}
		a := res.Items[0]
		if a.Type != "invoice_closing_soon" || a.Severity != "warning" || a.Period != "2026-12-21" || a.DedupeKey != "invoice_closing:"+card.ID+":2026-12-21" {
			t.Errorf("alerta = %+v", a)
		}
	})

	t.Run("invoice_overdue", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a2@example.com")
		createHousehold(t, h, cookie, "Casa 2")
		createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
		mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
		card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 5, "due_day": 10})
		createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-11-06"})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 {
			t.Fatalf("itens = %+v", res.Items)
		}
		a := res.Items[0]
		if a.Type != "invoice_overdue" || a.Severity != "critical" || a.Period != "2026-12-05" {
			t.Errorf("alerta = %+v", a)
		}
	})

	t.Run("income_commitment", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a3@example.com")
		createHousehold(t, h, cookie, "Casa 3")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
		salario := categoryIDByName(t, h, cookie, "Salário", "income")
		createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 300000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario, "bank_account_id": acc.ID})
		createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 200000, "installment_amount_cents": 200000})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 || res.Items[0].Type != "income_commitment_critical" || res.Items[0].Severity != "critical" {
			t.Errorf("crítico = %+v", res.Items)
		}

		cookie2, _ := registerUser(t, h, "a3b@example.com")
		createHousehold(t, h, cookie2, "Casa 3b")
		acc2 := createAccountAPI(t, h, cookie2, map[string]any{"name": "Nubank", "type": "checking"})
		salario2 := categoryIDByName(t, h, cookie2, "Salário", "income")
		createTxAPI(t, h, cookie2, map[string]any{"kind": "income", "amount_cents": 300000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario2, "bank_account_id": acc2.ID})
		createDebtAPI(t, h, cookie2, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 120000, "installment_amount_cents": 120000})
		res2 := getAlerts(t, h, cookie2, "")
		if len(res2.Items) != 1 || res2.Items[0].Type != "income_commitment_high" || res2.Items[0].Severity != "warning" {
			t.Errorf("warning = %+v", res2.Items)
		}
	})

	t.Run("negative_cashflow", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a4@example.com")
		createHousehold(t, h, cookie, "Casa 4")
		createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 100000, "installment_amount_cents": 50000, "due_day": 19})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 || res.Items[0].Type != "negative_cashflow" || res.Items[0].Severity != "critical" {
			t.Errorf("crítico = %+v", res.Items)
		} else if res.Items[0].Title != "Seu saldo fica negativo hoje" {
			t.Errorf("título de hoje = %q", res.Items[0].Title)
		}

		cookie2, _ := registerUser(t, h, "a4b@example.com")
		createHousehold(t, h, cookie2, "Casa 4b")
		createDebtAPI(t, h, cookie2, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 100000, "installment_amount_cents": 50000, "due_day": 27})
		res2 := getAlerts(t, h, cookie2, "")
		if len(res2.Items) != 1 || res2.Items[0].Type != "negative_cashflow" || res2.Items[0].Severity != "warning" {
			t.Errorf("warning = %+v", res2.Items)
		} else if res2.Items[0].Title != "Saldo pode ficar negativo" {
			t.Errorf("título futuro = %q", res2.Items[0].Title)
		}

		cookie3, _ := registerUser(t, h, "a4c@example.com")
		createHousehold(t, h, cookie3, "Casa 4c")
		acc3 := createAccountAPI(t, h, cookie3, map[string]any{"name": "Nubank", "type": "checking"})
		mercado3 := categoryIDByName(t, h, cookie3, "Mercado", "expense")
		createTxAPI(t, h, cookie3, map[string]any{"kind": "expense", "amount_cents": 10000, "occurred_on": "2026-12-10", "description": "Mercado", "category_id": mercado3, "bank_account_id": acc3.ID})
		res3 := getAlerts(t, h, cookie3, "")
		a3 := findAlert(res3.Items, "negative_cashflow")
		if a3 == nil || a3.Title != "Seu saldo está negativo" || a3.Severity != "critical" {
			t.Errorf("saldo atual negativo = %+v", res3.Items)
		}
	})

	t.Run("category_spike", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a5@example.com")
		createHousehold(t, h, cookie, "Casa 5")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 500000})
		mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-10-10", "description": "Mercado out", "category_id": mercado, "bank_account_id": acc.ID})
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-11-10", "description": "Mercado nov", "category_id": mercado, "bank_account_id": acc.ID})
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 50000, "occurred_on": "2026-12-10", "description": "Mercado dez", "category_id": mercado, "bank_account_id": acc.ID})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 || res.Items[0].Type != "category_spike" || res.Items[0].Severity != "info" || res.Items[0].Period != "2026-12" {
			t.Errorf("itens = %+v", res.Items)
		}
	})

	t.Run("uncategorized_not_spike", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a5b@example.com")
		createHousehold(t, h, cookie, "Casa 5b")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 500000})
		outros := categoryIDByName(t, h, cookie, "Outros", "expense")
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-10-10", "description": "Diversos out", "category_id": outros, "bank_account_id": acc.ID})
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-11-10", "description": "Diversos nov", "category_id": outros, "bank_account_id": acc.ID})
		createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 40000, "occurred_on": "2026-12-10", "description": "Diversos dez", "category_id": outros, "bank_account_id": acc.ID})
		res := getAlerts(t, h, cookie, "")
		if findAlert(res.Items, "category_spike") != nil {
			t.Errorf("não deveria gerar spike para Outros: %+v", res.Items)
		}
		a := findAlert(res.Items, "uncategorized_movements")
		if a == nil || a.Title != "1 movimento sem categoria" || a.Severity != "info" || a.Period != "2026-12" {
			t.Errorf("alerta de categorização = %+v", res.Items)
		}
	})

	t.Run("card_limit_high", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a6@example.com")
		createHousehold(t, h, cookie, "Casa 6")
		mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
		card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 100000, "closing_day": 10, "due_day": 20})
		createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 80000, "installments_count": 1, "purchase_date": "2026-12-11"})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 || res.Items[0].Type != "card_limit_high" || res.Items[0].Severity != "warning" {
			t.Errorf("itens = %+v", res.Items)
		}
	})

	t.Run("debt_overdue", func(t *testing.T) {
		cookie, _ := registerUser(t, h, "a7@example.com")
		createHousehold(t, h, cookie, "Casa 7")
		debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Atrasada", "kind": "loan", "outstanding_balance_cents": 50000, "due_day": 5})
		res := getAlerts(t, h, cookie, "")
		if len(res.Items) != 1 || res.Items[0].Type != "debt_overdue" || res.Items[0].Severity != "critical" || res.Items[0].Period != "2026-12" {
			t.Errorf("itens = %+v", res.Items)
		}

		// com pagamento no mês não gera o alerta
		cookie2, _ := registerUser(t, h, "a7b@example.com")
		createHousehold(t, h, cookie2, "Casa 7b")
		acc := createAccountAPI(t, h, cookie2, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 50000})
		debt2 := createDebtAPI(t, h, cookie2, map[string]any{"name": "Paga", "kind": "loan", "outstanding_balance_cents": 50000, "due_day": 5})
		payDebtAPI(t, h, cookie2, debt2.ID, map[string]any{"bank_account_id": acc.ID, "amount_cents": 1000, "occurred_on": "2026-12-10"})
		res2 := getAlerts(t, h, cookie2, "")
		if len(res2.Items) != 0 {
			t.Errorf("com pagamento = %+v, want vazio", res2.Items)
		}
		_ = debt
	})
}

func TestAlertScoreBandDrop(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	houseID, _ := createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 300000, "occurred_on": "2026-11-05", "description": "Salário", "category_id": salario, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 600000, "occurred_on": "2026-11-10", "description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID})

	if _, err := pool.Exec(context.Background(),
		`INSERT INTO health_score_snapshots (household_id, period, score, band, computed_at) VALUES ($1,'2026-11',80,'saudavel',now())`,
		mustUUID(t, houseID)); err != nil {
		t.Fatalf("inserir snapshot: %v", err)
	}

	res := getAlerts(t, h, cookie, "")
	drop := findAlert(res.Items, "score_band_drop")
	if drop == nil {
		t.Fatalf("score_band_drop ausente: %+v", res.Items)
	}
	if drop.Severity != "warning" || drop.Period != "2026-12" {
		t.Errorf("alerta = %+v", drop)
	}

	var score int
	var band string
	if err := pool.QueryRow(context.Background(),
		`SELECT score, band FROM health_score_snapshots WHERE household_id = $1 AND period = '2026-12'`, mustUUID(t, houseID),
	).Scan(&score, &band); err != nil {
		t.Fatalf("snapshot atual: %v", err)
	}
	// sem dívidas/cartões, comprometimento e peso ficam sem dados e saem da média;
	// folga (0) e liquidez (0) puxam o score para 0/crítico.
	if score != 0 || band != "critico" {
		t.Errorf("snapshot atual = %d/%s, want 0/critico", score, band)
	}

	// segunda leitura não duplica
	res2 := getAlerts(t, h, cookie, "")
	drops := 0
	for _, a := range res2.Items {
		if a.Type == "score_band_drop" {
			drops++
		}
	}
	if drops != 1 {
		t.Errorf("score_band_drop duplicado: %d", drops)
	}
}

func TestAlertsIsolationAndRead(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	outros := categoryIDByName(t, h, cookieA, "Outros ganhos", "income")
	createFutureIncomeAPI(t, h, cookieA, map[string]any{"description": "Atrasada 1", "amount_cents": 1000, "expected_on": "2026-12-10", "category_id": outros, "recurrence": "once"})
	createFutureIncomeAPI(t, h, cookieA, map[string]any{"description": "Atrasada 2", "amount_cents": 2000, "expected_on": "2026-12-11", "category_id": outros, "recurrence": "once"})

	aRes := getAlerts(t, h, cookieA, "")
	if len(aRes.Items) != 2 || aRes.UnreadCount != 2 {
		t.Fatalf("alertas de A = %+v", aRes)
	}
	bRes := getAlerts(t, h, cookieB, "")
	if len(bRes.Items) != 0 || bRes.UnreadCount != 0 {
		t.Errorf("B não deveria ver alertas de A: %+v", bRes)
	}
	cross, _ := do(t, h, http.MethodPost, "/v1/alerts/"+aRes.Items[0].ID+"/read", nil, cookieB)
	if cross.Code != http.StatusNotFound {
		t.Errorf("read de outra casa = %d, want 404", cross.Code)
	}

	readAll, _ := do(t, h, http.MethodPost, "/v1/alerts/read-all", nil, cookieA)
	if readAll.Code != http.StatusOK {
		t.Fatalf("read-all = %d %s", readAll.Code, readAll.Body.String())
	}
	var upd struct {
		Updated int64 `json:"updated"`
	}
	_ = json.Unmarshal(readAll.Body.Bytes(), &upd)
	if upd.Updated != 2 {
		t.Errorf("updated = %d, want 2", upd.Updated)
	}
	after := getAlerts(t, h, cookieA, "")
	if after.UnreadCount != 0 {
		t.Errorf("unread_count após read-all = %d", after.UnreadCount)
	}
	readAll2, _ := do(t, h, http.MethodPost, "/v1/alerts/read-all", nil, cookieA)
	_ = json.Unmarshal(readAll2.Body.Bytes(), &upd)
	if upd.Updated != 0 {
		t.Errorf("segundo read-all updated = %d, want 0", upd.Updated)
	}
}

func TestRunJobs(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	for i, email := range []string{"j1@example.com", "j2@example.com"} {
		cookie, _ := registerUser(t, h, email)
		createHousehold(t, h, cookie, "Casa J")
		outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
		createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Atrasada " + string(rune('A'+i)), "amount_cents": 1000, "expected_on": "2026-12-10", "category_id": outros, "recurrence": "once"})
	}
	households, inserted, err := intel.RunJobs(context.Background(), pool, time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("RunJobs: %v", err)
	}
	if households != 2 || inserted != 2 {
		t.Errorf("RunJobs = households %d inserted %d, want 2/2", households, inserted)
	}
	_, inserted2, err := intel.RunJobs(context.Background(), pool, time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC))
	if err != nil || inserted2 != 0 {
		t.Errorf("segunda execução = inserted %d err %v, want 0/nil", inserted2, err)
	}
}
