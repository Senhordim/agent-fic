package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type purchaseDTO struct {
	ID                string      `json:"id"`
	CreditCardID      string      `json:"credit_card_id"`
	CreditCardName    string      `json:"credit_card_name"`
	Description       string      `json:"description"`
	CategoryID        string      `json:"category_id"`
	Category          categoryDTO `json:"category"`
	TotalAmountCents  int64       `json:"total_amount_cents"`
	InstallmentsCount int         `json:"installments_count"`
	PurchaseDate      string      `json:"purchase_date"`
	CreatedAt         string      `json:"created_at"`
}

type installmentItemDTO struct {
	PurchaseID        string      `json:"purchase_id"`
	Description       string      `json:"description"`
	Category          categoryDTO `json:"category"`
	InstallmentNumber int         `json:"installment_number"`
	InstallmentsCount int         `json:"installments_count"`
	AmountCents       int64       `json:"amount_cents"`
	PurchaseDate      string      `json:"purchase_date"`
}

type invoiceDTO struct {
	ClosingDate      string               `json:"closing_date"`
	DueDate          string               `json:"due_date"`
	TotalCents       int64                `json:"total_cents"`
	PaidCents        int64                `json:"paid_cents"`
	OutstandingCents int64                `json:"outstanding_cents"`
	IsClosed         bool                 `json:"is_closed"`
	Items            []installmentItemDTO `json:"items"`
}

func createPurchaseAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) purchaseDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/purchases", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar compra status = %d body=%s", rec.Code, rec.Body.String())
	}
	var p purchaseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode compra: %v", err)
	}
	return p
}

func getInvoices(t *testing.T, h http.Handler, cookie *http.Cookie, cardID string) []invoiceDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/credit-cards/"+cardID+"/invoices", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET invoices = %d %s", rec.Code, rec.Body.String())
	}
	items, _ := decodeList[invoiceDTO](t, rec)
	return items
}

func findInvoice(t *testing.T, items []invoiceDTO, closing string) invoiceDTO {
	t.Helper()
	for _, inv := range items {
		if inv.ClosingDate == closing {
			return inv
		}
	}
	t.Fatalf("fatura %s não encontrada em %+v", closing, items)
	return invoiceDTO{}
}

func cardUsed(t *testing.T, h http.Handler, cookie *http.Cookie, cardID string) (int64, int64) {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/credit-cards/"+cardID, nil, cookie)
	var c cardDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode cartão: %v", err)
	}
	return c.UsedCents, c.AvailableCents
}

func TestPurchaseInstallmentsAcrossInvoices(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")

	// ciclo corrente vazio (fechamento 10, hoje 2026-12-19 → ciclo fecha 2027-01-10)
	empty := getInvoices(t, h, cookie, card.ID)
	if len(empty) != 1 || empty[0].ClosingDate != "2027-01-10" || empty[0].TotalCents != 0 || empty[0].IsClosed {
		t.Fatalf("faturas iniciais = %+v", empty)
	}

	p := createPurchaseAPI(t, h, cookie, map[string]any{
		"credit_card_id": card.ID, "description": "Notebook", "category_id": mercado,
		"total_amount_cents": 1000, "installments_count": 3, "purchase_date": "2026-12-11",
	})
	if p.CreditCardID != card.ID || p.CreditCardName != "Cartão" || p.Category.Name != "Mercado" ||
		p.TotalAmountCents != 1000 || p.InstallmentsCount != 3 || p.PurchaseDate != "2026-12-11" {
		t.Fatalf("compra criada = %+v", p)
	}

	invs := getInvoices(t, h, cookie, card.ID)
	if len(invs) != 3 {
		t.Fatalf("faturas = %d, want 3: %+v", len(invs), invs)
	}
	want := []struct {
		closing, due string
		amount       int64
		num          int
	}{
		{"2027-01-10", "2027-01-20", 334, 1},
		{"2027-02-10", "2027-02-20", 333, 2},
		{"2027-03-10", "2027-03-20", 333, 3},
	}
	for i, w := range want {
		inv := invs[i]
		if inv.ClosingDate != w.closing || inv.DueDate != w.due || inv.TotalCents != w.amount ||
			inv.PaidCents != 0 || inv.OutstandingCents != w.amount || inv.IsClosed {
			t.Errorf("fatura %d = %+v, want closing=%s due=%s amount=%d", i, inv, w.closing, w.due, w.amount)
		}
		if len(inv.Items) != 1 {
			t.Fatalf("fatura %s items = %d", w.closing, len(inv.Items))
		}
		it := inv.Items[0]
		if it.PurchaseID != p.ID || it.Description != "Notebook" || it.Category.Name != "Mercado" ||
			it.InstallmentNumber != w.num || it.InstallmentsCount != 3 || it.AmountCents != w.amount ||
			it.PurchaseDate != "2026-12-11" {
			t.Errorf("item = %+v", it)
		}
	}

	used, avail := cardUsed(t, h, cookie, card.ID)
	if used != 1000 || avail != 499000 {
		t.Errorf("used=%d avail=%d, want 1000/499000", used, avail)
	}
}

