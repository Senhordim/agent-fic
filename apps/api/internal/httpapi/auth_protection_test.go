package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/testutil"
)

func postJSON(h http.Handler, path string, body any, remote string) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if remote != "" {
		req.RemoteAddr = remote
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPasswordHashGateLimitsConcurrency(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.hashGate = newHashGate(2, 5*time.Second)
	var active, maxActive int32
	s.hashPassword = func(password string, p auth.PasswordParams) (string, error) {
		cur := atomic.AddInt32(&active, 1)
		for {
			old := atomic.LoadInt32(&maxActive)
			if cur <= old || atomic.CompareAndSwapInt32(&maxActive, old, cur) {
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		return auth.HashPassword(password, p)
	}
	h := s.Handler()
	const n = 6
	var wg sync.WaitGroup
	codes := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := postJSON(h, "/v1/auth/register", map[string]string{
				"email":    "user" + string(rune('a'+i)) + "@example.com",
				"name":     "User",
				"password": "segredo123",
			}, "127.0.0.1:"+string(rune('1'+i)))
			codes <- rec.Code
		}(i)
	}
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != http.StatusCreated {
			t.Errorf("register status = %d, want 201", code)
		}
	}
	if got := atomic.LoadInt32(&maxActive); got > 2 {
		t.Errorf("máximo de hashes simultâneos = %d, want <= 2", got)
	}
}

func TestPasswordHashGateBusyReturns503(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.hashGate = newHashGate(1, 20*time.Millisecond)
	started := make(chan struct{})
	release := make(chan struct{})
	s.hashPassword = func(password string, p auth.PasswordParams) (string, error) {
		close(started)
		<-release
		return auth.HashPassword(password, p)
	}
	h := s.Handler()
	var wg sync.WaitGroup
	wg.Add(1)
	var firstCode int
	go func() {
		defer wg.Done()
		firstCode = postJSON(h, "/v1/auth/register", map[string]string{
			"email": "busy1@example.com", "name": "Busy", "password": "segredo123",
		}, "127.0.0.1:1001").Code
	}()
	<-started
	second := postJSON(h, "/v1/auth/register", map[string]string{
		"email": "busy2@example.com", "name": "Busy", "password": "segredo123",
	}, "127.0.0.1:1002")
	close(release)
	wg.Wait()
	if second.Code != http.StatusServiceUnavailable || errorCode(t, second) != codeUnavailable {
		t.Errorf("segundo register = %d %s, want 503 %s", second.Code, second.Body.String(), codeUnavailable)
	}
	if firstCode != http.StatusCreated {
		t.Errorf("primeiro register = %d, want 201", firstCode)
	}
}

func TestAuthIPRateLimit(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.authIPLimiter = newIPRateLimiter(2, time.Minute, func() time.Time { return s.now() })
	h := s.Handler()
	body := map[string]string{"email": "none@example.com", "password": "segredo123"}
	for i := 0; i < 2; i++ {
		rec := postJSON(h, "/v1/auth/login", body, "127.0.0.1:5000")
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("requisição %d bloqueada cedo demais", i+1)
		}
	}
	blocked := postJSON(h, "/v1/auth/login", body, "127.0.0.1:5000")
	if blocked.Code != http.StatusTooManyRequests || errorCode(t, blocked) != codeRateLimited {
		t.Errorf("terceira requisição = %d %s, want 429 rate_limited", blocked.Code, blocked.Body.String())
	}
	// IP diferente (via proxy confiável loopback) não é bloqueado.
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewReader(mustJSON(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Fly-Client-IP", "203.0.113.10")
	req.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusTooManyRequests {
		t.Errorf("IP diferente não deveria estar bloqueado")
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
