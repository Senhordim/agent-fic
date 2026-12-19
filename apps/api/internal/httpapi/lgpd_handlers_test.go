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

func TestExportHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()

	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseA, _ := createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")

	acc := createAccountAPI(t, h, cookieA, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 10000})
	mercado := categoryIDByName(t, h, cookieA, "Mercado", "expense")
	createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 2500, "occurred_on": "2026-12-10",
		"description": "Mercado", "category_id": mercado, "bank_account_id": acc.ID,
	})
	card := createCardAPI(t, h, cookieA, map[string]any{"name": "Cartão", "limit_cents": 500000, "closing_day": 10, "due_day": 20})
	createPurchaseAPI(t, h, cookieA, map[string]any{
		"credit_card_id": card.ID, "description": "Show", "category_id": mercado,
		"total_amount_cents": 10000, "installments_count": 1, "purchase_date": "2026-12-12",
	})
	createDebtAPI(t, h, cookieA, map[string]any{"name": "Empréstimo", "creditor": "Banco", "kind": "loan", "outstanding_balance_cents": 90000})
	salario := categoryIDByName(t, h, cookieA, "Salário", "income")
	createFutureIncomeAPI(t, h, cookieA, map[string]any{
		"description": "Bônus", "amount_cents": 50000, "expected_on": "2026-12-25",
		"category_id": salario, "recurrence": "once",
	})
	threadID := newThreadAPI(t, h, cookieA)
	msgBody := map[string]any{"messages": []map[string]any{
		{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": "Oi"}}},
		{"id": "m2", "role": "assistant", "parts": []map[string]string{{"type": "text", "text": "Olá"}}},
	}}
	if rec, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+threadID+"/messages", msgBody, cookieA); rec.Code != http.StatusOK {
		t.Fatalf("PUT messages = %d %s", rec.Code, rec.Body.String())
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "fake/model", "input_tokens": 10, "output_tokens": 5, "cost_usd": 0.001}, cookieA); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage = %d %s", rec.Code, rec.Body.String())
	}
	householdUUID := mustUUID(t, houseA)
	alertID := uuid.New()
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO alerts (id, household_id, type, severity, title, body, dedupe_key, period)
		 VALUES ($1,$2,'health','warning','Título alerta','Corpo alerta','health','2026-12')`,
		alertID, householdUUID); err != nil {
		t.Fatalf("insert alert: %v", err)
	}
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO health_score_snapshots (household_id, period, score, band, computed_at)
		 VALUES ($1,'2026-12',72,'atencao',$2)`, householdUUID, fixedNow()); err != nil {
		t.Fatalf("insert snapshot: %v", err)
	}

	// Dados da casa B não podem aparecer na exportação de A.
	createAccountAPI(t, h, cookieB, map[string]any{"name": "Conta Secreta B", "type": "checking"})

	rec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieA)
	if rec.Code != http.StatusOK {
		t.Fatalf("export = %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, secret := range []string{"password_hash", "token_hash", "code_hash", "Conta Secreta B", "Casa B"} {
		if strings.Contains(body, secret) {
			t.Errorf("export vazou %q", secret)
		}
	}
	var out struct {
		Version    int    `json:"version"`
		ExportedAt string `json:"exported_at"`
		Household  struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"household"`
		Members              []map[string]any `json:"members"`
		Categories           []map[string]any `json:"categories"`
		BankAccounts         []map[string]any `json:"bank_accounts"`
		Transactions         []map[string]any `json:"transactions"`
		CreditCards          []map[string]any `json:"credit_cards"`
		Purchases            []map[string]any `json:"purchases"`
		CardPayments         []map[string]any `json:"card_payments"`
		FutureIncomes        []map[string]any `json:"future_incomes"`
		Debts                []map[string]any `json:"debts"`
		DebtBalanceUpdates   []map[string]any `json:"debt_balance_updates"`
		Alerts               []map[string]any `json:"alerts"`
		HealthScoreSnapshots []map[string]any `json:"health_score_snapshots"`
		ChatThreads          []map[string]any `json:"chat_threads"`
		ChatMessages         []map[string]any `json:"chat_messages"`
		LLMUsage             []map[string]any `json:"llm_usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	if out.Version != 1 || out.ExportedAt != "2026-12-19T15:00:00Z" {
		t.Errorf("cabeçalho = version %d exported_at %q", out.Version, out.ExportedAt)
	}
	if out.Household.ID != houseA || out.Household.Name != "Casa A" {
		t.Errorf("household = %+v", out.Household)
	}
	if len(out.Members) != 1 || out.Members[0]["email"] != "ana@example.com" {
		t.Errorf("members = %+v", out.Members)
	}
	if len(out.Categories) < 11 {
		t.Errorf("categories = %d, want >= 11", len(out.Categories))
	}
	if len(out.BankAccounts) != 1 || out.BankAccounts[0]["name"] != "Nubank" {
		t.Errorf("bank_accounts = %+v", out.BankAccounts)
	}
	if len(out.Transactions) != 1 || len(out.CreditCards) != 1 || len(out.Purchases) != 1 {
		t.Errorf("transactions=%d cards=%d purchases=%d", len(out.Transactions), len(out.CreditCards), len(out.Purchases))
	}
	if len(out.FutureIncomes) != 1 || len(out.Debts) != 1 || len(out.Alerts) != 1 || len(out.HealthScoreSnapshots) != 1 {
		t.Errorf("future=%d debts=%d alerts=%d snapshots=%d", len(out.FutureIncomes), len(out.Debts), len(out.Alerts), len(out.HealthScoreSnapshots))
	}
	if len(out.ChatThreads) != 1 || len(out.ChatMessages) != 2 || len(out.LLMUsage) != 1 {
		t.Errorf("threads=%d messages=%d usage=%d", len(out.ChatThreads), len(out.ChatMessages), len(out.LLMUsage))
	}
	if out.CardPayments == nil || out.DebtBalanceUpdates == nil {
		t.Errorf("arrays vazios devem ser [] e não null")
	}

	if rec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("export sem cookie = %d, want 401", rec.Code)
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	if rec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieNoHouse); rec.Code != http.StatusForbidden {
		t.Errorf("export sem casa = %d, want 403", rec.Code)
	}
}

