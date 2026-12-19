package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type categoryRuleDTO struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	MatchKey   string `json:"match_key"`
	CategoryID string `json:"category_id"`
	Category   struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
	} `json:"category"`
}

func TestCategoryRulesTable(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")

	cases := []struct {
		name       string
		body       map[string]any
		wantStatus int
		wantKey    string
	}{
		{"cria pix", map[string]any{"description": `Pix enviado: "Cp :08561701-Lucas divino de sousa"`, "kind": "expense", "category_id": mercado}, 200, "lucas divino de sousa"},
		{"normaliza variante do pix", map[string]any{"description": `Pix enviado: "Cp:999-LUCAS DIVINO DE SOUSA"`, "kind": "expense", "category_id": mercado}, 200, "lucas divino de sousa"},
		{"cria compra", map[string]any{"description": `Compra no debito: "No estabelecimento MP *SRBATATAS"`, "kind": "expense", "category_id": mercado}, 200, "srbatatas"},
		{"vazio inválido", map[string]any{"description": "   ", "kind": "expense", "category_id": mercado}, 400, ""},
		{"kind inválido", map[string]any{"description": "Mercado", "kind": "transfer", "category_id": mercado}, 400, ""},
		{"categoria de outro kind", map[string]any{"description": "Salario", "kind": "expense", "category_id": salario}, 400, ""},
		{"categoria inexistente", map[string]any{"description": "Mercado", "kind": "expense", "category_id": "00000000-0000-0000-0000-000000000000"}, 400, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, _ := do(t, h, http.MethodPost, "/v1/category-rules", tc.body, cookie)
			if rec.Code != tc.wantStatus {
				t.Fatalf("POST = %d %s, want %d", rec.Code, rec.Body.String(), tc.wantStatus)
			}
			if tc.wantStatus != 200 {
				return
			}
			var out categoryRuleDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if out.MatchKey != tc.wantKey || out.CategoryID != mercado || out.Kind != "expense" {
				t.Errorf("regra = %+v", out)
			}
		})
	}

	rec, _ := do(t, h, http.MethodGet, "/v1/category-rules?kind=expense", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET = %d %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Items []categoryRuleDTO `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Items) != 2 {
		t.Fatalf("regras = %d, want 2: %+v", len(list.Items), list.Items)
	}
	var pixRuleID string
	for _, r := range list.Items {
		if r.MatchKey == "lucas divino de sousa" {
			pixRuleID = r.ID
		}
	}
	if pixRuleID == "" {
		t.Fatal("regra do pix não encontrada")
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/category-rules/"+pixRuleID, nil, cookie)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s", del.Code, del.Body.String())
	}
	delAgain, _ := do(t, h, http.MethodDelete, "/v1/category-rules/"+pixRuleID, nil, cookie)
	if delAgain.Code != http.StatusNotFound {
		t.Errorf("DELETE repetido = %d, want 404", delAgain.Code)
	}

	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	noHouse, _ := do(t, h, http.MethodGet, "/v1/category-rules", nil, cookieNoHouse)
	if noHouse.Code != http.StatusForbidden {
		t.Errorf("sem casa = %d, want 403", noHouse.Code)
	}
}

func TestOFXPreviewAppliesCategoryRule(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	transporte := categoryIDByName(t, h, cookie, "Transporte", "expense")

	ruleRec, _ := do(t, h, http.MethodPost, "/v1/category-rules", map[string]any{
		"description": `Pix enviado: "Uber do Brasil"`, "kind": "expense", "category_id": transporte,
	}, cookie)
	if ruleRec.Code != http.StatusOK {
		t.Fatalf("criar regra = %d %s", ruleRec.Code, ruleRec.Body.String())
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("bank_account_id", acc.ID)
	fw, _ := mw.CreateFormFile("file", "extrato.ofx")
	_, _ = fw.Write([]byte(testOFXFile))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/v1/ofx/preview", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", rec.Code, rec.Body.String())
	}
	var preview ofxPreviewDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var uber *ofxEntryDTO
	for i := range preview.Entries {
		if preview.Entries[i].FitID == "SYN003" {
			uber = &preview.Entries[i]
		}
	}
	if uber == nil || uber.SuggestionSource != "rule" || uber.SuggestedCategoryID == nil || *uber.SuggestedCategoryID != transporte {
		t.Errorf("entrada Uber = %+v", uber)
	}
}
