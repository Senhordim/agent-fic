package httpapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var errHashGateBusy = errors.New("gate de hash ocupado")

type hashGate struct {
	sem  chan struct{}
	wait time.Duration
}

func newHashGate(limit int, wait time.Duration) *hashGate {
	if limit < 1 {
		limit = 1
	}
	if wait <= 0 {
		wait = time.Second
	}
	return &hashGate{sem: make(chan struct{}, limit), wait: wait}
}

func (g *hashGate) run(ctx context.Context, fn func() error) error {
	timer := time.NewTimer(g.wait)
	defer timer.Stop()
	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
		return fn()
	case <-timer.C:
		return errHashGateBusy
	case <-ctx.Done():
		return ctx.Err()
	}
}

type ipRateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	max    int
	window time.Duration
	now    func() time.Time
}

func newIPRateLimiter(max int, window time.Duration, now func() time.Time) *ipRateLimiter {
	if max < 1 {
		max = 1
	}
	if now == nil {
		now = time.Now
	}
	return &ipRateLimiter{hits: make(map[string][]time.Time), max: max, window: window, now: now}
}

func (l *ipRateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := l.now().Add(-l.window)
	kept := l.hits[key][:0]
	for _, ts := range l.hits[key] {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, l.now())
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	ip := net.ParseIP(host)
	trustedProxy := ip != nil && (ip.IsLoopback() || ip.IsPrivate())
	if trustedProxy || strings.EqualFold(os.Getenv("TRUST_PROXY_HEADERS"), "true") {
		if v := strings.TrimSpace(r.Header.Get("Fly-Client-IP")); v != "" {
			return v
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			first := strings.TrimSpace(strings.Split(xff, ",")[0])
			if first != "" {
				return first
			}
		}
	}
	return host
}
