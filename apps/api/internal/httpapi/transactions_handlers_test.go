package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"agentfic/api/internal/testutil"
)

type txDTO struct {
	ID              string       `json:"id"`
	Kind            string       `json:"kind"`
	AmountCents     int64        `json:"amount_cents"`
	OccurredOn      string       `json:"occurred_on"`
	Description     string       `json:"description"`
	Category        *categoryDTO `json:"category"`
	BankAccountID   string       `json:"bank_account_id"`
	BankAccountName string       `json:"bank_account_name"`
	TransferGroupID *string      `json:"transfer_group_id"`
	CardPaymentID   *string      `json:"card_payment_id"`
	FutureIncomeID  *string      `json:"future_income_id"`
	DebtID          *string      `json:"debt_id"`
	CreatedAt       string       `json:"created_at"`
}

func categoryIDByName(t *testing.T, h http.Handler, cookie *http.Cookie, name, kind string) string {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/categories?include_archived=true", nil, cookie)
	items, _ := decodeList[categoryDTO](t, rec)
	for _, c := range items {
		if c.Name == name && c.Kind == kind {
			return c.ID
		}
	}
	t.Fatalf("categoria %q (%s) não encontrada", name, kind)
	return ""
}

func accountBalance(t *testing.T, h http.Handler, cookie *http.Cookie, accountID string) int64 {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/bank-accounts/"+accountID, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET conta = %d %s", rec.Code, rec.Body.String())
	}
	var a bankAccountDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode conta: %v", err)
	}
	return a.BalanceCents
}

func createTxAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) txDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/transactions", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar transação status = %d body=%s", rec.Code, rec.Body.String())
	}
	var tx txDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &tx); err != nil {
		t.Fatalf("decode transação: %v", err)
	}
	return tx
}

func TestTransactionCreateUpdatesBalance(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")

	exp := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 5000, "occurred_on": "2026-12-10",
		"description": "Mercado do mês", "category_id": mercado, "bank_account_id": acc.ID,
	})
	if exp.Kind != "expense" || exp.AmountCents != 5000 || exp.OccurredOn != "2026-12-10" ||
		exp.Category == nil || exp.Category.ID != mercado || exp.BankAccountID != acc.ID ||
		exp.BankAccountName != "Nubank" || exp.TransferGroupID != nil {
		t.Fatalf("despesa criada = %+v", exp)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != -5000 {
		t.Fatalf("saldo após despesa = %d, want -5000", b)
	}
	inc := createTxAPI(t, h, cookie, map[string]any{
		"kind": "income", "amount_cents": 20000, "occurred_on": "2026-12-12",
		"description": "Salário", "category_id": salario, "bank_account_id": acc.ID,
	})
	if inc.Kind != "income" {
		t.Fatalf("receita = %+v", inc)
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 15000 {
		t.Fatalf("saldo após receita = %d, want 15000", b)
	}

	list, _ := do(t, h, http.MethodGet, "/v1/transactions", nil, cookie)
	items, _ := decodeList[txDTO](t, list)
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
	if items[0].ID != inc.ID || items[1].ID != exp.ID {
		t.Errorf("ordem = [%s, %s], want [receita, despesa]", items[0].Description, items[1].Description)
	}
}

func TestTransactionValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	archAcc := createAccountAPI(t, h, cookie, map[string]any{"name": "Antiga", "type": "cash"})
	do(t, h, http.MethodPatch, "/v1/bank-accounts/"+archAcc.ID, map[string]any{"archived": true}, cookie)
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	pets := createCategoryAPI(t, h, cookie, "Pets", "expense")
	do(t, h, http.MethodPatch, "/v1/categories/"+pets.ID, map[string]any{"archived": true}, cookie)
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta B", "type": "checking"})
	catB := categoryIDByName(t, h, cookieB, "Mercado", "expense")

	base := func() map[string]any {
		return map[string]any{"kind": "expense", "amount_cents": 1000, "occurred_on": "2026-12-10",
			"description": "Teste", "category_id": mercado, "bank_account_id": acc.ID}
	}
	mutate := func(fn func(m map[string]any)) map[string]any {
		m := base()
		fn(m)
		return m
	}
	cases := []struct {
		name string
		body map[string]any
	}{
		{"categoria income em despesa", mutate(func(m map[string]any) { m["category_id"] = salario })},
		{"categoria income em receita", mutate(func(m map[string]any) { m["kind"] = "income"; m["category_id"] = mercado })},
		{"categoria arquivada", mutate(func(m map[string]any) { m["category_id"] = pets.ID })},
		{"conta arquivada", mutate(func(m map[string]any) { m["bank_account_id"] = archAcc.ID })},
		{"amount zero", mutate(func(m map[string]any) { m["amount_cents"] = 0 })},
		{"amount negativo", mutate(func(m map[string]any) { m["amount_cents"] = -10 })},
		{"descrição vazia", mutate(func(m map[string]any) { m["description"] = "  " })},
		{"descrição longa", mutate(func(m map[string]any) { m["description"] = strings.Repeat("a", 121) })},
		{"data inválida", mutate(func(m map[string]any) { m["occurred_on"] = "2026-13-01" })},
		{"kind inválido", mutate(func(m map[string]any) { m["kind"] = "transfer" })},
		{"categoria de outra casa", mutate(func(m map[string]any) { m["category_id"] = catB })},
		{"conta de outra casa", mutate(func(m map[string]any) { m["bank_account_id"] = accB.ID })},
		{"categoria inexistente", mutate(func(m map[string]any) { m["category_id"] = "00000000-0000-0000-0000-000000000000" })},
	}
	for _, c := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/transactions", c.body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("%s: status=%d body=%s, want 400 validation_error", c.name, rec.Code, rec.Body.String())
		}
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != 0 {
		t.Errorf("saldo após tentativas inválidas = %d, want 0", b)
	}
}

