package httpapi

import (
	"sync"
	"time"
)

type loginLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	max      int
	window   time.Duration
	now      func() time.Time
}

func newLoginLimiter(now func() time.Time) *loginLimiter {
	return &loginLimiter{
		failures: make(map[string][]time.Time),
		max:      10,
		window:   15 * time.Minute,
		now:      now,
	}
}

// prune remove tentativas fora da janela. Deve ser chamado com l.mu travado.
func (l *loginLimiter) prune(key string) []time.Time {
	cutoff := l.now().Add(-l.window)
	var kept []time.Time
	for _, t := range l.failures[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, key)
	} else {
		l.failures[key] = kept
	}
	return kept
}

func (l *loginLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.prune(key)) < l.max
}

const maxLimiterKeys = 4096

// sweepLocked remove todas as chaves sem falhas dentro da janela.
// Deve ser chamado com l.mu travado.
func (l *loginLimiter) sweepLocked() {
	cutoff := l.now().Add(-l.window)
	for k, ts := range l.failures {
		alive := false
		for _, t := range ts {
			if t.After(cutoff) {
				alive = true
				break
			}
		}
		if !alive {
			delete(l.failures, k)
		}
	}
}

func (l *loginLimiter) recordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, tracked := l.failures[key]; !tracked && len(l.failures) >= maxLimiterKeys {
		l.sweepLocked()
		if len(l.failures) >= maxLimiterKeys {
			// Limite atingido com chaves ativas: não rastreia novas chaves
			// (o login continua permitido; só perde o rate limit por chave nova).
			return
		}
	}
	kept := l.prune(key)
	l.failures[key] = append(kept, l.now())
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}
