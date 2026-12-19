package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type futureIncomeDTO struct {
	ID                    string      `json:"id"`
	Description           string      `json:"description"`
	AmountCents           int64       `json:"amount_cents"`
	ExpectedOn            string      `json:"expected_on"`
	Recurrence            string      `json:"recurrence"`
	Status                string      `json:"status"`
	Category              categoryDTO `json:"category"`
	ReceivedTransactionID *string     `json:"received_transaction_id"`
	CreatedAt             string      `json:"created_at"`
}

type receiveFutureIncomeResponse struct {
	FutureIncome futureIncomeDTO `json:"future_income"`
	Transaction  txDTO           `json:"transaction"`
}

func createFutureIncomeAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) futureIncomeDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar entrada futura status = %d body=%s", rec.Code, rec.Body.String())
	}
	var f futureIncomeDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &f); err != nil {
		t.Fatalf("decode entrada futura: %v", err)
	}
	return f
}

func receiveFutureIncomeAPI(t *testing.T, h http.Handler, cookie *http.Cookie, id string, body map[string]any) receiveFutureIncomeResponse {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+id+"/receive", body, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("receber entrada futura status = %d body=%s", rec.Code, rec.Body.String())
	}
	var out receiveFutureIncomeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode receive: %v", err)
	}
	return out
}

func listFutureIncomes(t *testing.T, h http.Handler, cookie *http.Cookie, q string) []futureIncomeDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/future-incomes"+q, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET future-incomes%s = %d %s", q, rec.Code, rec.Body.String())
	}
	items, _ := decodeList[futureIncomeDTO](t, rec)
	return items
}

func TestFutureIncomeCRUD(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")

	once := createFutureIncomeAPI(t, h, cookie, map[string]any{
		"description": "Bônus", "amount_cents": 2000, "expected_on": "2026-12-20",
		"category_id": outros, "recurrence": "once",
	})
	if once.Status != "expected" || once.ExpectedOn != "2026-12-20" || once.Category.ID != outros ||
		once.ReceivedTransactionID != nil || once.Recurrence != "once" {
		t.Fatalf("once = %+v", once)
	}
	monthly := createFutureIncomeAPI(t, h, cookie, map[string]any{
		"description": "Salário", "amount_cents": 150000, "expected_on": "2026-12-05",
		"category_id": outros, "recurrence": "monthly",
	})
	if monthly.Recurrence != "monthly" || monthly.Status != "expected" {
		t.Fatalf("monthly = %+v", monthly)
	}

	if items := listFutureIncomes(t, h, cookie, ""); len(items) != 2 {
		t.Errorf("lista total = %d, want 2", len(items))
	}
	if items := listFutureIncomes(t, h, cookie, "?status=expected"); len(items) != 2 {
		t.Errorf("status=expected = %d, want 2", len(items))
	}
	if items := listFutureIncomes(t, h, cookie, "?status=received"); len(items) != 0 {
		t.Errorf("status=received = %d, want 0", len(items))
	}
	if items := listFutureIncomes(t, h, cookieB, ""); len(items) != 0 {
		t.Errorf("lista de B = %d, want 0", len(items))
	}

	patch, _ := do(t, h, http.MethodPatch, "/v1/future-incomes/"+monthly.ID, map[string]any{
		"description": "Salário líquido", "amount_cents": 160000, "expected_on": "2026-12-06",
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var up futureIncomeDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &up)
	if up.Description != "Salário líquido" || up.AmountCents != 160000 || up.ExpectedOn != "2026-12-06" {
		t.Errorf("após PATCH = %+v", up)
	}

	cases := []map[string]any{
		{"description": "X", "amount_cents": 100, "expected_on": "2026-12-20", "category_id": mercado, "recurrence": "once"},
		{"description": "X", "amount_cents": 100, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "weekly"},
		{"description": "X", "amount_cents": 100, "expected_on": "2026-12-32", "category_id": outros, "recurrence": "once"},
		{"description": "X", "amount_cents": 0, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "once"},
		{"description": "  ", "amount_cents": 100, "expected_on": "2026-12-20", "category_id": outros, "recurrence": "once"},
	}
	for i, body := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}

	// isolamento
	if rec, _ := do(t, h, http.MethodPatch, "/v1/future-incomes/"+once.ID, map[string]any{"description": "Hack"}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("PATCH de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/future-incomes/"+once.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE de outra casa = %d, want 404", rec.Code)
	}
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta B", "type": "checking"})
	if rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+once.ID+"/receive", map[string]any{"bank_account_id": accB.ID}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("receive de outra casa = %d, want 404", rec.Code)
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/future-incomes/"+once.ID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s", del.Code, del.Body.String())
	}
}

