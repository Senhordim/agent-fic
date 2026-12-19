package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"agentfic/api/internal/testutil"
)

func TestChangePassword(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")

	if rec, _ := do(t, h, http.MethodPost, "/v1/me/password", map[string]string{
		"current_password": "segredo123", "new_password": "novasenha123",
	}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem cookie = %d, want 401", rec.Code)
	}

	wrong, _ := do(t, h, http.MethodPost, "/v1/me/password", map[string]string{
		"current_password": "errada123", "new_password": "novasenha123",
	}, cookie)
	if wrong.Code != http.StatusUnauthorized || errorCode(t, wrong) != "invalid_credentials" {
		t.Errorf("senha atual errada = %d %s, want 401 invalid_credentials", wrong.Code, wrong.Body.String())
	}
	short, _ := do(t, h, http.MethodPost, "/v1/me/password", map[string]string{
		"current_password": "segredo123", "new_password": "curta",
	}, cookie)
	if short.Code != http.StatusBadRequest || errorCode(t, short) != "validation_error" {
		t.Errorf("senha nova curta = %d %s, want 400 validation_error", short.Code, short.Body.String())
	}

	ok, cookies := do(t, h, http.MethodPost, "/v1/me/password", map[string]string{
		"current_password": "segredo123", "new_password": "novasenha123",
	}, cookie)
	if ok.Code != http.StatusNoContent {
		t.Fatalf("trocar senha = %d %s", ok.Code, ok.Body.String())
	}
	rotated := findCookie(cookies, "fd_session")
	if rotated == nil || rotated.Value == "" || rotated.Value == cookie.Value {
		t.Fatalf("sessão não foi rotacionada: %+v", rotated)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookie); rec.Code != http.StatusUnauthorized {
		t.Errorf("cookie antigo após troca = %d, want 401", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, rotated); rec.Code != http.StatusOK {
		t.Errorf("cookie novo após troca = %d, want 200", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@example.com", "password": "segredo123",
	}); rec.Code != http.StatusUnauthorized {
		t.Errorf("login com senha antiga = %d, want 401", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@example.com", "password": "novasenha123",
	}); rec.Code != http.StatusOK {
		t.Errorf("login com senha nova = %d %s, want 200", rec.Code, rec.Body.String())
	}
}

func TestResetHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()

	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseA, _ := createHousehold(t, h, cookieA, "Casa Reset")
	code := createInvite(t, h, cookieA)
	cookieB, _ := registerUser(t, h, "bia@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar convite = %d", rec.Code)
	}
	cookieC, _ := registerUser(t, h, "caio@example.com")
	createHousehold(t, h, cookieC, "Outra Casa")
	createAccountAPI(t, h, cookieC, map[string]any{"name": "Conta de Fora", "type": "checking"})

	// Popula a casa A.
	createCategoryAPI(t, h, cookieA, "Minha Categoria", "expense")
	acc := createAccountAPI(t, h, cookieA, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 5000})
	mercado := categoryIDByName(t, h, cookieA, "Mercado", "expense")
	createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 1200, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID,
	})
	card := createCardAPI(t, h, cookieA, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	createPurchaseAPI(t, h, cookieA, map[string]any{
		"credit_card_id": card.ID, "description": "Show", "category_id": mercado,
		"total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-12",
	})
	createDebtAPI(t, h, cookieA, map[string]any{"name": "Empréstimo", "kind": "loan", "outstanding_balance_cents": 90000})
	salario := categoryIDByName(t, h, cookieA, "Salário", "income")
	createFutureIncomeAPI(t, h, cookieA, map[string]any{
		"description": "Bônus", "amount_cents": 50000, "expected_on": "2026-12-25",
		"category_id": salario, "recurrence": "once",
	})
	threadID := newThreadAPI(t, h, cookieA)
	if rec, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+threadID+"/messages", map[string]any{
		"messages": []map[string]any{
			{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": "Oi"}}},
		},
	}, cookieA); rec.Code != http.StatusOK {
		t.Fatalf("PUT messages = %d", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 5, "output_tokens": 3}, cookieA); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage = %d", rec.Code)
	}
	houseUUID := mustUUID(t, houseA)
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO alerts (id, household_id, type, severity, title, body, dedupe_key, period)
		 VALUES ($1,$2,'health','warning','Alerta','Corpo','health','2026-12')`,
		uuid.New(), houseUUID); err != nil {
		t.Fatalf("insert alert: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO health_score_snapshots (household_id, period, score, band, computed_at)
		 VALUES ($1,'2026-12',70,'atencao',$2)`, houseUUID, fixedNow()); err != nil {
		t.Fatalf("insert snapshot: %v", err)
	}

	beforeRec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieA)
	var before struct {
		Household struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			CreatedAt string `json:"created_at"`
		} `json:"household"`
	}
	_ = json.Unmarshal(beforeRec.Body.Bytes(), &before)

	// Membro não pode resetar; sem casa 403; sem sessão 401.
	if rec, _ := do(t, h, http.MethodPost, "/v1/households/reset", nil, cookieB); rec.Code != http.StatusForbidden {
		t.Errorf("reset por membro = %d %s, want 403", rec.Code, rec.Body.String())
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/households/reset", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("reset sem cookie = %d, want 401", rec.Code)
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/households/reset", nil, cookieNoHouse); rec.Code != http.StatusForbidden {
		t.Errorf("reset sem casa = %d, want 403", rec.Code)
	}

	reset, _ := do(t, h, http.MethodPost, "/v1/households/reset", nil, cookieA)
	if reset.Code != http.StatusNoContent {
		t.Fatalf("reset = %d %s", reset.Code, reset.Body.String())
	}

	afterRec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieA)
	if afterRec.Code != http.StatusOK {
		t.Fatalf("export após reset = %d %s", afterRec.Code, afterRec.Body.String())
	}
	var after struct {
		Household struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			CreatedAt string `json:"created_at"`
		} `json:"household"`
		Members              []map[string]any `json:"members"`
		Categories           []map[string]any `json:"categories"`
		BankAccounts         []map[string]any `json:"bank_accounts"`
		Transactions         []map[string]any `json:"transactions"`
		CreditCards          []map[string]any `json:"credit_cards"`
		Purchases            []map[string]any `json:"purchases"`
		FutureIncomes        []map[string]any `json:"future_incomes"`
		Debts                []map[string]any `json:"debts"`
		Alerts               []map[string]any `json:"alerts"`
		HealthScoreSnapshots []map[string]any `json:"health_score_snapshots"`
		ChatThreads          []map[string]any `json:"chat_threads"`
		ChatMessages         []map[string]any `json:"chat_messages"`
		LLMUsage             []map[string]any `json:"llm_usage"`
	}
	if err := json.Unmarshal(afterRec.Body.Bytes(), &after); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	if after.Household.ID != before.Household.ID || after.Household.Name != "Casa Reset" ||
		after.Household.CreatedAt != before.Household.CreatedAt {
		t.Errorf("casa mudou no reset: antes=%+v depois=%+v", before.Household, after.Household)
	}
	if len(after.Members) != 2 {
		t.Errorf("membros após reset = %d, want 2", len(after.Members))
	}
	if len(after.Categories) != 11 {
		t.Errorf("categorias após reset = %d, want 11 padrão", len(after.Categories))
	}
	hasDefault, hasCustom := false, false
	for _, c := range after.Categories {
		if c["name"] == "Mercado" {
			hasDefault = true
		}
		if c["name"] == "Minha Categoria" {
			hasCustom = true
		}
	}
	if !hasDefault || hasCustom {
		t.Errorf("categorias padrão=%v custom=%v", hasDefault, hasCustom)
	}
	if len(after.BankAccounts) != 0 || len(after.Transactions) != 0 || len(after.CreditCards) != 0 ||
		len(after.Purchases) != 0 || len(after.FutureIncomes) != 0 || len(after.Debts) != 0 ||
		len(after.Alerts) != 0 || len(after.HealthScoreSnapshots) != 0 ||
		len(after.ChatThreads) != 0 || len(after.ChatMessages) != 0 || len(after.LLMUsage) != 0 {
		t.Errorf("reset deixou dados: accounts=%d tx=%d cards=%d purchases=%d future=%d debts=%d alerts=%d snapshots=%d threads=%d msgs=%d usage=%d",
			len(after.BankAccounts), len(after.Transactions), len(after.CreditCards), len(after.Purchases),
			len(after.FutureIncomes), len(after.Debts), len(after.Alerts), len(after.HealthScoreSnapshots),
			len(after.ChatThreads), len(after.ChatMessages), len(after.LLMUsage))
	}

	// Sessões e vínculos continuam válidos.
	if rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieA); rec.Code != http.StatusOK {
		t.Errorf("dono após reset = %d", rec.Code)
	}
	meB, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieB)
	if meB.Code != http.StatusOK || !json.Valid(meB.Body.Bytes()) || len(after.Members) != 2 {
		t.Errorf("membro após reset = %d %s", meB.Code, meB.Body.String())
	}
	// Outra casa não é afetada.
	expC, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieC)
	if expC.Code != http.StatusOK || !strings.Contains(expC.Body.String(), "Conta de Fora") {
		t.Errorf("reset afetou outra casa: %d", expC.Code)
	}
}
