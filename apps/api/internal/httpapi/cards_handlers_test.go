package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"agentfic/api/internal/testutil"
)

type cardDTO struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Issuer           string  `json:"issuer"`
	LimitCents       int64   `json:"limit_cents"`
	ClosingDay       int     `json:"closing_day"`
	DueDay           int     `json:"due_day"`
	PaymentAccountID *string `json:"payment_account_id"`
	UsedCents        int64   `json:"used_cents"`
	AvailableCents   int64   `json:"available_cents"`
	ArchivedAt       *string `json:"archived_at"`
	CreatedAt        string  `json:"created_at"`
}

func createCardAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) cardDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/credit-cards", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar cartão status = %d body=%s", rec.Code, rec.Body.String())
	}
	var c cardDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode cartão: %v", err)
	}
	return c
}

func TestCreditCardCRUD(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})

	c := createCardAPI(t, h, cookie, map[string]any{
		"name": "Nubank Ultravioleta", "issuer": "Nu", "limit_cents": 500000,
		"closing_day": 10, "due_day": 20, "payment_account_id": acc.ID,
	})
	if c.UsedCents != 0 || c.AvailableCents != 500000 || c.ClosingDay != 10 || c.DueDay != 20 ||
		c.PaymentAccountID == nil || *c.PaymentAccountID != acc.ID {
		t.Fatalf("cartão criado = %+v", c)
	}

	list, _ := do(t, h, http.MethodGet, "/v1/credit-cards", nil, cookie)
	items, _ := decodeList[cardDTO](t, list)
	if len(items) != 1 || items[0].ID != c.ID {
		t.Errorf("lista = %+v", items)
	}

	patch, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+c.ID, map[string]any{
		"name": "Ultra", "issuer": "Nubank", "limit_cents": 800000, "closing_day": 5, "due_day": 15,
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var up cardDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &up)
	if up.Name != "Ultra" || up.LimitCents != 800000 || up.AvailableCents != 800000 || up.ClosingDay != 5 || up.DueDay != 15 {
		t.Errorf("após PATCH = %+v", up)
	}

	get, _ := do(t, h, http.MethodGet, "/v1/credit-cards/"+c.ID, nil, cookie)
	if get.Code != http.StatusOK {
		t.Fatalf("GET = %d", get.Code)
	}

	arch, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+c.ID, map[string]any{"archived": true}, cookie)
	if arch.Code != http.StatusOK {
		t.Fatalf("arquivar = %d %s", arch.Code, arch.Body.String())
	}
	list, _ = do(t, h, http.MethodGet, "/v1/credit-cards", nil, cookie)
	items, _ = decodeList[cardDTO](t, list)
	if len(items) != 0 {
		t.Errorf("cartão arquivado não deveria aparecer na lista padrão: %+v", items)
	}
	all, _ := do(t, h, http.MethodGet, "/v1/credit-cards?include_archived=true", nil, cookie)
	allItems, _ := decodeList[cardDTO](t, all)
	if len(allItems) != 1 || allItems[0].ArchivedAt == nil {
		t.Errorf("include_archived = %+v", allItems)
	}
	unarch, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+c.ID, map[string]any{"archived": false}, cookie)
	if unarch.Code != http.StatusOK || strings.Contains(unarch.Body.String(), `"archived_at":"`) {
		t.Errorf("desarquivar = %d %s", unarch.Code, unarch.Body.String())
	}
}

func TestCreditCardValidationAndDuplicate(t *testing.T) {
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

	createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 1000, "closing_day": 10, "due_day": 20})
	dup, _ := do(t, h, http.MethodPost, "/v1/credit-cards", map[string]any{"name": "cartão", "limit_cents": 1000, "closing_day": 1, "due_day": 2}, cookie)
	if dup.Code != http.StatusConflict || errorCode(t, dup) != "conflict" {
		t.Errorf("duplicado = %d %s, want 409 conflict", dup.Code, dup.Body.String())
	}

	cases := []map[string]any{
		{"name": "", "limit_cents": 1000, "closing_day": 10, "due_day": 20},
		{"name": strings.Repeat("a", 81), "limit_cents": 1000, "closing_day": 10, "due_day": 20},
		{"name": "X", "limit_cents": -1, "closing_day": 10, "due_day": 20},
		{"name": "X", "limit_cents": 1000, "closing_day": 0, "due_day": 20},
		{"name": "X", "limit_cents": 1000, "closing_day": 10, "due_day": 29},
		{"name": "X", "limit_cents": 1000, "closing_day": 10, "due_day": 20, "payment_account_id": archAcc.ID},
		{"name": "X", "limit_cents": 1000, "closing_day": 10, "due_day": 20, "payment_account_id": accB.ID},
		{"name": "X", "limit_cents": 1000, "closing_day": 10, "due_day": 20, "payment_account_id": "nao-e-uuid"},
	}
	for i, body := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/credit-cards", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}

	c := createCardAPI(t, h, cookie, map[string]any{
		"name": "Com conta", "limit_cents": 1000, "closing_day": 10, "due_day": 20, "payment_account_id": acc.ID,
	})
	clear, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+c.ID, map[string]any{"clear_payment_account": true}, cookie)
	if clear.Code != http.StatusOK {
		t.Fatalf("clear payment account = %d %s", clear.Code, clear.Body.String())
	}
	var cleared cardDTO
	_ = json.Unmarshal(clear.Body.Bytes(), &cleared)
	if cleared.PaymentAccountID != nil {
		t.Errorf("payment_account_id deveria ser null, veio %v", *cleared.PaymentAccountID)
	}
}

func TestCreditCardIsolation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	c := createCardAPI(t, h, cookieA, map[string]any{"name": "Cartão A", "limit_cents": 1000, "closing_day": 10, "due_day": 20})
	if rec, _ := do(t, h, http.MethodGet, "/v1/credit-cards/"+c.ID, nil, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("GET de outra casa = %d, want 404", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPatch, "/v1/credit-cards/"+c.ID, map[string]any{"name": "Hack"}, cookieB); rec.Code != http.StatusNotFound {
		t.Errorf("PATCH de outra casa = %d, want 404", rec.Code)
	}
	list, _ := do(t, h, http.MethodGet, "/v1/credit-cards", nil, cookieB)
	items, _ := decodeList[cardDTO](t, list)
	if len(items) != 0 {
		t.Errorf("lista de B = %+v, want vazia", items)
	}
}