func TestDeleteUserAccount(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()

	// Dono apaga a própria conta: casa e dados em cascata, membro fica sem casa.
	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseA, _ := createHousehold(t, h, cookieA, "Casa A")
	createAccountAPI(t, h, cookieA, map[string]any{"name": "Nubank", "type": "checking", "initial_balance_cents": 1000})
	code := createInvite(t, h, cookieA)
	cookieB, _ := registerUser(t, h, "bia@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar convite = %d %s", rec.Code, rec.Body.String())
	}

	if rec, _ := do(t, h, http.MethodDelete, "/v1/me", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("DELETE /v1/me sem cookie = %d, want 401", rec.Code)
	}
	del, cookies := do(t, h, http.MethodDelete, "/v1/me", nil, cookieA)
	if del.Code != http.StatusNoContent {
		t.Fatalf("DELETE /v1/me = %d %s", del.Code, del.Body.String())
	}
	cleared := findCookie(cookies, "fd_session")
	if cleared == nil || cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Errorf("cookie não foi limpo: %+v", cleared)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieA); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /v1/me após delete = %d, want 401", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana@example.com", "password": "segredo123"}); rec.Code != http.StatusUnauthorized {
		t.Errorf("login após delete = %d %s, want 401", rec.Code, rec.Body.String())
	}
	var meB struct {
		Household any `json:"household"`
	}
	recB, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieB)
	if recB.Code != http.StatusOK {
		t.Fatalf("GET /v1/me B = %d", recB.Code)
	}
	_ = json.Unmarshal(recB.Body.Bytes(), &meB)
	if meB.Household != nil {
		t.Errorf("B deveria ficar sem casa: %+v", meB.Household)
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieB); rec.Code != http.StatusForbidden {
		t.Errorf("export B após casa apagada = %d, want 403", rec.Code)
	}
	var households, users, accounts int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM households WHERE id = $1`, mustUUID(t, houseA)).Scan(&households)
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE email = 'ana@example.com'`).Scan(&users)
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM bank_accounts WHERE household_id = $1`, mustUUID(t, houseA)).Scan(&accounts)
	if households != 0 || users != 0 || accounts != 0 {
		t.Errorf("cascata incompleta: households=%d users=%d accounts=%d", households, users, accounts)
	}

	// Membro apaga a própria conta: casa e dados do dono continuam.
	cookieC, _ := registerUser(t, h, "caio@example.com")
	createHousehold(t, h, cookieC, "Casa C")
	createAccountAPI(t, h, cookieC, map[string]any{"name": "Conta C", "type": "checking"})
	codeC := createInvite(t, h, cookieC)
	cookieD, _ := registerUser(t, h, "duda@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": codeC}, cookieD); rec.Code != http.StatusOK {
		t.Fatalf("D aceitar convite = %d", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodDelete, "/v1/me", nil, cookieD); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE membro = %d %s", rec.Code, rec.Body.String())
	}
	var cur currentResponse
	curRec, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, cookieC)
	if curRec.Code != http.StatusOK {
		t.Fatalf("GET current C = %d", curRec.Code)
	}
	_ = json.Unmarshal(curRec.Body.Bytes(), &cur)
	if len(cur.Members) != 1 || cur.Members[0].Email != "caio@example.com" {
		t.Errorf("membros após saída de D = %+v", cur.Members)
	}
	expC, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, cookieC)
	if expC.Code != http.StatusOK || !strings.Contains(expC.Body.String(), "Conta C") {
		t.Errorf("export C = %d, dados do dono deveriam permanecer", expC.Code)
	}
	// E-mail de D fica livre após o hard delete.
	cookieD2, _ := registerUser(t, h, "duda@example.com")
	if rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieD2); rec.Code != http.StatusOK {
		t.Errorf("novo cadastro de D = %d", rec.Code)
	}
}

func TestExportHouseholdScopesChatAndUsageToRequester(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	code := createInvite(t, h, cookieA)
	cookieB, _ := registerUser(t, h, "bia@example.com")
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar convite = %d %s", rec.Code, rec.Body.String())
	}
	threadA := newThreadAPI(t, h, cookieA)
	threadB := newThreadAPI(t, h, cookieB)
	for _, item := range []struct {
		cookie *http.Cookie
		thread string
		text   string
	}{
		{cookieA, threadA, "Segredo da Ana"},
		{cookieB, threadB, "Segredo da Bia"},
	} {
		body := map[string]any{"messages": []map[string]any{
			{"id": "m1", "role": "user", "parts": []map[string]string{{"type": "text", "text": item.text}}},
		}}
		if rec, _ := do(t, h, http.MethodPut, "/v1/chat/threads/"+item.thread+"/messages", body, item.cookie); rec.Code != http.StatusOK {
			t.Fatalf("PUT messages = %d %s", rec.Code, rec.Body.String())
		}
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "modelo-ana", "input_tokens": 10, "output_tokens": 5, "cost_usd": 0.001}, cookieA); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage A = %d %s", rec.Code, rec.Body.String())
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/llm-usage", map[string]any{"model": "modelo-bia", "input_tokens": 10, "output_tokens": 5, "cost_usd": 0.001}, cookieB); rec.Code != http.StatusCreated {
		t.Fatalf("POST usage B = %d %s", rec.Code, rec.Body.String())
	}

	for _, tc := range []struct {
		name       string
		cookie     *http.Cookie
		wantThread string
		wantText   string
		otherText  string
		otherModel string
		wantModel  string
	}{
		{"ana", cookieA, threadA, "Segredo da Ana", "Segredo da Bia", "modelo-bia", "modelo-ana"},
		{"bia", cookieB, threadB, "Segredo da Bia", "Segredo da Ana", "modelo-ana", "modelo-bia"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec, _ := do(t, h, http.MethodGet, "/v1/households/export", nil, tc.cookie)
			if rec.Code != http.StatusOK {
				t.Fatalf("export = %d %s", rec.Code, rec.Body.String())
			}
			body := rec.Body.String()
			for _, secret := range []string{tc.otherText, tc.otherModel} {
				if strings.Contains(body, secret) {
					t.Errorf("export vazou %q", secret)
				}
			}
			var out struct {
				ChatThreads  []map[string]any `json:"chat_threads"`
				ChatMessages []map[string]any `json:"chat_messages"`
				LLMUsage     []map[string]any `json:"llm_usage"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if len(out.ChatThreads) != 1 || out.ChatThreads[0]["id"] != tc.wantThread {
				t.Errorf("threads = %+v", out.ChatThreads)
			}
			if len(out.ChatMessages) != 1 || !strings.Contains(body, tc.wantText) {
				t.Errorf("messages = %+v", out.ChatMessages)
			}
			if len(out.LLMUsage) != 1 || out.LLMUsage[0]["model"] != tc.wantModel {
				t.Errorf("usage = %+v", out.LLMUsage)
			}
		})
	}
}
