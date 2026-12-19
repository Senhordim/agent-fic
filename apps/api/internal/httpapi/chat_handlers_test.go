package httpapi

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"agentfic/api/internal/testutil"
)

type threadDTO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func newThreadAPI(t *testing.T, h http.Handler, cookie *http.Cookie) string {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/chat/threads", map[string]any{}, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar thread = %d %s", rec.Code, rec.Body.String())
	}
	var th threadDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &th); err != nil {
		t.Fatalf("decode thread: %v", err)
	}
	if th.Title != "Nova conversa" {
		t.Errorf("title = %q, want Nova conversa", th.Title)
	}
	return th.ID
}

func getThreadAPI(t *testing.T, h http.Handler, cookie *http.Cookie, id string) (threadDTO, []struct {
	ID    string          `json:"id"`
	Role  string          `json:"role"`
	Parts json.RawMessage `json:"parts"`
}) {
	t.Helper()
	rec, _ := do(t, h, http.MethodGet, "/v1/chat/threads/"+id, nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET thread = %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Thread   threadDTO `json:"thread"`
		Messages []struct {
			ID    string          `json:"id"`
			Role  string          `json:"role"`
			Parts json.RawMessage `json:"parts"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode thread: %v", err)
	}
	return out.Thread, out.Messages
}

func TestChatThreadsCRUDAndIsolation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	code := createInvite(t, h, cookieA)
	cookieB, _ := registerUser(t, h, "bia@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar convite: %d", rec.Code)
	}
	cookieC, _ := registerUser(t, h, "caio@example.com")
	createHousehold(t, h, cookieC, "Casa C")

	id := newThreadAPI(t, h, cookieA)

	// lista só do próprio usuário
	listA, _ := do(t, h, http.MethodGet, "/v1/chat/threads", nil, cookieA)
	itemsA, _ := decodeList[threadDTO](t, listA)
	if len(itemsA) != 1 || itemsA[0].ID != id {
		t.Errorf("lista A = %+v", itemsA)
	}
	listB, _ := do(t, h, http.MethodGet, "/v1/chat/threads", nil, cookieB)
	if itemsB, _ := decodeList[threadDTO](t, listB); len(itemsB) != 0 {
		t.Errorf("B (mesma casa) não deveria ver threads de A: %+v", itemsB)
	}

	// PATCH título
	patch, _ := do(t, h, http.MethodPatch, "/v1/chat/threads/"+id, map[string]string{"title": "Minha conversa"}, cookieA)
	if patch.Code != http.StatusOK || !strings.Contains(patch.Body.String(), `"title":"Minha conversa"`) {
		t.Errorf("PATCH título = %d %s", patch.Code, patch.Body.String())
	}
	long, _ := do(t, h, http.MethodPatch, "/v1/chat/threads/"+id, map[string]string{"title": strings.Repeat("a", 81)}, cookieA)
	if long.Code != http.StatusBadRequest {
		t.Errorf("título longo = %d, want 400", long.Code)
	}

	// isolamento: outro usuário da mesma casa e de outra casa → 404
	for name, ck := range map[string]*http.Cookie{"mesma casa": cookieB, "outra casa": cookieC} {
		for _, req := range []struct {
			method, path string
			body         any
		}{
			{http.MethodGet, "/v1/chat/threads/" + id, nil},
			{http.MethodPatch, "/v1/chat/threads/" + id, map[string]string{"title": "Hack"}},
			{http.MethodDelete, "/v1/chat/threads/" + id, nil},
			{http.MethodPut, "/v1/chat/threads/" + id + "/messages", map[string]any{"messages": []map[string]any{{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": "oi"}}}}}},
		} {
			rec, _ := do(t, h, req.method, req.path, req.body, ck)
			if rec.Code != http.StatusNotFound {
				t.Errorf("%s %s (%s) = %d, want 404", req.method, req.path, name, rec.Code)
			}
		}
	}

	get, _ := do(t, h, http.MethodGet, "/v1/chat/threads/"+id, nil, cookieA)
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), `"messages":[]`) {
		t.Errorf("GET thread = %d %s", get.Code, get.Body.String())
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/chat/threads/"+id, nil, cookieB)
	if del.Code != http.StatusNotFound {
		t.Errorf("DELETE por B = %d, want 404", del.Code)
	}
	delA, _ := do(t, h, http.MethodDelete, "/v1/chat/threads/"+id, nil, cookieA)
	if delA.Code != http.StatusNoContent {
		t.Fatalf("DELETE por A = %d", delA.Code)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/chat/threads/"+id, nil, cookieA); rec.Code != http.StatusNotFound {
		t.Errorf("GET após delete = %d, want 404", rec.Code)
	}
}

func TestPutMessagesIdempotentAndAutoTitle(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	id := newThreadAPI(t, h, cookie)

	longText := "Como está minha saúde financeira? Quero entender melhor meus gastos e dívidas."
	body := map[string]any{"messages": []map[string]any{
		{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": longText}}},
		{"id": "m2", "role": "assistant", "parts": []map[string]string{{"type": "text", "text": "Resposta"}}},
	}}
	rec, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+id+"/messages", body, cookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"saved":2`) {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body.String())
	}
	th, msgs := getThreadAPI(t, h, cookie, id)
	if len(msgs) != 2 || msgs[0].ID != "m1" || msgs[1].ID != "m2" || msgs[1].Role != "assistant" {
		t.Fatalf("mensagens = %+v", msgs)
	}
	wantTitle := string([]rune(longText)[:60]) + "…"
	if th.Title != wantTitle {
		t.Errorf("título automático = %q, want %q", th.Title, wantTitle)
	}

	// reenvio idempotente
	rec2, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+id+"/messages", body, cookie)
	if rec2.Code != http.StatusOK {
		t.Fatalf("PUT repetido = %d", rec2.Code)
	}
	if _, msgs2 := getThreadAPI(t, h, cookie, id); len(msgs2) != 2 {
		t.Errorf("após reenvio, mensagens = %d, want 2", len(msgs2))
	}

	// título manual não é sobrescrito
	if p, _ := do(t, h, http.MethodPatch, "/v1/chat/threads/"+id, map[string]string{"title": "Manual"}, cookie); p.Code != http.StatusOK {
		t.Fatalf("PATCH = %d", p.Code)
	}
	body2 := map[string]any{"messages": []map[string]any{
		{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": longText}}},
		{"id": "m2", "role": "assistant", "parts": []map[string]string{{"type": "text", "text": "Resposta"}}},
		{"id": "m3", "role": "assistant", "parts": []map[string]string{{"type": "text", "text": "Mais"}}},
	}}
	if p, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+id+"/messages", body2, cookie); p.Code != http.StatusOK {
		t.Fatalf("PUT 3 msgs = %d %s", p.Code, p.Body.String())
	}
	th3, msgs3 := getThreadAPI(t, h, cookie, id)
	if th3.Title != "Manual" || len(msgs3) != 3 || msgs3[2].ID != "m3" {
		t.Errorf("após 3 msgs: título=%q msgs=%d", th3.Title, len(msgs3))
	}

	bad := []map[string]any{
		{"messages": []map[string]any{{"id": "x", "role": "system", "parts": []any{}}}},
		{"messages": []map[string]any{{"id": "", "role": "user", "parts": []any{}}}},
		{"messages": []map[string]any{{"id": "x", "role": "user", "parts": "texto"}}},
		{"messages": []map[string]any{{"id": "x", "role": "user", "parts": map[string]any{"a": 1}}}},
	}
	for i, b := range bad {
		rec, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+id+"/messages", b, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: %d %s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
}

