package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/config"
	"agentfic/api/internal/store"
	"agentfic/api/internal/testutil"
)

func testCfg() config.Config {
	return config.Config{CookieName: "fd_session", SessionTTL: 720 * time.Hour}
}

func mustUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	u, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("uuid inválido %q: %v", s, err)
	}
	return u
}

func do(t *testing.T, h http.Handler, method, path string, body any, cookies ...*http.Cookie) (*httptest.ResponseRecorder, []*http.Cookie) {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, rec.Result().Cookies()
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code == "" {
		t.Fatalf("resposta não é envelope de erro: status=%d body=%s", rec.Code, rec.Body.String())
	}
	return env.Error.Code
}

type meResponse struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"user"`
	Household *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"household"`
}

func registerUser(t *testing.T, h http.Handler, email string) (*http.Cookie, string) {
	t.Helper()
	rec, cookies := do(t, h, http.MethodPost, "/v1/auth/register", map[string]string{
		"email": email, "name": "Usuário", "password": "segredo123",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d body=%s", rec.Code, rec.Body.String())
	}
	c := findCookie(cookies, "fd_session")
	if c == nil {
		t.Fatalf("register não setou cookie fd_session: %v", cookies)
	}
	meRec, _ := do(t, h, http.MethodGet, "/v1/me", nil, c)
	var me meResponse
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil || me.User.ID == "" {
		t.Fatalf("GET /v1/me após register: %d %s", meRec.Code, meRec.Body.String())
	}
	return c, me.User.ID
}

func TestRegisterLoginMeLogoutFlow(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	rec, cookies := do(t, h, http.MethodPost, "/v1/auth/register", map[string]string{
		"email": "ana@example.com", "name": "Ana", "password": "segredo123",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d body=%s", rec.Code, rec.Body.String())
	}
	c := findCookie(cookies, "fd_session")
	if c == nil {
		t.Fatal("cookie fd_session ausente no register")
	}
	if !c.HttpOnly {
		t.Error("cookie deveria ser HttpOnly")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", c.SameSite)
	}
	if c.Path != "/" {
		t.Errorf("Path = %q, want /", c.Path)
	}

	meRec, _ := do(t, h, http.MethodGet, "/v1/me", nil, c)
	if meRec.Code != http.StatusOK {
		t.Fatalf("GET /v1/me status = %d body=%s", meRec.Code, meRec.Body.String())
	}
	var me meResponse
	if err := json.Unmarshal(meRec.Body.Bytes(), &me); err != nil {
		t.Fatalf("me json: %v", err)
	}
	if me.User.Email != "ana@example.com" {
		t.Errorf("me.user.email = %q", me.User.Email)
	}
	if me.Household != nil {
		t.Errorf("me.household = %+v, want nil", *me.Household)
	}

	logoutRec, logoutCookies := do(t, h, http.MethodPost, "/v1/auth/logout", nil, c)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", logoutRec.Code)
	}
	if logoutRec.Body.Len() != 0 {
		t.Errorf("logout body = %q, want vazio", logoutRec.Body.String())
	}
	if lc := findCookie(logoutCookies, "fd_session"); lc == nil || lc.MaxAge >= 0 {
		t.Errorf("logout deveria limpar o cookie (MaxAge<0), veio %+v", lc)
	}

	afterLogout, _ := do(t, h, http.MethodGet, "/v1/me", nil, c)
	if afterLogout.Code != http.StatusUnauthorized || errorCode(t, afterLogout) != "unauthenticated" {
		t.Fatalf("me após logout = %d %s, want 401 unauthenticated", afterLogout.Code, afterLogout.Body.String())
	}

	loginRec, loginCookies := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@example.com", "password": "segredo123",
	})
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", loginRec.Code, loginRec.Body.String())
	}
	c2 := findCookie(loginCookies, "fd_session")
	if c2 == nil {
		t.Fatal("login não setou cookie")
	}
	meRec2, _ := do(t, h, http.MethodGet, "/v1/me", nil, c2)
	if meRec2.Code != http.StatusOK {
		t.Fatalf("me com cookie novo = %d", meRec2.Code)
	}
}

func TestRegisterEmailVariants(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	rec, _ := do(t, h, http.MethodPost, "/v1/auth/register", map[string]string{
		"email": " Ana@Example.com ", "name": "Ana", "password": "segredo123",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d body=%s", rec.Code, rec.Body.String())
	}

	dup, _ := do(t, h, http.MethodPost, "/v1/auth/register", map[string]string{
		"email": "ana@example.com", "name": "Ana 2", "password": "segredo123",
	})
	if dup.Code != http.StatusConflict || errorCode(t, dup) != "email_taken" {
		t.Fatalf("register duplicado = %d %s, want 409 email_taken", dup.Code, dup.Body.String())
	}

	login, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": " ANA@EXAMPLE.COM", "password": "segredo123",
	})
	if login.Code != http.StatusOK {
		t.Fatalf("login com variação = %d body=%s", login.Code, login.Body.String())
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()
	registerUser(t, h, "bia@example.com")

	wrong, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "bia@example.com", "password": "senhaerrada",
	})
	if wrong.Code != http.StatusUnauthorized || errorCode(t, wrong) != "invalid_credentials" {
		t.Fatalf("senha errada = %d %s", wrong.Code, wrong.Body.String())
	}
	unknown, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "naoexiste@example.com", "password": "segredo123",
	})
	if unknown.Code != http.StatusUnauthorized || errorCode(t, unknown) != "invalid_credentials" {
		t.Fatalf("e-mail inexistente = %d %s", unknown.Code, unknown.Body.String())
	}
	missing, _ := do(t, h, http.MethodPost, "/v1/auth/login", `{"email":"x@y.co"}`)
	if missing.Code != http.StatusBadRequest || errorCode(t, missing) != "validation_error" {
		t.Fatalf("sem senha = %d %s, want 400 validation_error", missing.Code, missing.Body.String())
	}
}

