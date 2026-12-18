package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/store"
	"agentfic/api/internal/testutil"
)

type currentResponse struct {
	Household struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"household"`
	Members []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		JoinedAt string `json:"joined_at"`
	} `json:"members"`
}

func createHousehold(t *testing.T, h http.Handler, cookie *http.Cookie, name string) (string, string) {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/households", map[string]string{"name": name}, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar casa status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Household struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Role string `json:"role"`
		} `json:"household"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode household: %v", err)
	}
	return body.Household.ID, body.Household.Role
}

func createInvite(t *testing.T, h http.Handler, cookie *http.Cookie) string {
	t.Helper()
	rec, _ := do(t, h, http.MethodPost, "/v1/households/invites", nil, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar convite status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Code      string `json:"code"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode invite: %v", err)
	}
	return body.Code
}

func TestCreateHouseholdAndCurrent(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")

	houseID, role := createHousehold(t, h, cookieA, "Casa da Ana")
	if role != "owner" {
		t.Fatalf("role = %q, want owner", role)
	}
	if _, err := uuid.Parse(houseID); err != nil {
		t.Fatalf("household id inválido: %q", houseID)
	}

	rec, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, cookieA)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET current status = %d body=%s", rec.Code, rec.Body.String())
	}
	var cur currentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &cur); err != nil {
		t.Fatalf("decode current: %v", err)
	}
	if cur.Household.ID != houseID || cur.Household.Name != "Casa da Ana" || cur.Household.Role != "owner" {
		t.Errorf("household = %+v", cur.Household)
	}
	if len(cur.Members) != 1 || cur.Members[0].Role != "owner" || cur.Members[0].Email != "ana@example.com" {
		t.Errorf("members = %+v", cur.Members)
	}

	again, _ := do(t, h, http.MethodPost, "/v1/households", map[string]string{"name": "Outra"}, cookieA)
	if again.Code != http.StatusConflict || errorCode(t, again) != "already_in_household" {
		t.Fatalf("segunda casa = %d %s, want 409 already_in_household", again.Code, again.Body.String())
	}

	cookieB, _ := registerUser(t, h, "bia@example.com")
	blank, _ := do(t, h, http.MethodPost, "/v1/households", map[string]string{"name": "   "}, cookieB)
	if blank.Code != http.StatusBadRequest || errorCode(t, blank) != "validation_error" {
		t.Fatalf("nome em branco = %d %s, want 400 validation_error", blank.Code, blank.Body.String())
	}
}

func TestInviteAcceptFlow(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseID, _ := createHousehold(t, h, cookieA, "Casa A")

	rec, _ := do(t, h, http.MethodPost, "/v1/households/invites", nil, cookieA)
	if rec.Code != http.StatusCreated {
		t.Fatalf("convite status = %d body=%s", rec.Code, rec.Body.String())
	}
	var inv struct {
		Code      string `json:"code"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &inv); err != nil {
		t.Fatalf("decode convite: %v", err)
	}
	if !regexp.MustCompile(`^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`).MatchString(inv.Code) {
		t.Fatalf("code = %q fora do formato", inv.Code)
	}
	exp, err := time.Parse(time.RFC3339, inv.ExpiresAt)
	if err != nil {
		t.Fatalf("expires_at inválido: %q", inv.ExpiresAt)
	}
	if d := time.Until(exp); d < 6*24*time.Hour || d > 8*24*time.Hour {
		t.Errorf("expira em %v, want ~7 dias", d)
	}

	cookieB, _ := registerUser(t, h, "bia@example.com")
	messy := " " + strings.ToLower(inv.Code) + " "
	acc, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": messy}, cookieB)
	if acc.Code != http.StatusOK {
		t.Fatalf("aceitar convite status = %d body=%s", acc.Code, acc.Body.String())
	}
	var accBody struct {
		Household struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Role string `json:"role"`
		} `json:"household"`
	}
	if err := json.Unmarshal(acc.Body.Bytes(), &accBody); err != nil {
		t.Fatalf("decode accept: %v", err)
	}
	if accBody.Household.ID != houseID || accBody.Household.Role != "member" || accBody.Household.Name != "Casa A" {
		t.Errorf("household do accept = %+v", accBody.Household)
	}

	curRec, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, cookieB)
	var cur currentResponse
	if err := json.Unmarshal(curRec.Body.Bytes(), &cur); err != nil {
		t.Fatalf("decode current: %v", err)
	}
	if cur.Household.ID != houseID || len(cur.Members) != 2 {
		t.Fatalf("current de B = %+v", cur)
	}
	if cur.Members[0].Role != "owner" || cur.Members[1].Role != "member" {
		t.Errorf("ordem/papéis dos membros = %+v", cur.Members)
	}

	meRec, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieB)
	var me meResponse
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	if me.Household == nil || me.Household.Role != "member" || me.Household.ID != houseID {
		t.Errorf("me.household de B = %+v", me.Household)
	}

	empty, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": "   "}, cookieB)
	if empty.Code != http.StatusBadRequest || errorCode(t, empty) != "validation_error" {
		t.Fatalf("código vazio = %d %s, want 400 validation_error", empty.Code, empty.Body.String())
	}
}

