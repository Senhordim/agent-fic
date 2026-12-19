package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

func TestSpendingByCategory(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")
	card := createCardAPI(t, h, cookie, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})

	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-10-10", "description": "Mercado out", "category_id": mercado, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 30000, "occurred_on": "2026-11-10", "description": "Mercado nov", "category_id": mercado, "bank_account_id": acc.ID})
	createTxAPI(t, h, cookie, map[string]any{"kind": "expense", "amount_cents": 40000, "occurred_on": "2026-12-10", "description": "Mercado dez", "category_id": mercado, "bank_account_id": acc.ID})
	createPurchaseAPI(t, h, cookie, map[string]any{"credit_card_id": card.ID, "description": "Show", "category_id": lazer, "total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-12"})

	rec, _ := do(t, h, http.MethodGet, "/v1/spending-by-category", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("spending = %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		From       string `json:"from"`
		To         string `json:"to"`
		TotalCents int64  `json:"total_cents"`
		ComputedAt string `json:"computed_at"`
		Items      []struct {
			Category struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"category"`
			TotalCents       int64    `json:"total_cents"`
			PreviousAvgCents int64    `json:"previous_avg_cents"`
			ChangePct        *float64 `json:"change_pct"`
			SharePct         float64  `json:"share_pct"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.From != "2026-12-01" || out.To != "2026-12-19" || out.TotalCents != 50000 || out.ComputedAt == "" {
		t.Fatalf("cabeçalho = %+v", out)
	}
	if len(out.Items) != 2 {
		t.Fatalf("itens = %d, want 2: %+v", len(out.Items), out.Items)
	}
	first := out.Items[0]
	if first.Category.Name != "Mercado" || first.Category.ID != mercado || first.TotalCents != 40000 ||
		first.PreviousAvgCents != 20000 || first.ChangePct == nil || *first.ChangePct != 100.0 || first.SharePct != 80.0 {
		t.Errorf("item Mercado = %+v", first)
	}
	second := out.Items[1]
	if second.Category.Name != "Lazer" || second.Category.ID != lazer || second.TotalCents != 10000 ||
		second.PreviousAvgCents != 0 || second.ChangePct != nil || second.SharePct != 20.0 {
		t.Errorf("item Lazer = %+v", second)
	}

	// período anterior sem dados
	prevRec, _ := do(t, h, http.MethodGet, "/v1/spending-by-category?from=2026-11-01&to=2026-11-30", nil, cookie)
	_ = json.Unmarshal(prevRec.Body.Bytes(), &out)
	// média dos 3 meses anteriores a nov (ago/set/out) = 30000/3 = 10000 → variação +200%
	if out.TotalCents != 30000 || len(out.Items) != 1 || out.Items[0].SharePct != 100.0 ||
		out.Items[0].PreviousAvgCents != 10000 || out.Items[0].ChangePct == nil || *out.Items[0].ChangePct != 200.0 {
		t.Errorf("período nov = %+v", out)
	}
}

func TestSpendingZeroData(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	rec, _ := do(t, h, http.MethodGet, "/v1/spending-by-category", nil, cookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items":[]`) ||
		!strings.Contains(rec.Body.String(), `"total_cents":0`) ||
		!strings.Contains(rec.Body.String(), `"from":"2026-12-01"`) ||
		!strings.Contains(rec.Body.String(), `"to":"2026-12-19"`) {
		t.Errorf("vazio = %d %s", rec.Code, rec.Body.String())
	}
}

func TestSpendingValidationAndHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC) }
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	for _, q := range []string{"?from=2026-12-10&to=2026-12-01", "?from=2026-13-01", "?to=abc"} {
		rec, _ := do(t, h, http.MethodGet, "/v1/spending-by-category"+q, nil, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("%s = %d %s, want 400 validation_error", q, rec.Code, rec.Body.String())
		}
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	rec, _ := do(t, h, http.MethodGet, "/v1/spending-by-category", nil, cookieNoHouse)
	if rec.Code != http.StatusForbidden {
		t.Errorf("sem casa = %d, want 403", rec.Code)
	}
}