func TestTransactionPatchAndDelete(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")

	tx := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 3000, "occurred_on": "2026-12-10",
		"description": "Original", "category_id": mercado, "bank_account_id": accA.ID,
	})
	if b := accountBalance(t, h, cookie, accA.ID); b != 7000 {
		t.Fatalf("saldo A = %d, want 7000", b)
	}

	rec, _ := do(t, h, http.MethodPatch, "/v1/transactions/"+tx.ID, map[string]any{
		"amount_cents": 4000, "occurred_on": "2026-12-11", "description": "Novo",
		"category_id": lazer, "bank_account_id": accB.ID,
	}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", rec.Code, rec.Body.String())
	}
	var up txDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &up)
	if up.Description != "Novo" || up.AmountCents != 4000 || up.OccurredOn != "2026-12-11" ||
		up.Category == nil || up.Category.ID != lazer || up.BankAccountID != accB.ID {
		t.Errorf("PATCH resultado = %+v", up)
	}
	if b := accountBalance(t, h, cookie, accA.ID); b != 10000 {
		t.Errorf("saldo A após mover = %d, want 10000", b)
	}
	if b := accountBalance(t, h, cookie, accB.ID); b != -4000 {
		t.Errorf("saldo B após mover = %d, want -4000", b)
	}

	get, _ := do(t, h, http.MethodGet, "/v1/transactions/"+tx.ID, nil, cookie)
	if get.Code != http.StatusOK {
		t.Fatalf("GET tx = %d", get.Code)
	}

	// isolamento entre casas
	if rec, _ := do(t, h, http.MethodGet, "/v1/transactions/"+tx.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("GET de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPatch, "/v1/transactions/"+tx.ID, map[string]any{"description": "Hack"}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("PATCH de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/transactions/"+tx.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE de outra casa = %d, want 404", rec.Code)
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/transactions/"+tx.ID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s, want 204", del.Code, del.Body.String())
	}
	if b := accountBalance(t, h, cookie, accB.ID); b != 0 {
		t.Errorf("saldo B após delete = %d, want 0", b)
	}
	again, _ := do(t, h, http.MethodDelete, "/v1/transactions/"+tx.ID, nil, cookie)
	if again.Code != http.StatusNotFound {
		t.Errorf("DELETE repetido = %d, want 404", again.Code)
	}
}