func TestInviteInvalidAndExpired(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, ownerID := registerUser(t, h, "ana@example.com")
	houseID, _ := createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")

	bad, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": "ZZZZ-ZZZZ-ZZZZ-ZZZZ"}, cookieB)
	if bad.Code != http.StatusNotFound || errorCode(t, bad) != "invite_invalid" {
		t.Fatalf("código inexistente = %d %s, want 404 invite_invalid", bad.Code, bad.Body.String())
	}

	expiredCode := "AAAA-BBBB-CCCC-DDDD"
	if err := store.CreateInvite(context.Background(), pool, mustUUID(t, houseID), mustUUID(t, ownerID), auth.HashInviteCode(expiredCode), time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("CreateInvite expirado: %v", err)
	}
	exp, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": expiredCode}, cookieB)
	if exp.Code != http.StatusGone || errorCode(t, exp) != "invite_expired" {
		t.Fatalf("convite expirado = %d %s, want 410 invite_expired", exp.Code, exp.Body.String())
	}

	code := createInvite(t, h, cookieA)
	ok, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB)
	if ok.Code != http.StatusOK {
		t.Fatalf("aceite válido = %d %s", ok.Code, ok.Body.String())
	}
	cookieC, _ := registerUser(t, h, "caio@example.com")
	reuse, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieC)
	if reuse.Code != http.StatusNotFound || errorCode(t, reuse) != "invite_invalid" {
		t.Fatalf("reuso = %d %s, want 404 invite_invalid", reuse.Code, reuse.Body.String())
	}
}

