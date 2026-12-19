package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type debtDTO struct {
	ID                      string `json:"id"`
	Name                    string `json:"name"`
	Creditor                string `json:"creditor"`
	Kind                    string `json:"kind"`
	OutstandingBalanceCents int64  `json:"outstanding_balance_cents"`
	InterestRateMonthlyBps  *int   `json:"interest_rate_monthly_bps"`
	InstallmentAmountCents  *int64 `json:"installment_amount_cents"`
	InstallmentsRemaining   *int   `json:"installments_remaining"`
	DueDay                  *int   `json:"due_day"`
	Status                  string `json:"status"`
	Notes                   string `json:"notes"`
	CreatedAt               string `json:"created_at"`
	UpdatedAt               string `json:"updated_at"`
}

type balanceUpdateDTO struct {
	ID                   string `json:"id"`
	PreviousBalanceCents int64  `json:"previous_balance_cents"`
	NewBalanceCents      int64  `json:"new_balance_cents"`
	Note                 string `json:"note"`
	CreatedAt            string `json:"created_at"`
}

type debtDetailDTO struct {
	Debt           debtDTO            `json:"debt"`
	BalanceUpdates []balanceUpdateDTO `json:"balance_updates"`
	Payments       []txDTO            `json:"payments"`
}

type payDebtResponse struct {
	Debt        debtDTO `json:"debt"`
	Transaction txDTO   `json:"transaction"`
}

func createDebtAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) debtDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/debts", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar dívida status = %d body=%s", rec.Code, rec.Body.String())
	}
	var d debtDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode dívida: %v", err)
	}
	return d
}

func payDebtAPI(t *testing.T, h http.Handler, cookie *http.Cookie, debtID string, body map[string]any) payDebtResponse {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/debts/"+debtID+"/payments", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("pagar dívida status = %d body=%s", rec.Code, rec.Body.String())
	}
	var out payDebtResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode pagamento: %v", err)
	}
	return out
}

func getDebtDetail(t *testing.T, h http.Handler, cookie *http.Cookie, debtID string) debtDetailDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/debts/"+debtID, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET dívida = %d %s", rec.Code, rec.Body.String())
	}
	var out debtDetailDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode detalhe: %v", err)
	}
	return out
}

func TestDebtCRUDAndValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	d := createDebtAPI(t, h, cookie, map[string]any{
		"name": "Empréstimo", "creditor": "Banco X", "kind": "loan",
		"outstanding_balance_cents": 10000, "interest_rate_monthly_bps": 250,
		"installment_amount_cents": 1200, "installments_remaining": 10,
		"due_day": 5, "notes": "Contrato 123",
	})
	if d.Status != "active" || d.OutstandingBalanceCents != 10000 || d.Kind != "loan" ||
		d.InterestRateMonthlyBps == nil || *d.InterestRateMonthlyBps != 250 ||
		d.InstallmentAmountCents == nil || *d.InstallmentAmountCents != 1200 ||
		d.InstallmentsRemaining == nil || *d.InstallmentsRemaining != 10 ||
		d.DueDay == nil || *d.DueDay != 5 || d.Creditor != "Banco X" {
		t.Fatalf("dívida criada = %+v", d)
	}

	listActive, _ := do(t, h, http.MethodGet, "/v1/debts?status=active", nil, cookie)
	if items, _ := decodeList[debtDTO](t, listActive); len(items) != 1 {
		t.Errorf("status=active = %d, want 1", len(items))
	}
	listSettled, _ := do(t, h, http.MethodGet, "/v1/debts?status=settled", nil, cookie)
	if items, _ := decodeList[debtDTO](t, listSettled); len(items) != 0 {
		t.Errorf("status=settled = %d, want 0", len(items))
	}

	patch, _ := do(t, h, http.MethodPatch, "/v1/debts/"+d.ID, map[string]any{
		"name": "Empréstimo pessoal", "interest_rate_monthly_bps": 300,
		"installment_amount_cents": 1500, "installments_remaining": 8, "due_day": 10, "notes": "atualizado",
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var up debtDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &up)
	if up.Name != "Empréstimo pessoal" || *up.InterestRateMonthlyBps != 300 || *up.InstallmentAmountCents != 1500 || *up.InstallmentsRemaining != 8 || *up.DueDay != 10 {
		t.Errorf("após PATCH = %+v", up)
	}

	detail := getDebtDetail(t, h, cookie, d.ID)
	if detail.Debt.ID != d.ID || len(detail.BalanceUpdates) != 0 || len(detail.Payments) != 0 {
		t.Errorf("detalhe inicial = %+v", detail)
	}

	cases := []map[string]any{
		{"name": "X", "kind": "invalid", "outstanding_balance_cents": 100},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": -1},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": 100, "due_day": 29},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": 100, "due_day": 0},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": 100, "interest_rate_monthly_bps": -1},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": 100, "installment_amount_cents": 0},
		{"name": "  ", "kind": "loan", "outstanding_balance_cents": 100},
		{"name": "X", "kind": "loan", "outstanding_balance_cents": 100, "installments_remaining": -1},
	}
	for i, body := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/debts", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}

	// isolamento
	if rec, _ := do(t, h, http.MethodGet, "/v1/debts/"+d.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("GET de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPatch, "/v1/debts/"+d.ID, map[string]any{"name": "Hack"}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("PATCH de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/debts/"+d.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE de outra casa = %d, want 404", rec.Code)
	}
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta B", "type": "checking"})
	if rec, _ := do(t, h, http.MethodPost, "/v1/debts/"+d.ID+"/payments", map[string]any{"bank_account_id": accB.ID, "amount_cents": 100}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("pay de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/debts/"+d.ID+"/balance-updates", map[string]any{"new_balance_cents": 1}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("balance-update de outra casa = %d, want 404", rec.Code)
	}
}