func TestRegisterValidation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	cases := []map[string]string{
		{"email": "ok@example.com", "name": "Ana", "password": "1234567"},
		{"email": "invalido", "name": "Ana", "password": "segredo123"},
		{"email": "ok@example.com", "name": "  ", "password": "segredo123"},
	}
	for i, body := range cases {
		rec, _ := do(t, h, http.MethodPost, "/v1/auth/register", body)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("caso %d: status=%d body=%s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
}

func TestMeRejectsBadSession(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	rec, _ := do(t, h, http.MethodGet, "/v1/me", nil)
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" {
		t.Fatalf("sem cookie = %d %s", rec.Code, rec.Body.String())
	}

	rec, _ = do(t, h, http.MethodGet, "/v1/me", nil, &http.Cookie{Name: "fd_session", Value: "aleatorio-invalido"})
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" {
		t.Fatalf("cookie inválido = %d %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req.Header.Set("Authorization", "Bearer")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" {
		t.Fatalf("Authorization malformado = %d %s", rec.Code, rec.Body.String())
	}
}

func TestExpiredSessionRejected(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	h := s.Handler()
	_, userID := registerUser(t, h, "carla@example.com")

	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	if err := store.CreateSession(context.Background(), pool, mustUUID(t, userID), hash, s.now().Add(-time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	rec, _ := do(t, h, http.MethodGet, "/v1/me", nil, &http.Cookie{Name: "fd_session", Value: raw})
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" {
		t.Fatalf("sessão expirada = %d %s, want 401 unauthenticated", rec.Code, rec.Body.String())
	}
}

func TestMeRenewsSession(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	h := s.Handler()
	_, userID := registerUser(t, h, "duda@example.com")

	raw, hash, _ := auth.NewSessionToken()
	if err := store.CreateSession(context.Background(), pool, mustUUID(t, userID), hash, s.now().Add(10*24*time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	rec, cookies := do(t, h, http.MethodGet, "/v1/me", nil, &http.Cookie{Name: "fd_session", Value: raw})
	if rec.Code != http.StatusOK {
		t.Fatalf("me status = %d body=%s", rec.Code, rec.Body.String())
	}
	renewed := findCookie(cookies, "fd_session")
	if renewed == nil || renewed.Value != raw {
		t.Fatalf("esperava Set-Cookie de renovação com o mesmo token, veio %+v", renewed)
	}
	if time.Until(renewed.Expires) < 29*24*time.Hour {
		t.Errorf("expiração renovada = %v, want ~30 dias", renewed.Expires)
	}
}

func TestLoginRateLimit(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	h := s.Handler()
	registerUser(t, h, "eva@example.com")

	now := time.Now()
	s.now = func() time.Time { return now }

	for i := 0; i < 10; i++ {
		rec, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
			"email": "eva@example.com", "password": "errada",
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("tentativa %d: status = %d, want 401", i+1, rec.Code)
		}
	}
	blocked, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "eva@example.com", "password": "segredo123",
	})
	if blocked.Code != http.StatusTooManyRequests || errorCode(t, blocked) != "rate_limited" {
		t.Fatalf("11ª tentativa = %d %s, want 429 rate_limited", blocked.Code, blocked.Body.String())
	}

	now = now.Add(16 * time.Minute)
	ok, _ := do(t, h, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "eva@example.com", "password": "segredo123",
	})
	if ok.Code != http.StatusOK {
		t.Fatalf("após janela = %d %s, want 200", ok.Code, ok.Body.String())
	}
}

func TestMalformedJSON(t *testing.T) {
	pool := testutil.NewTestPool(t)
	h := NewServer(testCfg(), pool).Handler()

	bad, _ := do(t, h, http.MethodPost, "/v1/auth/login", "{")
	if bad.Code != http.StatusBadRequest || errorCode(t, bad) != "validation_error" {
		t.Fatalf("json malformado = %d %s", bad.Code, bad.Body.String())
	}

	big := `{"email":"a@b.co","password":"` + strings.Repeat("x", 1<<20) + `"}`
	huge, _ := do(t, h, http.MethodPost, "/v1/auth/login", big)
	if huge.Code != http.StatusRequestEntityTooLarge || errorCode(t, huge) != "payload_too_large" {
		t.Fatalf("corpo grande = %d %s, want 413 payload_too_large", huge.Code, huge.Body.String())
	}

	unknown, _ := do(t, h, http.MethodPost, "/v1/auth/login", `{"email":"a@b.co","password":"x","extra":1}`)
	if unknown.Code != http.StatusBadRequest || errorCode(t, unknown) != "validation_error" {
		t.Fatalf("campo desconhecido = %d %s", unknown.Code, unknown.Body.String())
	}
}