func TestLLMUsageAndSummary(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	now := fixedNow()
	s.now = func() time.Time { return now }
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	threadID := newThreadAPI(t, h, cookieA)

	u1, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 10, "output_tokens": 20, "cost_usd": 0.001, "latency_ms": 100}, cookieA)
	if u1.Code != http.StatusCreated {
		t.Fatalf("POST usage 1 = %d %s", u1.Code, u1.Body.String())
	}
	u2, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 30, "output_tokens": 40, "cost_usd": 0.002, "latency_ms": 150, "thread_id": threadID}, cookieA)
	if u2.Code != http.StatusCreated {
		t.Fatalf("POST usage 2 = %d %s", u2.Code, u2.Body.String())
	}

	rec, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary", nil, cookieA)
	if rec.Code != http.StatusOK {
		t.Fatalf("summary = %d %s", rec.Code, rec.Body.String())
	}
	type todayDTO struct {
		Date         string  `json:"date"`
		Calls        int     `json:"calls"`
		InputTokens  int     `json:"input_tokens"`
		OutputTokens int     `json:"output_tokens"`
		CostUSD      float64 `json:"cost_usd"`
	}
	var sum struct {
		Month        string   `json:"month"`
		Calls        int      `json:"calls"`
		InputTokens  int      `json:"input_tokens"`
		OutputTokens int      `json:"output_tokens"`
		CostUSD      float64  `json:"cost_usd"`
		Today        todayDTO `json:"today"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &sum)
	if sum.Month != "2026-12" || sum.Calls != 2 || sum.InputTokens != 40 || sum.OutputTokens != 60 || math.Abs(sum.CostUSD-0.003) > 1e-9 {
		t.Errorf("summary = %+v", sum)
	}
	if sum.Today.Date != "2026-12-19" || sum.Today.Calls != 2 || sum.Today.InputTokens != 40 || sum.Today.OutputTokens != 60 || math.Abs(sum.Today.CostUSD-0.003) > 1e-9 {
		t.Errorf("today = %+v", sum.Today)
	}

	// Uso de outro dia (23h de 16/12 em SP = 02h UTC de 17/12) não entra em "hoje".
	now = time.Date(2026, 12, 17, 2, 0, 0, 0, time.UTC)
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 100, "output_tokens": 50, "cost_usd": 0.005}, cookieA); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage antigo = %d %s", rec.Code, rec.Body.String())
	}
	now = fixedNow()
	recOld, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary", nil, cookieA)
	_ = json.Unmarshal(recOld.Body.Bytes(), &sum)
	if sum.Today.Calls != 2 || sum.Today.Date != "2026-12-19" || sum.Calls != 3 {
		t.Errorf("após uso antigo: today=%+v monthCalls=%d", sum.Today, sum.Calls)
	}

	// Fronteira do dia em SP: 02:30Z de 19/12 ainda é 18/12 23:30 em São Paulo.
	now = time.Date(2026, 12, 19, 2, 30, 0, 0, time.UTC)
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 7, "output_tokens": 3, "cost_usd": 0.0005}, cookieA); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage fronteira = %d %s", rec.Code, rec.Body.String())
	}
	recBrd, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary", nil, cookieA)
	_ = json.Unmarshal(recBrd.Body.Bytes(), &sum)
	if sum.Today.Date != "2026-12-18" || sum.Today.Calls != 1 || sum.Today.InputTokens != 7 || sum.Today.OutputTokens != 3 || math.Abs(sum.Today.CostUSD-0.0005) > 1e-9 {
		t.Errorf("today fronteira SP = %+v", sum.Today)
	}
	now = fixedNow()

	prev, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary?month=2026-11", nil, cookieA)
	_ = json.Unmarshal(prev.Body.Bytes(), &sum)
	if sum.Calls != 0 || sum.CostUSD != 0 {
		t.Errorf("summary mês anterior = %+v", sum)
	}
	other, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary", nil, cookieB)
	_ = json.Unmarshal(other.Body.Bytes(), &sum)
	if sum.Calls != 0 {
		t.Errorf("summary de B = %+v, want zeros", sum)
	}

	badCases := []map[string]any{
		{"model": "", "input_tokens": 1},
		{"model": "x", "input_tokens": -1},
		{"model": "x", "cost_usd": -0.1},
		{"model": "x", "thread_id": "00000000-0000-0000-0000-000000000000"},
	}
	for i, b := range badCases {
		rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", b, cookieA)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: %d %s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
	badMonth, _ := do(t, h, http.MethodGet, "/v1/llm-usage/summary?month=2026-13", nil, cookieA)
	if badMonth.Code != http.StatusBadRequest {
		t.Errorf("mês inválido = %d, want 400", badMonth.Code)
	}
}

func TestRateLimitEndpoint(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	now := fixedNow()
	s.now = func() time.Time { return now }
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	type rl struct {
		Allowed       bool `json:"allowed"`
		Used          int  `json:"used"`
		Limit         int  `json:"limit"`
		WindowMinutes int  `json:"window_minutes"`
	}
	get := func(ck *http.Cookie, q string) rl {
		rec, _ := do(t, h, http.MethodGet, "/v1/chat/rate-limit"+q, nil, ck)
		if rec.Code != http.StatusOK {
			t.Fatalf("rate-limit%s = %d %s", q, rec.Code, rec.Body.String())
		}
		var out rl
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}

	if r := get(cookieA, ""); !r.Allowed || r.Used != 0 || r.Limit != 20 || r.WindowMinutes != 60 {
		t.Errorf("inicial = %+v", r)
	}
	for i := 0; i < 2; i++ {
		if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "m", "input_tokens": 1}, cookieA); rec.Code != http.StatusCreated {
			t.Fatalf("usage %d = %d", i, rec.Code)
		}
	}
	if r := get(cookieA, "?limit=2"); r.Allowed || r.Used != 2 || r.Limit != 2 {
		t.Errorf("limite atingido = %+v, want allowed=false used=2", r)
	}
	if r := get(cookieB, "?limit=2"); !r.Allowed || r.Used != 0 {
		t.Errorf("outro usuário = %+v, want allowed=true used=0", r)
	}
	now = now.Add(2 * time.Hour)
	if r := get(cookieA, "?limit=2"); !r.Allowed || r.Used != 0 {
		t.Errorf("após 2h = %+v, want allowed=true used=0", r)
	}
	for _, q := range []string{"?limit=0", "?limit=1001", "?limit=abc"} {
		rec, _ := do(t, h, http.MethodGet, "/v1/chat/rate-limit"+q, nil, cookieA)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("limit inválido %s = %d %s", q, rec.Code, rec.Body.String())
		}
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	rec, _ := do(t, h, http.MethodGet, "/v1/chat/rate-limit", nil, cookieNoHouse)
	if rec.Code != http.StatusForbidden {
		t.Errorf("sem casa = %d, want 403", rec.Code)
	}
}