func TestPayDebtPartialAndSettle(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	dividas := categoryIDByName(t, h, cookie, "Dívidas", "expense")
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Cartão antigo", "kind": "revolving", "outstanding_balance_cents": 10000})

	first := payDebtAPI(t, h, cookie, debt.ID, map[string]any{
		"bank_account_id": acc.ID, "amount_cents": 4000, "occurred_on": "2026-12-10",
	})
	if first.Debt.OutstandingBalanceCents != 6000 || first.Debt.Status != "active" {
		t.Errorf("debt após pagamento parcial = %+v", first.Debt)
	}
	tx := first.Transaction
	if tx.Kind != "expense" || tx.AmountCents != 4000 || tx.OccurredOn != "2026-12-10" ||
		tx.Category == nil || tx.Category.ID != dividas || tx.DebtID == nil || *tx.DebtID != debt.ID ||
		tx.BankAccountID != acc.ID || tx.Description != "Pagamento dívida: Cartão antigo" {
		t.Errorf("transaction = %+v", tx)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != -4000 {
		t.Errorf("saldo após parcial = %d, want -4000", b)
	}

	second := payDebtAPI(t, h, cookie, debt.ID, map[string]any{"bank_account_id": acc.ID, "amount_cents": 6000})
	if second.Debt.OutstandingBalanceCents != 0 || second.Debt.Status != "settled" {
		t.Errorf("debt após quitar = %+v", second.Debt)
	}
	if second.Transaction.OccurredOn != "2026-12-19" {
		t.Errorf("occurred_on default = %q, want 2026-12-19", second.Transaction.OccurredOn)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != -10000 {
		t.Errorf("saldo após quitar = %d, want -10000", b)
	}

	again, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/payments", map[string]any{"bank_account_id": acc.ID, "amount_cents": 1}, cookie)
	if again.Code != http.StatusConflict || errorCode(t, again) != "conflict" {
		t.Errorf("pagar dívida quitada = %d %s, want 409 conflict", again.Code, again.Body.String())
	}

	detail := getDebtDetail(t, h, cookie, debt.ID)
	if detail.Debt.Status != "settled" || len(detail.Payments) != 2 {
		t.Errorf("detalhe = %+v", detail)
	}
	if detail.Payments[0].ID != second.Transaction.ID {
		t.Errorf("pagamentos deveriam estar em ordem decrescente de data")
	}

	// lançamento de pagamento de dívida é vinculado: não pode ser excluído diretamente
	del, _ := do(t, h, http.MethodDelete, "/v1/transactions/"+first.Transaction.ID, nil, cookie)
	if del.Code != http.StatusConflict || errorCode(t, del) != "conflict" {
		t.Errorf("DELETE tx de pagamento de dívida = %d %s, want 409 conflict", del.Code, del.Body.String())
	}
}

func TestPayDebtErrors(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	archAcc := createAccountAPI(t, h, cookie, map[string]any{"name": "Velha", "type": "cash"})
	do(t, h, http.MethodPatch, "/v1/bank-accounts/"+archAcc.ID, map[string]any{"archived": true}, cookie)
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta B", "type": "checking"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "personal", "outstanding_balance_cents": 1000})

	cases := []struct {
		name string
		body map[string]any
	}{
		{"maior que saldo", map[string]any{"bank_account_id": acc.ID, "amount_cents": 1001}},
		{"zero", map[string]any{"bank_account_id": acc.ID, "amount_cents": 0}},
		{"negativo", map[string]any{"bank_account_id": acc.ID, "amount_cents": -1}},
		{"conta arquivada", map[string]any{"bank_account_id": archAcc.ID, "amount_cents": 100}},
		{"conta de outra casa", map[string]any{"bank_account_id": accB.ID, "amount_cents": 100}},
		{"categoria income", map[string]any{"bank_account_id": acc.ID, "amount_cents": 100, "category_id": salario}},
		{"data inválida", map[string]any{"bank_account_id": acc.ID, "amount_cents": 100, "occurred_on": "2026-13-01"}},
	}
	for _, c := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/payments", c.body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("%s: status=%d body=%s, want 400 validation_error", c.name, rec.Code, rec.Body.String())
		}
	}

	// categoria "Dívidas" ausente → exige category_id
	cookieC, _ := registerUser(t, h, "caio@example.com")
	createHousehold(t, h, cookieC, "Casa C")
	accC := createAccountAPI(t, h, cookieC, map[string]any{"name": "Conta C", "type": "checking"})
	dividasC := categoryIDByName(t, h, cookieC, "Dívidas", "expense")
	if rec, _ := do(t, h, http.MethodDelete, "/v1/categories/"+dividasC, nil, cookieC); rec.Code != http.StatusNoContent {
		t.Fatalf("apagar categoria Dívidas sem uso = %d", rec.Code)
	}
	debtC := createDebtAPI(t, h, cookieC, map[string]any{"name": "Dívida C", "kind": "other", "outstanding_balance_cents": 1000})
	noCat, _ := do(t, h, http.MethodPost, "/v1/debts/"+debtC.ID+"/payments", map[string]any{"bank_account_id": accC.ID, "amount_cents": 100}, cookieC)
	if noCat.Code != http.StatusBadRequest || errorCode(t, noCat) != "validation_error" {
		t.Fatalf("sem categoria Dívidas = %d %s, want 400 validation_error", noCat.Code, noCat.Body.String())
	}
	outros := categoryIDByName(t, h, cookieC, "Outros", "expense")
	payDebtAPI(t, h, cookieC, debtC.ID, map[string]any{"bank_account_id": accC.ID, "amount_cents": 100, "category_id": outros})
}

