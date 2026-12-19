package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"agentfic/api/internal/testutil"
)

type bankAccountDTO struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	Institution         string  `json:"institution"`
	Type                string  `json:"type"`
	InitialBalanceCents int64   `json:"initial_balance_cents"`
	BalanceCents        int64   `json:"balance_cents"`
	ArchivedAt          *string `json:"archived_at"`
	CreatedAt           string  `json:"created_at"`
}

func createAccountAPI(t *testing.T, h http.Handler, cookie *http.Cookie, body map[string]any) bankAccountDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/bank-accounts", body, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar conta status = %d body=%s", rec.Code, rec.Body.String())
	}
	var a bankAccountDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode conta: %v", err)
	}
	return a
}

func TestBankAccountCRUDAndBalance(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	a := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "institution": "Nu", "type": "checking", "initial_balance_cents": 100000})
	if a.BalanceCents != 100000 || a.InitialBalanceCents != 100000 || a.Type != "checking" {
		t.Fatalf("conta criada = %+v", a)
	}

	patch, _ := do(t, h, http.MethodPatch, "/v1/bank-accounts/"+a.ID, map[string]any{
		"name": "Nubank Conta", "institution": "Nubank", "type": "savings", "initial_balance_cents": 150000,
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var updated bankAccountDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &updated)
	if updated.Name != "Nubank Conta" || updated.Type != "savings" || updated.BalanceCents != 150000 {
		t.Errorf("após PATCH = %+v", updated)
	}

	get, _ := do(t, h, http.MethodGet, "/v1/bank-accounts/"+a.ID, nil, cookie)
	if get.Code != http.StatusOK {
		t.Fatalf("GET conta = %d", get.Code)
	}

	arch, _ := do(t, h, http.MethodPatch, "/v1/bank-accounts/"+a.ID, map[string]any{"archived": true}, cookie)
	if arch.Code != http.StatusOK {
		t.Fatalf("arquivar = %d %s", arch.Code, arch.Body.String())
	}
	list, _ := do(t, h, http.MethodGet, "/v1/bank-accounts", nil, cookie)
	items, _ := decodeList[bankAccountDTO](t, list)
	if len(items) != 0 {
		t.Errorf("conta arquivada não deveria aparecer: %+v", items)
	}
	all, _ := do(t, h, http.MethodGet, "/v1/bank-accounts?include_archived=true", nil, cookie)
	allItems, _ := decodeList[bankAccountDTO](t, all)
	if len(allItems) != 1 || allItems[0].ArchivedAt == nil {
		t.Errorf("include_archived deveria trazer a conta arquivada: %+v", allItems)
	}
	unarch, _ := do(t, h, http.MethodPatch, "/v1/bank-accounts/"+a.ID, map[string]any{"archived": false}, cookie)
	var unarchived bankAccountDTO
	_ = json.Unmarshal(unarch.Body.Bytes(), &unarchived)
	if unarch.Code != http.StatusOK || unarchived.ArchivedAt != nil {
		t.Errorf("desarquivar = %d %+v", unarch.Code, unarchived)
	}
}

func TestBankAccountDuplicateAndValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	dup, _ := do(t, h, http.MethodPost, "/v1/bank-accounts", map[string]any{"name": "nubank", "type": "cash"}, cookie)
	if dup.Code != http.StatusConflict || errorCode(t, dup) != "conflict" {
		t.Fatalf("duplicata = %d %s, want 409 conflict", dup.Code, dup.Body.String())
	}

	// arquivar libera o nome
	list, _ := do(t, h, http.MethodGet, "/v1/bank-accounts", nil, cookie)
	items, _ := decodeList[bankAccountDTO](t, list)
	if rec, _ := do(t, h, http.MethodPatch, "/v1/bank-accounts/"+items[0].ID, map[string]any{"archived": true}, cookie); rec.Code != http.StatusOK {
		t.Fatalf("arquivar: %d", rec.Code)
	}
	createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "cash"})

	bad := []map[string]any{
		{"name": "", "type": "checking"},
		{"name": "X", "type": "bitcoin"},
		{"name": "Y"},
		{"name": "Z", "type": "other", "institution": "   "}, // institution vazio é permitido após trim? ver implementação: vazio ok
	}
	// ajusta: o último caso é válido (institution opcional); testar apenas os 3 primeiros
	for i, body := range bad[:3] {
		rec, _ := do(t, h, http.MethodPost, "/v1/bank-accounts", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
	// nome com 81 caracteres
	long, _ := do(t, h, http.MethodPost, "/v1/bank-accounts", map[string]any{"name": string(make([]byte, 81)), "type": "cash"}, cookie)
	if long.Code != http.StatusBadRequest {
		t.Errorf("nome longo = %d, want 400", long.Code)
	}
}

func TestBankAccountIsolation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	a := createAccountAPI(t, h, cookieA, map[string]any{"name": "Nubank", "type": "checking"})
	get, _ := do(t, h, http.MethodGet, "/v1/bank-accounts/"+a.ID, nil, cookieB)
	if get.Code != http.StatusNotFound {
		t.Errorf("GET conta de outra casa = %d, want 404", get.Code)
	}
	patch, _ := do(t, h, http.MethodPatch, "/v1/bank-accounts/"+a.ID, map[string]any{"name": "Hack"}, cookieB)
	if patch.Code != http.StatusNotFound {
		t.Errorf("PATCH conta de outra casa = %d, want 404", patch.Code)
	}
	list, _ := do(t, h, http.MethodGet, "/v1/bank-accounts", nil, cookieB)
	items, _ := decodeList[bankAccountDTO](t, list)
	if len(items) != 0 {
		t.Errorf("lista de B não deveria conter conta de A: %+v", items)
	}
}