func TestReceiveFutureIncomeOnce(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")
	fi := createFutureIncomeAPI(t, h, cookie, map[string]any{
		"description": "Bônus", "amount_cents": 5000, "expected_on": "2026-12-20",
		"category_id": outros, "recurrence": "once",
	})

	out := receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{"bank_account_id": acc.ID, "occurred_on": "2026-12-18"})
	tx := out.Transaction
	if tx.Kind != "income" || tx.AmountCents != 5000 || tx.OccurredOn != "2026-12-18" ||
		tx.Category == nil || tx.Category.ID != outros || tx.FutureIncomeID == nil || *tx.FutureIncomeID != fi.ID ||
		tx.BankAccountID != acc.ID || tx.Description != "Bônus" {
		t.Errorf("transaction = %+v", tx)
	}
	if out.FutureIncome.Status != "received" || out.FutureIncome.ReceivedTransactionID == nil || *out.FutureIncome.ReceivedTransactionID != tx.ID {
		t.Errorf("future_income = %+v", out.FutureIncome)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 5000 {
		t.Errorf("saldo = %d, want 5000", b)
	}

	again, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi.ID+"/receive", map[string]any{"bank_account_id": acc.ID}, cookie)
	if again.Code != http.StatusConflict || errorCode(t, again) != "conflict" {
		t.Errorf("segundo receive = %d %s, want 409 conflict", again.Code, again.Body.String())
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/future-incomes/"+fi.ID, nil, cookie); rec.Code != http.StatusConflict {
		t.Errorf("DELETE recebida = %d, want 409", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPatch, "/v1/future-incomes/"+fi.ID, map[string]any{"description": "x"}, cookie); rec.Code != http.StatusConflict {
		t.Errorf("PATCH recebida = %d, want 409", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi.ID+"/cancel", nil, cookie); rec.Code != http.StatusConflict {
		t.Errorf("cancel recebida = %d, want 409", rec.Code)
	}
}

func TestReceiveFutureIncomeMonthlyAdvances(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	fi := createFutureIncomeAPI(t, h, cookie, map[string]any{
		"description": "Salário", "amount_cents": 10000, "expected_on": "2026-12-05",
		"category_id": salario, "recurrence": "monthly",
	})

	first := receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{"bank_account_id": acc.ID, "occurred_on": "2026-12-10"})
	if first.FutureIncome.Status != "expected" || first.FutureIncome.ExpectedOn != "2027-01-05" ||
		first.FutureIncome.ReceivedTransactionID == nil || *first.FutureIncome.ReceivedTransactionID != first.Transaction.ID {
		t.Errorf("após 1º receive = %+v", first.FutureIncome)
	}
	second := receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{"bank_account_id": acc.ID, "occurred_on": "2027-01-06"})
	if second.FutureIncome.Status != "expected" || second.FutureIncome.ExpectedOn != "2027-02-05" {
		t.Errorf("após 2º receive = %+v", second.FutureIncome)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 20000 {
		t.Errorf("saldo = %d, want 20000", b)
	}
	rec, _ := do(t, h, http.MethodGet, "/v1/transactions", nil, cookie)
	txs, _ := decodeList[txDTO](t, rec)
	linked := 0
	for _, tx := range txs {
		if tx.FutureIncomeID != nil && *tx.FutureIncomeID == fi.ID {
			linked++
		}
	}
	if linked != 2 {
		t.Errorf("transações vinculadas = %d, want 2", linked)
	}
}

func TestReceiveValidationAndOverrides(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	archAcc := createAccountAPI(t, h, cookie, map[string]any{"name": "Velha", "type": "cash"})
	do(t, h, http.MethodPatch, "/v1/bank-accounts/"+archAcc.ID, map[string]any{"archived": true}, cookie)
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta B", "type": "checking"})
	outros := categoryIDByName(t, h, cookie, "Outros ganhos", "income")

	mk := func() futureIncomeDTO {
		return createFutureIncomeAPI(t, h, cookie, map[string]any{
			"description": "Extra", "amount_cents": 5000, "expected_on": "2026-12-20",
			"category_id": outros, "recurrence": "once",
		})
	}

	fi := mk()
	out := receiveFutureIncomeAPI(t, h, cookie, fi.ID, map[string]any{"bank_account_id": acc.ID, "amount_cents": 4500})
	if out.Transaction.AmountCents != 4500 || out.Transaction.OccurredOn != "2026-12-19" {
		t.Errorf("override = %+v", out.Transaction)
	}

	fi2 := mk()
	bad, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi2.ID+"/receive", map[string]any{"bank_account_id": acc.ID, "amount_cents": 0}, cookie)
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Errorf("amount 0 = %d %s, want 400", bad.Code, bad.Body.String())
	}
	for name, accountID := range map[string]string{"arquivada": archAcc.ID, "outra casa": accB.ID} {
		rec, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi2.ID+"/receive", map[string]any{"bank_account_id": accountID}, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("conta %s = %d %s, want 400", name, rec.Code, rec.Body.String())
		}
	}

	// cancelada
	cancelRec, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi2.ID+"/cancel", nil, cookie)
	if cancelRec.Code != http.StatusOK {
		t.Fatalf("cancel = %d %s", cancelRec.Code, cancelRec.Body.String())
	}
	var cancelled futureIncomeDTO
	_ = json.Unmarshal(cancelRec.Body.Bytes(), &cancelled)
	if cancelled.Status != "cancelled" {
		t.Errorf("status após cancel = %q", cancelled.Status)
	}
	recvCancelled, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi2.ID+"/receive", map[string]any{"bank_account_id": acc.ID}, cookie)
	if recvCancelled.Code != http.StatusConflict {
		t.Errorf("receive de cancelada = %d, want 409", recvCancelled.Code)
	}
	cancelAgain, _ := do(t, h, http.MethodPost, "/v1/future-incomes/"+fi2.ID+"/cancel", nil, cookie)
	if cancelAgain.Code != http.StatusConflict {
		t.Errorf("cancel repetido = %d, want 409", cancelAgain.Code)
	}
}