func TestDebtBalanceUpdates(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Financiamento", "kind": "financing", "outstanding_balance_cents": 10000})

	rec, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/balance-updates", map[string]any{"new_balance_cents": 9000, "note": "juros do mês"}, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("balance-update = %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Debt   debtDTO          `json:"debt"`
		Update balanceUpdateDTO `json:"update"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Debt.OutstandingBalanceCents != 9000 || out.Update.PreviousBalanceCents != 10000 ||
		out.Update.NewBalanceCents != 9000 || out.Update.Note != "juros do mês" || out.Update.ID == "" {
		t.Errorf("balance-update = %+v", out)
	}
	detail := getDebtDetail(t, h, cookie, debt.ID)
	if len(detail.BalanceUpdates) != 1 || detail.BalanceUpdates[0].NewBalanceCents != 9000 {
		t.Errorf("histórico = %+v", detail.BalanceUpdates)
	}

	neg, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/balance-updates", map[string]any{"new_balance_cents": -1}, cookie)
	if neg.Code != http.StatusBadRequest || errorCode(t, neg) != "validation_error" {
		t.Errorf("saldo negativo = %d %s, want 400", neg.Code, neg.Body.String())
	}

	zero, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/balance-updates", map[string]any{"new_balance_cents": 0}, cookie)
	if zero.Code != http.StatusCreated {
		t.Fatalf("zerar saldo = %d %s", zero.Code, zero.Body.String())
	}
	var settled struct {
		Debt debtDTO `json:"debt"`
	}
	_ = json.Unmarshal(zero.Body.Bytes(), &settled)
	if settled.Debt.Status != "settled" || settled.Debt.OutstandingBalanceCents != 0 {
		t.Errorf("após zerar = %+v", settled.Debt)
	}
	onSettled, _ := do(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/balance-updates", map[string]any{"new_balance_cents": 500}, cookie)
	if onSettled.Code != http.StatusConflict {
		t.Errorf("update em dívida quitada = %d, want 409", onSettled.Code)
	}
	patchSettled, _ := do(t, h, http.MethodPatch, "/v1/debts/"+debt.ID, map[string]any{"notes": "x"}, cookie)
	if patchSettled.Code != http.StatusConflict {
		t.Errorf("PATCH em dívida quitada = %d, want 409", patchSettled.Code)
	}
}

func TestDebtDeleteKeepsPaymentTransaction(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "personal", "outstanding_balance_cents": 1000})
	paid := payDebtAPI(t, h, cookie, debt.ID, map[string]any{"bank_account_id": acc.ID, "amount_cents": 400})

	del, _ := do(t, h, http.MethodDelete, "/v1/debts/"+debt.ID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE dívida = %d %s", del.Code, del.Body.String())
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/debts/"+debt.ID, nil, cookie); rec.Code != http.StatusNotFound {
		t.Errorf("GET dívida apagada = %d, want 404", rec.Code)
	}
	get, _ := do(t, h, http.MethodGet, "/v1/transactions/"+paid.Transaction.ID, nil, cookie)
	if get.Code != http.StatusOK {
		t.Fatalf("transação de pagamento deveria permanecer: %d", get.Code)
	}
	var tx txDTO
	_ = json.Unmarshal(get.Body.Bytes(), &tx)
	if tx.DebtID != nil {
		t.Errorf("debt_id deveria ser null após apagar dívida, veio %v", *tx.DebtID)
	}
}

func TestPayDebtIdempotent(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "personal", "outstanding_balance_cents": 1000})
	body := map[string]any{"bank_account_id": acc.ID, "amount_cents": 400}

	first := doHeaders(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/payments", body, map[string]string{"Idempotency-Key": "debt-pay-1"}, cookie)
	if first.Code != http.StatusCreated {
		t.Fatalf("primeiro = %d %s", first.Code, first.Body.String())
	}
	second := doHeaders(t, h, http.MethodPost, "/v1/debts/"+debt.ID+"/payments", body, map[string]string{"Idempotency-Key": "debt-pay-1"}, cookie)
	if second.Code != http.StatusCreated || second.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay = %d replay=%q", second.Code, second.Header().Get("Idempotent-Replayed"))
	}
	detail := getDebtDetail(t, h, cookie, debt.ID)
	if detail.Debt.OutstandingBalanceCents != 600 || len(detail.Payments) != 1 {
		t.Errorf("após replay: saldo=%d pagamentos=%d, want 600/1", detail.Debt.OutstandingBalanceCents, len(detail.Payments))
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 9600 {
		t.Errorf("saldo = %d, want 9600 (débito único)", b)
	}
}