func TestInviteConcurrentAccept(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseID, _ := createHousehold(t, h, cookieA, "Casa A")
	code := createInvite(t, h, cookieA)

	cookieC, _ := registerUser(t, h, "caio@example.com")
	cookieD, _ := registerUser(t, h, "duda@example.com")

	type result struct {
		status int
		body   string
	}
	results := make([]result, 2)
	var wg sync.WaitGroup
	for i, ck := range []*http.Cookie{cookieC, cookieD} {
		wg.Add(1)
		go func(i int, ck *http.Cookie) {
			defer wg.Done()
			raw, _ := json.Marshal(map[string]string{"code": code})
			req := httptest.NewRequest(http.MethodPost, "/v1/invites/accept", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(ck)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			results[i] = result{status: rec.Code, body: rec.Body.String()}
		}(i, ck)
	}
	wg.Wait()

	okCount, invalidCount := 0, 0
	for _, r := range results {
		switch r.status {
		case http.StatusOK:
			okCount++
		case http.StatusNotFound:
			if strings.Contains(r.body, "invite_invalid") {
				invalidCount++
			}
		}
	}
	if okCount != 1 || invalidCount != 1 {
		t.Fatalf("resultados concorrentes = %+v, want 1 sucesso e 1 invite_invalid", results)
	}

	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM household_members WHERE household_id = $1`, houseID).Scan(&count); err != nil {
		t.Fatalf("count membros: %v", err)
	}
	if count != 2 {
		t.Errorf("household_members = %d, want 2 (owner + 1 membro)", count)
	}
}

func TestHouseholdAuthorization(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	cookieA, ownerA := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, _ := registerUser(t, h, "bia@example.com")
	code := createInvite(t, h, cookieA)
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": code}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar: %d %s", rec.Code, rec.Body.String())
	}

	cookieE, ownerE := registerUser(t, h, "eva@example.com")
	createHousehold(t, h, cookieE, "Casa E")

	// member tentando gerar convite
	rec, _ := do(t, h, http.MethodPost, "/v1/households/invites", nil, cookieB)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("member gera convite = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
	// member tentando apagar casa
	rec, _ = do(t, h, http.MethodDelete, "/v1/households", nil, cookieB)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("member apaga casa = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
	// owner de A tentando remover membro de E
	rec, _ = do(t, h, http.MethodDelete, "/v1/households/members/"+ownerE, nil, cookieA)
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Errorf("owner A remove membro de E = %d %s, want 404 not_found", rec.Code, rec.Body.String())
	}
	// owner tentando remover a si mesmo
	rec, _ = do(t, h, http.MethodDelete, "/v1/households/members/"+ownerA, nil, cookieA)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("owner remove a si mesmo = %d %s, want 400 validation_error", rec.Code, rec.Body.String())
	}
	// usuário sem casa gerando convite
	cookieF, _ := registerUser(t, h, "fabio@example.com")
	rec, _ = do(t, h, http.MethodPost, "/v1/households/invites", nil, cookieF)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
		t.Errorf("sem casa gera convite = %d %s, want 403 forbidden", rec.Code, rec.Body.String())
	}
	// garantir que E continua com sua casa e membro
	cur, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, cookieE)
	if cur.Code != http.StatusOK {
		t.Errorf("casa E deveria permanecer intacta: %d", cur.Code)
	}
}

func TestOwnerRemovesMemberAndDeleteHousehold(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")
	cookieB, userB := registerUser(t, h, "bia@example.com")
	codeB := createInvite(t, h, cookieA)
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": codeB}, cookieB); rec.Code != http.StatusOK {
		t.Fatalf("B aceitar: %d %s", rec.Code, rec.Body.String())
	}
	cookieC, _ := registerUser(t, h, "caio@example.com")
	codeC := createInvite(t, h, cookieA)
	if rec, _ := do(t, h, http.MethodPost, "/v1/invites/accept", map[string]string{"code": codeC}, cookieC); rec.Code != http.StatusOK {
		t.Fatalf("C aceitar: %d %s", rec.Code, rec.Body.String())
	}

	rem, _ := do(t, h, http.MethodDelete, "/v1/households/members/"+userB, nil, cookieA)
	if rem.Code != http.StatusNoContent {
		t.Fatalf("remover B status = %d body=%s", rem.Code, rem.Body.String())
	}
	if rec, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, cookieB); rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Errorf("current de B após remoção = %d %s, want 404 not_found", rec.Code, rec.Body.String())
	}
	meB, _ := do(t, h, http.MethodGet, "/v1/me", nil, cookieB)
	var me meResponse
	if err := json.Unmarshal(meB.Body.Bytes(), &me); err != nil || me.Household != nil {
		t.Errorf("me de B após remoção = %s, want household null", meB.Body.String())
	}
	if _, role := createHousehold(t, h, cookieB, "Casa B"); role != "owner" {
		t.Errorf("B deveria conseguir criar nova casa como owner, role = %q", role)
	}

	del, _ := do(t, h, http.MethodDelete, "/v1/households", nil, cookieA)
	if del.Code != http.StatusNoContent {
		t.Fatalf("apagar casa status = %d body=%s", del.Code, del.Body.String())
	}
	for _, ck := range []*http.Cookie{cookieA, cookieC} {
		meRec, _ := do(t, h, http.MethodGet, "/v1/me", nil, ck)
		var m meResponse
		if err := json.Unmarshal(meRec.Body.Bytes(), &m); err != nil || m.Household != nil {
			t.Errorf("me após apagar casa = %d %s, want household null", meRec.Code, meRec.Body.String())
		}
		curRec, _ := do(t, h, http.MethodGet, "/v1/households/current", nil, ck)
		if curRec.Code != http.StatusNotFound {
			t.Errorf("current após apagar casa = %d, want 404", curRec.Code)
		}
	}
	login, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana@example.com", "password": "segredo123"})
	if login.Code != http.StatusOK {
		t.Errorf("login após apagar casa = %d %s, want 200", login.Code, login.Body.String())
	}
}

func TestMalformedIDs(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookieA, "Casa A")

	rec, _ := do(t, h, http.MethodDelete, "/v1/households/members/nao-e-uuid", nil, cookieA)
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Fatalf("uuid inválido = %d %s, want 404 not_found", rec.Code, rec.Body.String())
	}
	put, _ := do(t, h, http.MethodPut, "/v1/households/members/"+uuid.NewString(), nil, cookieA)
	if put.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT na rota de membros = %d, want 405", put.Code)
	}
}
