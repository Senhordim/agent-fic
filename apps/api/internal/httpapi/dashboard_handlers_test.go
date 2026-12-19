package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type dashboardDTO struct {
	Month             string `json:"month"`
	BalanceTotalCents int64  `json:"balance_total_cents"`
	Accounts          []struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Type         string `json:"type"`
		BalanceCents int64  `json:"balance_cents"`
	} `json:"accounts"`
	CardsUsedTotalCents int64 `json:"cards_used_total_cents"`
	Cards               []struct {
		ID             string     `json:"id"`
		Name           string     `json:"name"`
		LimitCents     int64      `json:"limit_cents"`
		UsedCents      int64      `json:"used_cents"`
		AvailableCents int64      `json:"available_cents"`
		CurrentInvoice invoiceDTO `json:"current_invoice"`
	} `json:"cards"`
	DebtsActiveTotalCents int64 `json:"debts_active_total_cents"`
	MonthSummary          struct {
		From         string `json:"from"`
		To           string `json:"to"`
		IncomeCents  int64  `json:"income_cents"`
		ExpenseCents int64  `json:"expense_cents"`
		NetCents     int64  `json:"net_cents"`
	} `json:"month_summary"`
	UncategorizedMovementsCount int           `json:"uncategorized_movements_count"`
	ComputedAt                  string        `json:"computed_at"`
	RecentMovements             []movementDTO `json:"recent_movements"`
}

func getDashboardAPI(t *testing.T, h http.Handler, cookie *http.Cookie, q string) dashboardDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/dashboard"+q, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard = %d %s", rec.Code, rec.Body.String())
	}
	var d dashboardDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	return d
}

func TestDashboard(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "savings"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	outrosGanhos := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 50000, "closing_day": 10, "due_day": 20})

	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 5000, "occurred_on": "2026-12-05", "description": "Salário", "category_id": salario, "bank_account_id": accA.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 2000, "occurred_on": "2026-12-06", "description": "Mercado", "category_id": mercado, "bank_account_id": accA.ID})
	tr, _ := do(t, h, http.MethodPost, "/v1/transfers", map[string]any{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 1000, "occurred_on": "2026-12-07"}, cookie)
	if tr.Code != http.StatusCreated {
		t.Fatalf("transferência = %d %s", tr.Code, tr.Body.String())
	}
	// compra de 3000 em 2026-12-08 cai na fatura fechada em 2026-12-10 (venc. 2026-12-20)
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 3000, "installments_count": 1, "purchase_date": "2026-12-08"})
	// pagamento parcial de 1000 da fatura 2026-12-10 em 2026-12-12 (não entra no resumo do mês)
	payInvoiceAPI(t, h, cookie, card.ID, map[string]any{"closing_date": "2026-12-10", "bank_account_id": accA.ID, "amount_cents": 1000, "paid_on": "2026-12-12"})
	// dívida 5000, pagamento de 1500 em 2026-12-10 (entra como despesa pela categoria Dívidas)
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 5000})
	payDebtAPI(t, h, cookie, debt.ID, map[string]any{"bank_account_id": accA.ID, "amount_cents": 1500, "occurred_on": "2026-12-10"})
	// entrada futura recebida em 2026-12-11 (entra como receita)
	fi := createFutureIncomeAPI(t, h, cookie, map[string]any{"description": "Bônus", "amount_cents": 2000, "expected_on": "2026-12-11", "category_id": outrosGanhos, "recurrence": "once"})
	receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{"bank_account_id": accA.ID, "occurred_on": "2026-12-11"})
	// aplicação/resgate não são despesa nem receita
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 99900, "occurred_on": "2026-12-09", "description": "Aplicacao: CDB 123", "category_id": mercado, "bank_account_id": accA.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 50000, "occurred_on": "2026-12-09", "description": "Resgate CDB 123", "category_id": outrosGanhos, "bank_account_id": accA.ID})

	d := getDashboardAPI(t, h, cookie, "")
	if d.Month != "2026-12" {
		t.Errorf("month = %q, want 2026-12", d.Month)
	}
	if d.ComputedAt != "2026-12-19T15:00:00Z" {
		t.Errorf("computed_at = %q, want 2026-12-19T15:00:00Z", d.ComputedAt)
	}
	// A = 10000+5000-2000-1000(transf)-1000(fatura)-1500(dívida)+2000(bônus)-99900(aplicação)+50000(resgate) = -38400; B = 1000
	if d.BalanceTotalCents != -37400 {
		t.Errorf("balance_total_cents = %d, want -37400", d.BalanceTotalCents)
	}
	if len(d.Accounts) != 2 || d.Accounts[0].Name != "Itaú" || d.Accounts[0].BalanceCents != 1000 ||
		d.Accounts[1].Name != "Nubank" || d.Accounts[1].BalanceCents != -38400 {
		t.Errorf("accounts = %+v", d.Accounts)
	}
	if d.CardsUsedTotalCents != 2000 {
		t.Errorf("cards_used_total_cents = %d, want 2000", d.CardsUsedTotalCents)
	}
	if len(d.Cards) != 1 || d.Cards[0].ID != card.ID || d.Cards[0].UsedCents != 2000 || d.Cards[0].AvailableCents != 48000 {
		t.Fatalf("cards = %+v", d.Cards)
	}
	// current_invoice é o ciclo que contém hoje (2026-12-19) → fecha em 2027-01-10, vazio
	ci := d.Cards[0].CurrentInvoice
	if ci.ClosingDate != "2027-01-10" || ci.DueDate != "2027-01-20" || ci.TotalCents != 0 || ci.OutstandingCents != 0 || ci.IsClosed {
		t.Errorf("current_invoice = %+v", ci)
	}
	if d.DebtsActiveTotalCents != 3500 {
		t.Errorf("debts_active_total_cents = %d, want 3500", d.DebtsActiveTotalCents)
	}
	ms := d.MonthSummary
	if ms.From != "2026-12-01" || ms.To != "2026-12-31" || ms.IncomeCents != 7000 || ms.ExpenseCents != 6500 || ms.NetCents != 500 {
		t.Errorf("month_summary = %+v, want income=7000 expense=6500 net=500", ms)
	}
	if len(d.RecentMovements) == 0 || len(d.RecentMovements) > 10 {
		t.Fatalf("recent_movements = %d", len(d.RecentMovements))
	}
	if d.RecentMovements[0].Description != "Pagamento fatura Cartão 10/12/2026" || d.RecentMovements[0].Kind != "expense" ||
		d.RecentMovements[0].OccurredOn != "2026-12-12" || d.RecentMovements[0].CardPaymentID == nil {
		t.Errorf("movimento mais recente = %+v", d.RecentMovements[0])
	}

	nov := getDashboardAPI(t, h, cookie, "?month=2026-11")
	if nov.Month != "2026-11" || nov.MonthSummary.From != "2026-11-01" || nov.MonthSummary.To != "2026-11-30" ||
		nov.MonthSummary.IncomeCents != 0 || nov.MonthSummary.ExpenseCents != 0 || nov.MonthSummary.NetCents != 0 {
		t.Errorf("dashboard 2026-11 = %+v", nov.MonthSummary)
	}
	if nov.BalanceTotalCents != -37400 {
		t.Errorf("saldo total não depende do mês: %d", nov.BalanceTotalCents)
	}

	bad, _ := do(t, h, http.MethodGet, "/v1/dashboard?month=2026-13", nil, cookie)
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Errorf("mês inválido = %d %s, want 400 validation_error", bad.Code, bad.Body.String())
	}
}
