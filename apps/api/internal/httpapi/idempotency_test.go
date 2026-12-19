package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"agentfic/api/internal/testutil"
)

func doHeaders(t *testing.T, h http.Handler, method, path string, body any, headers map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIdempotentCreateTransactionReplays(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	body := map[string]any{"kind": "expense", "amount_cents": 5000, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID}

	first := doHeaders(t, h, http.MethodPost, "/v1/transactions", body, map[string]string{"Idempotency-Key": "k1"}, cookie)
	if first.Code != http.StatusCreated {
		t.Fatalf("primeira = %d %s", first.Code, first.Body.String())
	}
	if first.Header().Get("Idempotent-Replayed") != "" {
		t.Error("primeira resposta não deveria ter header de replay")
	}
	var tx1 txDTO
	_ = json.Unmarshal(first.Body.Bytes(), &tx1)

	second := doHeaders(t, h, http.MethodPost, "/v1/transactions", body, map[string]string{"Idempotency-Key": "k1"}, cookie)
	if second.Code != http.StatusCreated {
		t.Fatalf("replay = %d %s", second.Code, second.Body.String())
	}
	if second.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("replay deveria ter Idempotent-Replayed: true, veio %q", second.Header().Get("Idempotent-Replayed"))
	}
	var tx2 txDTO
	_ = json.Unmarshal(second.Body.Bytes(), &tx2)
	if tx1.ID != tx2.ID {
		t.Errorf("ids diferentes: %s vs %s", tx1.ID, tx2.ID)
	}
	list, _ := do(t, h, http.MethodGet, "/v1/transactions", nil, cookie)
	items, _ := decodeList[txDTO](t, list)
	if len(items) != 1 {
		t.Errorf("transações = %d, want 1", len(items))
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != -5000 {
		t.Errorf("saldo = %d, want -5000", b)
	}
}

func TestIdempotentKeyBodyMismatch(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	body := map[string]any{"kind": "expense", "amount_cents": 5000, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID}

	if rec := doHeaders(t, h, http.MethodPost, "/v1/transactions", body, map[string]string{"Idempotency-Key": "k1"}, cookie); rec.Code != http.StatusCreated {
		t.Fatalf("primeira = %d", rec.Code)
	}
	body["amount_cents"] = 6000
	rec := doHeaders(t, h, http.MethodPost, "/v1/transactions", body, map[string]string{"Idempotency-Key": "k1"}, cookie)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "conflict" {
		t.Fatalf("mesma key outro body = %d %s, want 409 conflict", rec.Code, rec.Body.String())
	}
}

func TestIdempotentFailedRequestReleases(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	invalid := map[string]any{"kind": "expense", "amount_cents": 0, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID}
	valid := map[string]any{"kind": "expense", "amount_cents": 1000, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID}

	bad := doHeaders(t, h, http.MethodPost, "/v1/transactions", invalid, map[string]string{"Idempotency-Key": "k2"}, cookie)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("inválida = %d, want 400", bad.Code)
	}
	ok := doHeaders(t, h, http.MethodPost, "/v1/transactions", valid, map[string]string{"Idempotency-Key": "k2"}, cookie)
	if ok.Code != http.StatusCreated {
		t.Fatalf("retry válido = %d %s, want 201", ok.Code, ok.Body.String())
	}
	again := doHeaders(t, h, http.MethodPost, "/v1/transactions", valid, map[string]string{"Idempotency-Key": "k2"}, cookie)
	if again.Code != http.StatusCreated || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("replay após sucesso = %d replay=%q", again.Code, again.Header().Get("Idempotent-Replayed"))
	}
}

func TestIdempotentConcurrentSameKey(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	body := map[string]any{"kind": "expense", "amount_cents": 2500, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID}
	raw, _ := json.Marshal(body)

	type result struct {
		status int
		code   string
		replay string
	}
	results := make([]result, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/v1/transactions", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "race-key")
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var env struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &env)
			results[i] = result{status: rec.Code, code: env.Error.Code, replay: rec.Header().Get("Idempotent-Replayed")}
		}(i)
	}
	wg.Wait()

	created, replayOrBusy := 0, 0
	for _, r := range results {
		switch {
		case r.status == http.StatusCreated && r.replay == "":
			created++
		case (r.status == http.StatusCreated && r.replay == "true") || (r.status == http.StatusConflict && r.code == "conflict"):
			replayOrBusy++
		}
	}
	if created != 1 || replayOrBusy != 1 {
		t.Fatalf("resultados concorrentes = %+v, want 1 criação e 1 replay/409", results)
	}
	list, _ := do(t, h, http.MethodGet, "/v1/transactions", nil, cookie)
	items, _ := decodeList[txDTO](t, list)
	if len(items) != 1 {
		t.Errorf("transações = %d, want 1", len(items))
	}
	if b := accountBalance(t, h, cookie, acc.ID); b != -2500 {
		t.Errorf("saldo = %d, want -2500", b)
	}
}

func TestIdempotentTransferReplays(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	accA := createAccountAPI(t, h, cookie, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	accB := createAccountAPI(t, h, cookie, map[string]any{"name": "Itaú", "type": "savings"})
	body := map[string]any{"from_account_id": accA.ID, "to_account_id": accB.ID, "amount_cents": 3000, "occurred_on": "2026-12-15"}

	first := doHeaders(t, h, http.MethodPost, "/v1/transfers", body, map[string]string{"Idempotency-Key": "tr1"}, cookie)
	if first.Code != http.StatusCreated {
		t.Fatalf("transferência = %d %s", first.Code, first.Body.String())
	}
	var tr1 struct {
		TransferGroupID string `json:"transfer_group_id"`
	}
	_ = json.Unmarshal(first.Body.Bytes(), &tr1)
	second := doHeaders(t, h, http.MethodPost, "/v1/transfers", body, map[string]string{"Idempotency-Key": "tr1"}, cookie)
	if second.Code != http.StatusCreated || second.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay = %d replay=%q body=%s", second.Code, second.Header().Get("Idempotent-Replayed"), second.Body.String())
	}
	var tr2 struct {
		TransferGroupID string `json:"transfer_group_id"`
	}
	_ = json.Unmarshal(second.Body.Bytes(), &tr2)
	if tr1.TransferGroupID != tr2.TransferGroupID {
		t.Errorf("grupos diferentes: %s vs %s", tr1.TransferGroupID, tr2.TransferGroupID)
	}
	if b := accountBalance(t, h, cookie, accA.ID); b != 7000 {
		t.Errorf("saldo A = %d, want 7000", b)
	}
	if b := accountBalance(t, h, cookie, accB.ID); b != 3000 {
		t.Errorf("saldo B = %d, want 3000", b)
	}
}

func TestIdempotentKeyTooLong(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	rec := doHeaders(t, h, http.MethodPost, "/v1/transactions", map[string]any{}, map[string]string{"Idempotency-Key": strings.Repeat("k", 256)}, cookie)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Fatalf("key longa = %d %s, want 400 validation_error", rec.Code, rec.Body.String())
	}
}