func TestPurchaseOnClosingDayAndYearBoundary(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")

	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão 10", "limit_cents": 100000, "closing_day": 10, "due_day": 20})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "No fechamento", "category_id": mercado, "total_amount_cents": 100, "installments_count": 1, "purchase_date": "2026-12-10"})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Virada de ano", "category_id": mercado, "total_amount_cents": 200, "installments_count": 1, "purchase_date": "2026-12-31"})

	invs := getInvoices(t, h, cookie, card.ID)
	dec := findInvoice(t, invs, "2026-12-10")
	if dec.TotalCents != 100 || dec.DueDate != "2026-12-20" || !dec.IsClosed || len(dec.Items) != 1 || dec.Items[0].Description != "No fechamento" {
		t.Errorf("fatura 2026-12-10 = %+v", dec)
	}
	jan := findInvoice(t, invs, "2027-01-10")
	if jan.TotalCents != 200 || jan.DueDate != "2027-01-20" || jan.IsClosed || len(jan.Items) != 1 || jan.Items[0].Description != "Virada de ano" {
		t.Errorf("fatura 2027-01-10 = %+v", jan)
	}

	card28 := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão 28", "limit_cents": 100000, "closing_day": 28, "due_day": 5})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card28.ID, "description": "Fev", "category_id": mercado, "total_amount_cents": 300, "installments_count": 1, "purchase_date": "2026-02-28"})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card28.ID, "description": "Mar", "category_id": mercado, "total_amount_cents": 400, "installments_count": 1, "purchase_date": "2026-03-01"})
	invs28 := getInvoices(t, h, cookie, card28.ID)
	feb := findInvoice(t, invs28, "2026-02-28")
	if feb.TotalCents != 300 || feb.DueDate != "2026-03-05" {
		t.Errorf("fatura 2026-02-28 = %+v", feb)
	}
	mar := findInvoice(t, invs28, "2026-03-28")
	if mar.TotalCents != 400 || mar.DueDate != "2026-04-05" {
		t.Errorf("fatura 2026-03-28 = %+v", mar)
	}
}

func TestPurchaseValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 100000, "closing_day": 10, "due_day": 20})
	archCard := createCardAPI(t, h, cookie, map[string]any{"name": "Arquivado", "limit_cents": 1000, "closing_day": 10, "due_day": 20})
	do(t, h, http.MethodPatch, "/v1/credit-cards/"+archCard.ID, map[string]any{"archived": true}, cookie)
	cardB := createCardAPI(t, h, cookieB, map[string]any{"name": "Cartão B", "limit_cents": 1000, "closing_day": 10, "due_day": 20})

	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	archCat := createCategoryAPI(t, h, cookie, "Velha", "expense")
	do(t, h, http.MethodPatch, "/v1/categories/"+archCat.ID, map[string]any{"archived": true}, cookie)
	catB := categoryIDByName(t, h, cookieB, "Mercado", "expense")

	base := func() map[string]any {
		return map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado,
			"total_amount_cents": 1000, "installments_count": 2, "purchase_date": "2026-12-11"}
	}
	mut := func(fn func(m map[string]any)) map[string]any {
		m := base()
		fn(m)
		return m
	}
	cases := []struct {
		name string
		body map[string]any
	}{
		{"total menor que parcelas", mut(func(m map[string]any) { m["total_amount_cents"] = 2; m["installments_count"] = 3 })},
		{"parcelas zero", mut(func(m map[string]any) { m["installments_count"] = 0 })},
		{"parcelas 61", mut(func(m map[string]any) { m["installments_count"] = 61 })},
		{"categoria income", mut(func(m map[string]any) { m["category_id"] = salario })},
		{"categoria arquivada", mut(func(m map[string]any) { m["category_id"] = archCat.ID })},
		{"cartão arquivado", mut(func(m map[string]any) { m["credit_card_id"] = archCard.ID })},
		{"cartão de outra casa", mut(func(m map[string]any) { m["credit_card_id"] = cardB.ID })},
		{"categoria de outra casa", mut(func(m map[string]any) { m["category_id"] = catB })},
		{"descrição vazia", mut(func(m map[string]any) { m["description"] = "  " })},
		{"data inválida", mut(func(m map[string]any) { m["purchase_date"] = "2026-02-30" })},
		{"cartão inexistente", mut(func(m map[string]any) { m["credit_card_id"] = "00000000-0000-0000-0000-000000000000" })},
		{"total zero", mut(func(m map[string]any) { m["total_amount_cents"] = 0; m["installments_count"] = 1 })},
	}
	for _, c := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/purchases", c.body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("%s: status=%d body=%s, want 400 validation_error", c.name, rec.Code, rec.Body.String())
		}
	}
	if used, _ := cardUsed(t, h, cookie, card.ID); used != 0 {
		t.Errorf("used após inválidas = %d, want 0", used)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/credit-cards/"+cardB.ID+"/invoices", nil, cookie); rec.Code != http.StatusNotFound {
		t.Errorf("invoices de cartão de outra casa = %d, want 404", rec.Code)
	}
}

func TestPurchaseUpdateAndDeleteRecalculates(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 100000, "closing_day": 10, "due_day": 20})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")

	p := createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Compra", "category_id": mercado, "total_amount_cents": 1000, "installments_count": 3, "purchase_date": "2026-12-11"})
	patch, _ := do(t, h, http.MethodPatch, "/v1/purchases/"+p.ID, map[string]any{
		"total_amount_cents": 2000, "installments_count": 2, "purchase_date": "2026-12-12",
		"category_id": lazer, "description": "Compra editada",
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var up purchaseDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &up)
	if up.TotalAmountCents != 2000 || up.InstallmentsCount != 2 || up.PurchaseDate != "2026-12-12" || up.Category.ID != lazer || up.Description != "Compra editada" {
		t.Errorf("PATCH resultado = %+v", up)
	}
	invs := getInvoices(t, h, cookie, card.ID)
	if len(invs) != 2 {
		t.Fatalf("faturas após PATCH = %d, want 2: %+v", len(invs), invs)
	}
	if findInvoice(t, invs, "2027-01-10").TotalCents != 1000 || findInvoice(t, invs, "2027-02-10").TotalCents != 1000 {
		t.Errorf("faturas após PATCH = %+v", invs)
	}
	if used, _ := cardUsed(t, h, cookie, card.ID); used != 2000 {
		t.Errorf("used após PATCH = %d, want 2000", used)
	}

	// validação em PATCH
	badPatch, _ := do(t, h, http.MethodPatch, "/v1/purchases/"+p.ID, map[string]any{"total_amount_cents": 1, "installments_count": 2}, cookie)
	if badPatch.Code != http.StatusBadRequest {
		t.Errorf("PATCH inválido = %d, want 400", badPatch.Code)
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/purchases/"+p.ID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s", del.Code, del.Body.String())
	}
	invs = getInvoices(t, h, cookie, card.ID)
	if len(invs) != 1 || invs[0].ClosingDate != "2027-01-10" || invs[0].TotalCents != 0 || len(invs[0].Items) != 0 {
		t.Errorf("faturas após DELETE = %+v", invs)
	}
	if used, _ := cardUsed(t, h, cookie, card.ID); used != 0 {
		t.Errorf("used após DELETE = %d, want 0", used)
	}
	// sem faturas em aberto, o cartão pode ser arquivado
	if rec, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+card.ID, map[string]any{"archived": true}, cookie); rec.Code != http.StatusOK {
		t.Errorf("arquivar cartão após quitar = %d %s", rec.Code, rec.Body.String())
	}

	// isolamento
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	card2 := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão 2", "limit_cents": 1000, "closing_day": 10, "due_day": 20})
	p2 := createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card2.ID, "description": "X", "category_id": mercado, "total_amount_cents": 100, "installments_count": 1, "purchase_date": "2026-12-11"})
	if rec, _ := do(t, h, http.MethodGet, "/v1/purchases/"+p2.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("GET compra de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/purchases/"+p2.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE compra de outra casa = %d, want 404", rec.Code)
	}
}

