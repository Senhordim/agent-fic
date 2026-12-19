package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type cardPaymentDTO struct {
	ID            string `json:"id"`
	CreditCardID  string `json:"credit_card_id"`
	ClosingDate   string `json:"closing_date"`
	BankAccountID string `json:"bank_account_id"`
	AmountCents   int64  `json:"amount_cents"`
	PaidOn        string `json:"paid_on"`
	CreatedAt     string `json:"created_at"`
}

type payInvoiceResponse struct {
	Payment     cardPaymentDTO `json:"payment"`
	Transaction txDTO          `json:"transaction"`
}

func payInvoiceAPI(t *testing.T, h http.Handler, cookie *http.Cookie, cardID string, body map[string]any) payInvoiceResponse {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/credit-cards/"+cardID+"/payments", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("pagar fatura status = %d body=%s", rec.Code, rec.Body.String())
	}
	var out payInvoiceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode pagamento: %v", err)
	}
	return out
}

func TestPayInvoicePartialAndFull(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 100000})
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createPurchaseAPI(t, h, cookie, map[string]any{
		"credit_card_id": card.ID, "description": "Compra", "category_id": mercado,
		"total_amount_cents": 300, "installments_count": 1, "purchase_date": "2026-12-11",
	})

	first := payInvoiceAPI(t, h, cookie, card.ID, map[string]any{
		"closing_date": "2027-01-10", "bank_account_id": acc.ID, "amount_cents": 100, "paid_on": "2026-12-20",
	})
	if first.Payment.AmountCents != 100 || first.Payment.ClosingDate != "2027-01-10" ||
		first.Payment.PaidOn != "2026-12-20" || first.Payment.BankAccountID != acc.ID ||
		first.Payment.CreditCardID != card.ID || first.Payment.ID == "" {
		t.Fatalf("payment = %+v", first.Payment)
	}
	tx := first.Transaction
	if tx.Kind != "expense" || tx.AmountCents != 100 || tx.OccurredOn != "2026-12-20" ||
		tx.Category != nil || tx.CardPaymentID == nil || *tx.CardPaymentID != first.Payment.ID ||
		tx.BankAccountID != acc.ID || tx.Description != "Pagamento fatura Cartão 10/01/2027" {
		t.Errorf("transaction = %+v", tx)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 99900 {
		t.Errorf("saldo após pagamento parcial = %d, want 99900", b)
	}
	inv := findInvoice(t, getInvoices(t, h, cookie, card.ID), "2027-01-10")
	if inv.TotalCents != 300 || inv.PaidCents != 100 || inv.OutstandingCents != 200 {
		t.Errorf("fatura após parcial = %+v", inv)
	}
	if used, avail := cardUsed(t, h, cookie, card.ID); used != 200 || avail != 499800 {
		t.Errorf("used=%d avail=%d, want 200/499800", used, avail)
	}

	// restante sem amount_cents (default = outstanding) e paid_on default = hoje (2026-12-19)
	rest := payInvoiceAPI(t, h, cookie, card.ID, map[string]any{
		"closing_date": "2027-01-10", "bank_account_id": acc.ID,
	})
	if rest.Payment.AmountCents != 200 || rest.Payment.PaidOn != "2026-12-19" {
		t.Errorf("pagamento restante = %+v", rest.Payment)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 99700 {
		t.Errorf("saldo após pagar tudo = %d, want 99700", b)
	}
	inv = findInvoice(t, getInvoices(t, h, cookie, card.ID), "2027-01-10")
	if inv.PaidCents != 300 || inv.OutstandingCents != 0 {
		t.Errorf("fatura após quitar = %+v", inv)
	}
	if used, _ := cardUsed(t, h, cookie, card.ID); used != 0 {
		t.Errorf("used após quitar = %d, want 0", used)
	}
}

func TestPayInvoiceErrors(t *testing.T) {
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
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	cardB := createCardAPI(t, h, cookieB, map[string]any{"name": "Cartão B", "limit_cents": 1000, "closing_day": 10, "due_day": 20})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 300, "installments_count": 1, "purchase_date": "2026-12-11"})

	pay := func(cardID string, body map[string]any) (int, string) {
		rec, _ := do(t, h, http.MethodPost, "/v1/credit-cards/"+cardID+"/payments", body, cookie)
		return rec.Code, errorCode(t, rec)
	}
	valid := func() map[string]any {
		return map[string]any{"closing_date": "2027-01-10", "bank_account_id": acc.ID, "amount_cents": 100}
	}
	with := func(k string, v any) map[string]any {
		m := valid()
		m[k] = v
		return m
	}

	cases := []struct {
		name     string
		cardID   string
		body     map[string]any
		wantCode int
		wantErr  string
	}{
		{"fatura inexistente", card.ID, with("closing_date", "2027-02-10"), http.StatusNotFound, "not_found"},
		{"fatura sem itens no passado", card.ID, with("closing_date", "2026-12-10"), http.StatusNotFound, "not_found"},
		{"valor acima do outstanding", card.ID, with("amount_cents", 301), http.StatusBadRequest, "validation_error"},
		{"valor zero", card.ID, with("amount_cents", 0), http.StatusBadRequest, "validation_error"},
		{"valor negativo", card.ID, with("amount_cents", -5), http.StatusBadRequest, "validation_error"},
		{"conta arquivada", card.ID, with("bank_account_id", archAcc.ID), http.StatusBadRequest, "validation_error"},
		{"conta de outra casa", card.ID, with("bank_account_id", accB.ID), http.StatusBadRequest, "validation_error"},
		{"cartão de outra casa", cardB.ID, valid(), http.StatusNotFound, "not_found"},
		{"closing_date inválida", card.ID, with("closing_date", "10/01/2027"), http.StatusBadRequest, "validation_error"},
		{"paid_on inválido", card.ID, with("paid_on", "2026-13-01"), http.StatusBadRequest, "validation_error"},
	}
	for _, c := range cases {
		code, errCode := pay(c.cardID, c.body)
		if code != c.wantCode || errCode != c.wantErr {
			t.Errorf("%s: status=%d code=%s, want %d %s", c.name, code, errCode, c.wantCode, c.wantErr)
		}
	}

	// paga tudo e tenta pagar de novo
	payInvoiceAPI(t, h, cookie, card.ID, map[string]any{"closing_date": "2027-01-10", "bank_account_id": acc.ID})
	rec, _ := do(t, h, http.MethodPost, "/v1/credit-cards/"+card.ID+"/payments", valid(), cookie)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "conflict" {
		t.Errorf("fatura já paga = %d %s, want 409 conflict", rec.Code, rec.Body.String())
	}
}

func TestPayInvoiceIdempotent(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 300, "installments_count": 1, "purchase_date": "2026-12-11"})
	body := map[string]any{"closing_date": "2027-01-10", "bank_account_id": acc.ID, "amount_cents": 100}

	first := doHeaders(t, h, http.MethodPost, "/v1/credit-cards/"+card.ID+"/payments", body, map[string]string{"Idempotency-Key": "pay-1"}, cookie)
	if first.Code != http.StatusCreated {
		t.Fatalf("primeiro = %d %s", first.Code, first.Body.String())
	}
	second := doHeaders(t, h, http.MethodPost, "/v1/credit-cards/"+card.ID+"/payments", body, map[string]string{"Idempotency-Key": "pay-1"}, cookie)
	if second.Code != http.StatusCreated || second.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay = %d replay=%q", second.Code, second.Header().Get("Idempotent-Replayed"))
	}
	inv := findInvoice(t, getInvoices(t, h, cookie, card.ID), "2027-01-10")
	if inv.PaidCents != 100 || inv.OutstandingCents != 200 {
		t.Errorf("fatura após replay = %+v", inv)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 9900 {
		t.Errorf("saldo = %d, want 9900 (débito único)", b)
	}
}
