package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"agentfic/api/internal/testutil"
)

func TestMovementsSummaryMatchesDashboardAfterCardPayment(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	createPurchaseAPI(t, h, cookie, map[string]any{
		"credit_card_id": card.ID, "description": "Compra", "category_id": mercado,
		"total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-08",
	})
	payInvoiceAPI(t, h, cookie, card.ID, map[string]any{
		"closing_date": "2026-12-10", "bank_account_id": acc.ID, "amount_cents": 10000, "paid_on": "2026-12-12",
	})
	dash := getDashboardAPI(t, h, cookie, "")
	if dash.MonthSummary.ExpenseCents != 10000 {
		t.Fatalf("dashboard expense = %d, want 10000", dash.MonthSummary.ExpenseCents)
	}
	rec, _ := do(t, h, http.MethodGet, "/v1/movements?from=2026-12-01&to=2026-12-31", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("movements = %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Summary struct {
			IncomeCents  int64 `json:"income_cents"`
			ExpenseCents int64 `json:"expense_cents"`
			NetCents     int64 `json:"net_cents"`
		} `json:"summary"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Summary.ExpenseCents != 10000 || out.Summary.NetCents != -10000 {
		t.Errorf("movements summary = %+v, want expense=10000 net=-10000", out.Summary)
	}
}

func TestAlertsResolveAndUpdateOnReevaluation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 5, "due_day": 10})
	createPurchaseAPI(t, h, cookie, map[string]any{
		"credit_card_id": card.ID, "description": "Compra", "category_id": mercado,
		"total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-11-06",
	})
	first := getAlerts(t, h, cookie, "")
	if findAlert(first.Items, "invoice_overdue") == nil {
		t.Fatalf("alerta de fatura vencida ausente: %+v", first.Items)
	}
	payInvoiceAPI(t, h, cookie, card.ID, map[string]any{
		"closing_date": "2026-12-05", "bank_account_id": acc.ID, "amount_cents": 10000, "paid_on": "2026-12-15",
	})
	afterPay := getAlerts(t, h, cookie, "")
	if findAlert(afterPay.Items, "invoice_overdue") != nil {
		t.Errorf("alerta de fatura paga deveria estar resolvido: %+v", afterPay.Items)
	}

	// Alerta de categorização atualiza o número.
	outros := categoryIDByName(t, h, cookie, "Outros", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 1000, "occurred_on": "2026-12-10", "description": "Sem cat 1", "category_id": outros, "bank_account_id": acc.ID})
	a1 := findAlert(getAlerts(t, h, cookie, "").Items, "uncategorized_movements")
	if a1 == nil || a1.Title != "1 movimento sem categoria" {
		t.Fatalf("alerta inicial = %+v", a1)
	}
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 2000, "occurred_on": "2026-12-11", "description": "Sem cat 2", "category_id": outros, "bank_account_id": acc.ID})
	a2 := findAlert(getAlerts(t, h, cookie, "").Items, "uncategorized_movements")
	if a2 == nil || a2.Title != "2 movimentos sem categoria" {
		t.Errorf("alerta atualizado = %+v, want 2 movimentos", a2)
	}
}

func TestUpdateDebtClearsNullableFields(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	debt := createDebtAPI(t, h, cookie, map[string]any{
		"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 50000,
		"due_day": 10, "interest_rate_monthly_bps": 500, "installments_remaining": 5,
	})
	rec, _ := do(t, h, http.MethodPatch, "/v1/debts/"+debt.ID, map[string]any{
		"due_day": nil, "interest_rate_monthly_bps": nil, "installments_remaining": nil,
	}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", rec.Code, rec.Body.String())
	}
	var out debtDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.DueDay != nil || out.InterestRateMonthlyBps != nil || out.InstallmentsRemaining != nil {
		t.Errorf("campos não foram limpos: %+v", out)
	}
}

func TestReversalsRestoreState(t *testing.T) {
	t.Run("card payment", func(t *testing.T) {
		pool := testutil.NewTestPool(t)
		s := NewServer(testCfg(), pool)
		s.now = fixedNow
		h := s.Handler()
		cookie, _ := registerUser(t, h, "ana@example.com")
		createHousehold(t, h, cookie, "Casa A")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
		mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
		card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
		createPurchaseAPI(t, h, cookie, map[string]any{
			"credit_card_id": card.ID, "description": "Compra", "category_id": mercado,
			"total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-08",
		})
		pay := payInvoiceAPI(t, h, cookie, card.ID, map[string]any{
			"closing_date": "2026-12-10", "bank_account_id": acc.ID, "amount_cents": 10000, "paid_on": "2026-12-12",
		})
		if accountBalance(t, h, cookie, acc.ID) != 90000 {
			t.Fatal("saldo após pagamento deveria ser 90000")
		}
		del, _ := do(t, h, http.MethodDelete, "/v1/card-payments/"+pay.Payment.ID, nil, cookie)
		if del.Code != http.StatusNoContent {
			t.Fatalf("DELETE card-payment = %d %s", del.Code, del.Body.String())
		}
		if accountBalance(t, h, cookie, acc.ID) != 100000 {
			t.Errorf("saldo após estorno = %d, want 100000", accountBalance(t, h, cookie, acc.ID))
		}
		inv := findInvoice(t, getInvoices(t, h, cookie, card.ID), "2026-12-10")
		if inv.OutstandingCents != 10000 || inv.PaidCents != 0 {
			t.Errorf("fatura após estorno = %+v", inv)
		}
	})

	t.Run("debt payment", func(t *testing.T) {
		pool := testutil.NewTestPool(t)
		s := NewServer(testCfg(), pool)
		s.now = fixedNow
		h := s.Handler()
		cookie, _ := registerUser(t, h, "ana@example.com")
		createHousehold(t, h, cookie, "Casa A")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
		dividas := categoryIDByName(t, h, cookie, "Dívidas", "expense")
		debt := createDebtAPI(t, h, cookie, map[string]any{
			"name": "Empréstimo", "kind": "loan", "outstanding_balance_cents": 50000,
			"installments_remaining": 10, "installment_amount_cents": 5000,
		})
		pay := payDebtAPI(t, h, cookie, debt.ID, map[string]any{
			"bank_account_id": acc.ID, "amount_cents": 20000, "occurred_on": "2026-12-10", "category_id": dividas,
		})
		if pay.Debt.OutstandingBalanceCents != 30000 || pay.Debt.InstallmentsRemaining == nil || *pay.Debt.InstallmentsRemaining != 9 {
			t.Fatalf("dívida após pagamento = %+v", pay.Debt)
		}
		del, _ := do(t, h, http.MethodDelete, "/v1/debts/"+debt.ID+"/payments/"+pay.Transaction.ID, nil, cookie)
		if del.Code != http.StatusNoContent {
			t.Fatalf("DELETE debt payment = %d %s", del.Code, del.Body.String())
		}
		detail := getDebtDetail(t, h, cookie, debt.ID)
		if detail.Debt.OutstandingBalanceCents != 50000 || detail.Debt.Status != "active" ||
			detail.Debt.InstallmentsRemaining == nil || *detail.Debt.InstallmentsRemaining != 10 {
			t.Errorf("dívida após estorno = %+v", detail.Debt)
		}
		if len(detail.Payments) != 0 {
			t.Errorf("pagamentos após estorno = %d", len(detail.Payments))
		}
		if accountBalance(t, h, cookie, acc.ID) != 100000 {
			t.Errorf("saldo após estorno = %d, want 100000", accountBalance(t, h, cookie, acc.ID))
		}
	})

	t.Run("future income receive", func(t *testing.T) {
		pool := testutil.NewTestPool(t)
		s := NewServer(testCfg(), pool)
		s.now = fixedNow
		h := s.Handler()
		cookie, _ := registerUser(t, h, "ana@example.com")
		createHousehold(t, h, cookie, "Casa A")
		acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
		outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
		fi := createFutureIncomeAPI(t, h, cookie, map[string]any{
			"description": "Salário", "amount_cents": 50000, "expected_on": "2027-01-05",
			"category_id": outros, "recurrence": "monthly",
		})
		recv := receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{
			"bank_account_id": acc.ID, "occurred_on": "2027-01-03",
		})
		if recv.FutureIncome.ExpectedOn != "2027-02-05" {
			t.Fatalf("expected_on após receber = %s", recv.FutureIncome.ExpectedOn)
		}
		del, _ := do(t, h, http.MethodDelete, "/v1/future-incomes/"+fi.ID+"/receive", nil, cookie)
		if del.Code != http.StatusNoContent {
			t.Fatalf("DELETE receive = %d %s", del.Code, del.Body.String())
		}
		items := listFutureIncomes(t, h, cookie, "")
		if len(items) != 1 || items[0].ExpectedOn != "2027-01-05" || items[0].Status != "expected" || items[0].ReceivedTransactionID != nil {
			t.Errorf("entrada após estorno = %+v", items)
		}
		if accountBalance(t, h, cookie, acc.ID) != 100000 {
			t.Errorf("saldo após estorno = %d, want 100000", accountBalance(t, h, cookie, acc.ID))
		}
	})
}

func TestReserveLLMUsageAtomicRateLimit(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	body := map[string]any{"model": "fake/model", "limit": 2}
	var firstID string
	for i := 0; i < 2; i++ {
		rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage/reserve", body, cookie)
		if rec.Code != http.StatusCreated {
			t.Fatalf("reserve %d = %d %s", i, rec.Code, rec.Body.String())
		}
		var out struct {
			ID   string `json:"id"`
			Used int    `json:"used"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if out.Used != i+1 {
			t.Errorf("used = %d, want %d", out.Used, i+1)
		}
		if i == 0 {
			firstID = out.ID
		}
	}
	blocked, _ := do(t, h, http.MethodPost, "/v1/llm-usage/reserve", body, cookie)
	if blocked.Code != http.StatusTooManyRequests || errorCode(t, blocked) != codeRateLimited {
		t.Errorf("terceira reserva = %d %s, want 429", blocked.Code, blocked.Body.String())
	}
	complete, _ := do(t, h, http.MethodPatch, "/v1/llm-usage/"+firstID, map[string]any{
		"model": "fake/model", "input_tokens": 10, "output_tokens": 5, "cost_usd": 0.001, "latency_ms": 100,
	}, cookie)
	if complete.Code != http.StatusNoContent {
		t.Errorf("complete = %d %s", complete.Code, complete.Body.String())
	}
}