func TestPurchaseListFiltersAndPagination(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	card1 := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão 1", "limit_cents": 100000, "closing_day": 10, "due_day": 20})
	card2 := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão 2", "limit_cents": 100000, "closing_day": 15, "due_day": 25})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")

	p1 := createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card1.ID, "description": "Notebook", "category_id": mercado, "total_amount_cents": 1000, "installments_count": 1, "purchase_date": "2026-12-11"})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card1.ID, "description": "Cinema", "category_id": lazer, "total_amount_cents": 100, "installments_count": 1, "purchase_date": "2026-12-12"})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card2.ID, "description": "Mercado", "category_id": mercado, "total_amount_cents": 200, "installments_count": 1, "purchase_date": "2026-12-13"})

	list := func(q string) ([]purchaseDTO, *string) {
		rec, _ := do(t, h, http.MethodGet, "/v1/purchases"+q, nil, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET purchases%s = %d %s", q, rec.Code, rec.Body.String())
		}
		return decodeList[purchaseDTO](t, rec)
	}
	if items, _ := list("?credit_card_id=" + card1.ID); len(items) != 2 {
		t.Errorf("filtro cartão = %d, want 2", len(items))
	}
	if items, _ := list("?category_id=" + mercado); len(items) != 2 {
		t.Errorf("filtro categoria = %d, want 2", len(items))
	}
	if items, _ := list("?search=note"); len(items) != 1 || items[0].ID != p1.ID {
		t.Errorf("filtro busca = %+v", items)
	}
	if items, _ := list("?from=2026-12-12"); len(items) != 2 {
		t.Errorf("filtro from = %d, want 2", len(items))
	}
	page1, cur := list("?limit=2")
	if len(page1) != 2 || cur == nil {
		t.Fatalf("página 1 = %d cursor=%v", len(page1), cur)
	}
	page2, cur2 := list("?limit=2&cursor=" + *cur)
	if len(page2) != 1 || cur2 != nil {
		t.Fatalf("página 2 = %d cursor=%v", len(page2), cur2)
	}
	all := map[string]bool{}
	for _, p := range append(page1, page2...) {
		if all[p.ID] {
			t.Errorf("compra repetida: %s", p.ID)
		}
		all[p.ID] = true
	}
	if len(all) != 3 {
		t.Errorf("total = %d, want 3", len(all))
	}
	bad, _ := do(t, h, http.MethodGet, "/v1/purchases?cursor="+strings.Repeat("x", 8), nil, cookie)
	if bad.Code != http.StatusBadRequest {
		t.Errorf("cursor inválido = %d, want 400", bad.Code)
	}
}
