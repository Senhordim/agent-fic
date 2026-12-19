package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"agentfic/api/internal/testutil"
)

type categoryDTO struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Color      string  `json:"color"`
	Icon       string  `json:"icon"`
	ArchivedAt *string `json:"archived_at"`
	CreatedAt  string  `json:"created_at"`
}

func createCategoryAPI(t *testing.T, h http.Handler, cookie *http.Cookie, name, kind string) categoryDTO {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/categories", map[string]string{"name": name, "kind": kind}, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar categoria status = %d body=%s", rec.Code, rec.Body.String())
	}
	var c categoryDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("decode category: %v", err)
	}
	return c
}

func TestCategoryDefaultsSeeded(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	rec, _ := do(t, h, http.MethodGet, "/v1/categories", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET categories = %d %s", rec.Code, rec.Body.String())
	}
	items, _ := decodeList[categoryDTO](t, rec)
	if len(items) != 11 {
		t.Fatalf("len = %d, want 11 (%+v)", len(items), items)
	}
	income, expense := 0, 0
	names := map[string]bool{}
	for _, c := range items {
		names[c.Name] = true
		switch c.Kind {
		case "income":
			income++
		case "expense":
			expense++
		}
	}
	if income != 2 || expense != 9 {
		t.Errorf("income=%d expense=%d, want 2/9", income, expense)
	}
	for _, want := range []string{"Salário", "Outros ganhos", "Dívidas", "Mercado"} {
		if !names[want] {
			t.Errorf("categoria padrão %q ausente", want)
		}
	}
}

func TestCategoryCRUD(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	c := createCategoryAPI(t, h, cookie, "  Pets ", "expense")
	if c.Name != "Pets" || c.Color != "#64748b" || c.Icon != "circle" || c.ArchivedAt != nil {
		t.Fatalf("categoria criada = %+v", c)
	}

	rec, _ := do(t, h, http.MethodGet, "/v1/categories?kind=expense", nil, cookie)
	items, _ := decodeList[categoryDTO](t, rec)
	found := false
	for _, it := range items {
		if it.ID == c.ID {
			found = true
		}
		if it.Kind != "expense" {
			t.Errorf("filtro kind=expense trouxe %q", it.Kind)
		}
	}
	if !found {
		t.Error("categoria criada não aparece na listagem")
	}

	patch, _ := do(t, h, http.MethodPatch, "/v1/categories/"+c.ID, map[string]any{
		"name": "Pets e Vet", "color": "#10b981", "icon": "paw-print",
	}, cookie)
	if patch.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", patch.Code, patch.Body.String())
	}
	var updated categoryDTO
	_ = json.Unmarshal(patch.Body.Bytes(), &updated)
	if updated.Name != "Pets e Vet" || updated.Color != "#10b981" || updated.Icon != "paw-print" {
		t.Errorf("após PATCH = %+v", updated)
	}

	arch, _ := do(t, h, http.MethodPatch, "/v1/categories/"+c.ID, map[string]any{"archived": true}, cookie)
	if arch.Code != http.StatusOK {
		t.Fatalf("arquivar = %d %s", arch.Code, arch.Body.String())
	}
	var archived categoryDTO
	_ = json.Unmarshal(arch.Body.Bytes(), &archived)
	if archived.ArchivedAt == nil {
		t.Fatal("archived_at deveria estar preenchido")
	}

	def, _ := do(t, h, http.MethodGet, "/v1/categories", nil, cookie)
	defItems, _ := decodeList[categoryDTO](t, def)
	for _, it := range defItems {
		if it.ID == c.ID {
			t.Error("categoria arquivada não deveria aparecer na listagem padrão")
		}
	}
	all, _ := do(t, h, http.MethodGet, "/v1/categories?include_archived=true", nil, cookie)
	allItems, _ := decodeList[categoryDTO](t, all)
	found = false
	for _, it := range allItems {
		if it.ID == c.ID {
			found = it.ArchivedAt != nil
		}
	}
	if !found {
		t.Error("categoria arquivada deveria aparecer com include_archived=true")
	}

	unarch, _ := do(t, h, http.MethodPatch, "/v1/categories/"+c.ID, map[string]any{"archived": false}, cookie)
	var unarchived categoryDTO
	_ = json.Unmarshal(unarch.Body.Bytes(), &unarchived)
	if unarch.Code != http.StatusOK || unarchived.ArchivedAt != nil {
		t.Errorf("desarquivar = %d %+v", unarch.Code, unarchived)
	}
}

func TestCategoryDuplicateCaseInsensitive(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")

	createCategoryAPI(t, h, cookieA, "Pets", "expense")
	dup, _ := do(t, h, http.MethodPost, "/v1/categories", map[string]string{"name": "pets", "kind": "expense"}, cookieA)
	if dup.Code != http.StatusConflict || errorCode(t, dup) != "conflict" {
		t.Fatalf("duplicata = %d %s, want 409 conflict", dup.Code, dup.Body.String())
	}
	// mesmo nome em outro kind é permitido
	createCategoryAPI(t, h, cookieA, "Pets", "income")

	// outra casa pode ter o mesmo nome
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	createCategoryAPI(t, h, cookieB, "Pets", "expense")
}

func TestCategoryDeleteUnused(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	c := createCategoryAPI(t, h, cookieA, "Temp", "expense")
	crossDel, _ := do(t, h, http.MethodDelete, "/v1/categories/"+c.ID, nil, cookieB)
	if crossDel.Code != http.StatusNotFound {
		t.Fatalf("DELETE de outra casa = %d, want 404", crossDel.Code)
	}
	crossPatch, _ := do(t, h, http.MethodPatch, "/v1/categories/"+c.ID, map[string]any{"name": "Hack"}, cookieB)
	if crossPatch.Code != http.StatusNotFound {
		t.Fatalf("PATCH de outra casa = %d, want 404", crossPatch.Code)
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/categories/"+c.ID, nil, cookieA)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s, want 204", del.Code, del.Body.String())
	}
	rec, _ := do(t, h, http.MethodGet, "/v1/categories?include_archived=true", nil, cookieA)
	items, _ := decodeList[categoryDTO](t, rec)
	for _, it := range items {
		if it.ID == c.ID {
			t.Error("categoria apagada ainda aparece")
		}
	}
	again, _ := do(t, h, http.MethodDelete, "/v1/categories/"+c.ID, nil, cookieA)
	if again.Code != http.StatusNotFound {
		t.Errorf("DELETE repetido = %d, want 404", again.Code)
	}
}

func TestCategoryValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")

	bodies := []map[string]any{
		{"name": "", "kind": "expense"},
		{"name": strings.Repeat("a", 41), "kind": "expense"},
		{"name": "X", "kind": "other"},
		{"name": "X", "kind": "expense", "color": "red"},
		{"name": "X", "kind": "expense", "icon": strings.Repeat("i", 41)},
		{"name": "X"},
	}
	for i, body := range bodies {
		rec, _ := do(t, h, http.MethodPost, "/v1/categories", body, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
}

func TestFinanceRoutesRequireHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "semcasa@example.com")

	rec, _ := do(t, h, http.MethodGet, "/v1/categories", nil, cookie)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Fatalf("sem casa = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
}
