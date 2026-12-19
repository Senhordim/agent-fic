package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type movementDTO struct {
	EntryType       string       `json:"entry_type"`
	ID              string       `json:"id"`
	Kind            string       `json:"kind"`
	Description     string       `json:"description"`
	AmountCents     int64        `json:"amount_cents"`
	OccurredOn      string       `json:"occurred_on"`
	Category        *categoryDTO `json:"category"`
	BankAccountID   *string      `json:"bank_account_id"`
	BankAccountName string       `json:"bank_account_name"`
	CreditCardID    *string      `json:"credit_card_id"`
	CreditCardName  string       `json:"credit_card_name"`
	TransferGroupID *string      `json:"transfer_group_id"`
	CardPaymentID   *string      `json:"card_payment_id"`
	CreatedAt       string       `json:"created_at"`
}

func listMovementsAPI(t *testing.T, h http.Handler, cookie *http.Cookie, q string) ([]movementDTO, *string) {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/movements"+q, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET movements%s = %d %s", q, rec.Code, rec.Body.String())
	}
	return decodeList[movementDTO](t, rec)
}

func TestMovementsUnionFiltersAndPagination(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "savings"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 50000, "closing_day": 10, "due_day": 20})

	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 1000, "occurred_on": "2026-12-01", "description": "Salário", "category_id": salario, "bank_account_id": accA.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 500, "occurred_on": "2026-12-02", "description": "Mercado", "category_id": mercado, "bank_account_id": accA.ID})
	do(t, h, http.MethodPost, "/v1/transfers", map[string]any{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 300, "occurred_on": "2026-12-03"}, cookie)
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Notebook", "category_id": mercado, "total_amount_cents": 900, "installments_count": 3, "purchase_date": "2026-12-04"})

	items, _ := listMovementsAPI(t, h, cookie, "")
	if len(items) != 5 {
		t.Fatalf("movimentos = %d, want 5: %+v", len(items), items)
	}
	if items[0].EntryType != "purchase" || items[0].Description != "Notebook" || items[0].Kind != "expense" ||
		items[0].AmountCents != 900 || items[0].OccurredOn != "2026-12-04" ||
		items[0].CreditCardID == nil || *items[0].CreditCardID != card.ID || items[0].CreditCardName != "Cartão" ||
		items[0].BankAccountID != nil || items[0].Category == nil || items[0].Category.Name != "Mercado" {
		t.Errorf("movimento de compra = %+v", items[0])
	}
	if items[1].OccurredOn != "2026-12-03" || items[2].OccurredOn != "2026-12-03" ||
		items[1].TransferGroupID == nil || items[2].TransferGroupID == nil || *items[1].TransferGroupID != *items[2].TransferGroupID ||
		items[1].EntryType != "transaction" || items[1].Category != nil || items[1].BankAccountID == nil {
		t.Errorf("linhas de transferência = %+v / %+v", items[1], items[2])
	}
	if items[3].Description != "Mercado" || items[3].Kind != "expense" || items[4].Description != "Salário" || items[4].Kind != "income" {
		t.Errorf("últimos itens = %+v / %+v", items[3], items[4])
	}

	byKind, _ := listMovementsAPI(t, h, cookie, "?kind=income")
	if len(byKind) != 2 {
		t.Errorf("kind=income = %d, want 2", len(byKind))
	}
	byCard, _ := listMovementsAPI(t, h, cookie, "?credit_card_id="+card.ID)
	if len(byCard) != 1 || byCard[0].EntryType != "purchase" {
		t.Errorf("credit_card_id = %+v", byCard)
	}
	byAcc, _ := listMovementsAPI(t, h, cookie, "?bank_account_id="+accA.ID)
	if len(byAcc) != 3 {
		t.Errorf("bank_account_id A = %d, want 3", len(byAcc))
	}
	byCat, _ := listMovementsAPI(t, h, cookie, "?category_id="+mercado)
	if len(byCat) != 2 {
		t.Errorf("category_id Mercado = %d, want 2", len(byCat))
	}
	bySearch, _ := listMovementsAPI(t, h, cookie, "?search=NOTEBOOK")
	if len(bySearch) != 1 || bySearch[0].Description != "Notebook" {
		t.Errorf("search = %+v", bySearch)
	}
	byDate, _ := listMovementsAPI(t, h, cookie, "?from=2026-12-03&to=2026-12-03")
	if len(byDate) != 2 {
		t.Errorf("from/to = %d, want 2", len(byDate))
	}

	seen := map[string]bool{}
	var cursor *string
	pages := 0
	for {
		q := "?limit=2"
		if cursor != nil {
			q += "&cursor=" + *cursor
		}
		page, next := listMovementsAPI(t, h, cookie, q)
		pages++
		for _, it := range page {
			key := it.EntryType + ":" + it.ID
			if seen[key] {
				t.Errorf("item repetido entre páginas: %s", key)
			}
			seen[key] = true
		}
		if next == nil {
			break
		}
		cursor = next
	}
	if len(seen) != 5 || pages != 3 {
		t.Errorf("paginação: total=%d páginas=%d, want 5/3", len(seen), pages)
	}

	bad, _ := do(t, h, http.MethodGet, "/v1/movements?cursor=lixo", nil, cookie)
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Errorf("cursor inválido = %d, want 400", bad.Code)
	}

	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	bItems, _ := listMovementsAPI(t, h, cookieB, "")
	if len(bItems) != 0 {
		t.Errorf("movimentos de B = %d, want 0", len(bItems))
	}
}

func TestMovementsAndDashboardRequireHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "semcasa@example.com")
	for _, path := range []string{"/v1/movements", "/v1/dashboard"} {
		rec, _ := do(t, h, http.MethodGet, path, nil, cookie)
		if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
			t.Errorf("%s sem casa = %d %s, want 403 forbidden", path, rec.Code, rec.Body.String())
		}
	}
}

func TestDashboardComposesWithoutData(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	rec, _ := do(t, h, http.MethodGet, "/v1/dashboard", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard = %d %s", rec.Code, rec.Body.String())
	}
	// garante slices como arrays JSON (não null)
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(rec.Body.Bytes(), &raw)
	for _, key := range []string{"accounts", "cards", "recent_movements"} {
		if string(raw[key]) != "[]" {
			t.Errorf("%s = %s, want []", key, string(raw[key]))
		}
	}
	var d struct {
		Month             string `json:"month"`
		BalanceTotalCents int64  `json:"balance_total_cents"`
		CardsUsedTotal    int64  `json:"cards_used_total_cents"`
		DebtsActiveTotal  int64  `json:"debts_active_total_cents"`
		MonthSummary      struct {
			From         string `json:"from"`
			To           string `json:"to"`
			IncomeCents  int64  `json:"income_cents"`
			ExpenseCents int64  `json:"expense_cents"`
			NetCents     int64  `json:"net_cents"`
		} `json:"month_summary"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if d.Month != "2026-12" || d.BalanceTotalCents != 0 || d.CardsUsedTotal != 0 || d.DebtsActiveTotal != 0 ||
		d.MonthSummary.From != "2026-12-01" || d.MonthSummary.To != "2026-12-31" ||
		d.MonthSummary.IncomeCents != 0 || d.MonthSummary.ExpenseCents != 0 || d.MonthSummary.NetCents != 0 {
		t.Errorf("dashboard vazio = %+v", d)
	}
}

func TestMovementsSummaryExcludesTransfersAndInvestments(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "savings"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 100000, "occurred_on": "2026-12-01", "description": "Salário", "category_id": salario, "bank_account_id": accA.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-12-02", "description": "Mercado", "category_id": mercado, "bank_account_id": accA.ID})
	do(t, h, http.MethodPost, "/v1/transfers", map[string]any{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 20000, "occurred_on": "2026-12-03"}, cookie)
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 50000, "occurred_on": "2026-12-04", "description": "Aplicacao: CDB", "category_id": mercado, "bank_account_id": accA.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 40000, "occurred_on": "2026-12-05", "description": "Resgate CDB", "category_id": salario, "bank_account_id": accA.ID})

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
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Summary.IncomeCents != 100000 || out.Summary.ExpenseCents != 30000 || out.Summary.NetCents != 70000 {
		t.Errorf("summary = %+v, want income=100000 expense=30000 net=70000", out.Summary)
	}
}