func TestTransferMovesBalance(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "savings"})

	rec, _ := do(t, h, http.MethodPost, "/v1/transfers", map[string]any{
		"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 3000, "occurred_on": "2026-12-15",
	}, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("transferência = %d %s", rec.Code, rec.Body.String())
	}
	var tr struct {
		TransferGroupID string `json:"transfer_group_id"`
		From            txDTO  `json:"from"`
		To              txDTO  `json:"to"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tr); err != nil {
		t.Fatalf("decode transferência: %v", err)
	}
	if tr.TransferGroupID == "" || tr.From.TransferGroupID == nil || *tr.From.TransferGroupID != tr.TransferGroupID ||
		tr.To.TransferGroupID == nil || *tr.To.TransferGroupID != tr.TransferGroupID {
		t.Fatalf("grupo de transferência inválido: %+v", tr)
	}
	if tr.From.Kind != "expense" || tr.From.BankAccountID != accA.ID || tr.From.Category != nil ||
		tr.From.Description != "Transferência para Itaú" {
		t.Errorf("from = %+v", tr.From)
	}
	if tr.To.Kind != "income" || tr.To.BankAccountID != accB.ID || tr.To.Category != nil ||
		tr.To.Description != "Transferência de Nubank" {
		t.Errorf("to = %+v", tr.To)
	}
	if b := accountBalance(t, h, cookie, accA.ID); b != 7000 {
		t.Errorf("saldo A = %d, want 7000", b)
	}
	if b := accountBalance(t, h, cookie, accB.ID); b != 3000 {
		t.Errorf("saldo B = %d, want 3000", b)
	}

	// PATCH em linha de transferência é rejeitado
	patch, _ := do(t, h, http.MethodPatch, "/v1/transactions/"+tr.From.ID, map[string]any{"description": "x"}, cookie)
	if patch.Code != http.StatusConflict || errorCode(t, patch) != "conflict" {
		t.Errorf("PATCH transferência = %d %s, want 409 conflict", patch.Code, patch.Body.String())
	}

	// DELETE de uma linha apaga o grupo todo
	del, _ := do(t, h, http.MethodDelete, "/v1/transactions/"+tr.To.ID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE transferência = %d %s", del.Code, del.Body.String())
	}
	if b := accountBalance(t, h, cookie, accA.ID); b != 10000 {
		t.Errorf("saldo A após delete = %d, want 10000", b)
	}
	if b := accountBalance(t, h, cookie, accB.ID); b != 0 {
		t.Errorf("saldo B após delete = %d, want 0", b)
	}
	if g, _ := do(t, h, http.MethodGet, "/v1/transactions/"+tr.From.ID, nil, cookie); g.Code != http.StatusNotFound {
		t.Errorf("linha from após delete = %d, want 404", g.Code)
	}

	// validações
	arch := createAccountAPI(t, h, cookie, map[string]any{"name": "Velha", "type": "cash"})
	do(t, h, http.MethodPatch, "/v1/bank-accounts/"+arch.ID, map[string]any{"archived": true}, cookie)
	badCases := []map[string]any{
		{"from_account_id": accA.ID, "to_account_id": accA.ID, "amount_cents": 100, "occurred_on": "2026-12-15"},
		{"from_account_id": accA.ID, "to_account_id": arch.ID, "amount_cents": 100, "occurred_on": "2026-12-15"},
		{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 0, "occurred_on": "2026-12-15"},
		{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 100, "occurred_on": "15/12/2026"},
	}
	for i, b := range badCases {
		rec, _ := do(t, h, http.MethodPost, "/v1/transfers", b, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}

	// descrição customizada
	custom, _ := do(t, h, http.MethodPost, "/v1/transfers", map[string]any{
		"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 500,
		"occurred_on": "2026-12-16", "description": "Reserva",
	}, cookie)
	if custom.Code != http.StatusCreated || !strings.Contains(custom.Body.String(), `"description":"Reserva"`) {
		t.Errorf("transferência com descrição customizada = %d %s", custom.Code, custom.Body.String())
	}
}

func TestTransactionListFiltersAndPagination(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")

	t1 := createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 1000, "occurred_on": "2026-12-01", "description": "Padaria", "category_id": mercado, "bank_account_id": acc.ID})
	t2 := createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 2000, "occurred_on": "2026-12-02", "description": "Cinema", "category_id": lazer, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "income", "amount_cents": 3000, "occurred_on": "2026-12-03", "description": "Salário dezembro", "category_id": salario, "bank_account_id": acc.ID})

	count := func(q string) ([]txDTO, *string) {
		rec, _ := do(t, h, http.MethodGet, "/v1/transactions"+q, nil, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", q, rec.Code, rec.Body.String())
		}
		return decodeList[txDTO](t, rec)
	}
	if items, _ := count("?kind=expense"); len(items) != 2 {
		t.Errorf("kind=expense len = %d, want 2", len(items))
	}
	if items, _ := count("?category_id=" + lazer); len(items) != 1 || items[0].ID != t2.ID {
		t.Errorf("category_id=Lazer = %+v", items)
	}
	if items, _ := count("?from=2026-12-02&to=2026-12-02"); len(items) != 1 || items[0].ID != t2.ID {
		t.Errorf("from/to = %+v", items)
	}
	if items, _ := count("?search=cinema"); len(items) != 1 || items[0].ID != t2.ID {
		t.Errorf("search=cinema = %+v", items)
	}
	if items, _ := count("?search=PADARIA"); len(items) != 1 || items[0].ID != t1.ID {
		t.Errorf("search=PADARIA = %+v", items)
	}

	page1, cursor := count("?limit=2")
	if len(page1) != 2 || cursor == nil {
		t.Fatalf("página 1: len=%d cursor=%v", len(page1), cursor)
	}
	page2, cursor2 := count("?limit=2&cursor=" + *cursor)
	if len(page2) != 1 || cursor2 != nil {
		t.Fatalf("página 2: len=%d cursor=%v", len(page2), cursor2)
	}
	seen := map[string]bool{}
	for _, it := range append(page1, page2...) {
		if seen[it.ID] {
			t.Errorf("id repetido entre páginas: %s", it.ID)
		}
		seen[it.ID] = true
	}
	if len(seen) != 3 {
		t.Errorf("total entre páginas = %d, want 3", len(seen))
	}

	bad, _ := do(t, h, http.MethodGet, "/v1/transactions?cursor=lixo", nil, cookie)
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Errorf("cursor inválido = %d %s, want 400 validation_error", bad.Code, bad.Body.String())
	}
}

func TestCategoryDeleteInUse(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	pets := createCategoryAPI(t, h, cookie, "Pets", "expense")
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 500, "occurred_on": "2026-12-10", "description": "Ração", "category_id": pets.ID, "bank_account_id": acc.ID})

	rec, _ := do(t, h, http.MethodDelete, "/v1/categories/"+pets.ID, nil, cookie)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "conflict" {
		t.Fatalf("DELETE categoria em uso = %d %s, want 409 conflict", rec.Code, rec.Body.String())
	}
}
