package httpapi

import (
	"fmt"
	"testing"
	"time"
)

func TestLoginLimiterBoundsMemory(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	l := newLoginLimiter(func() time.Time { return now })

	for i := 0; i < 5000; i++ {
		l.recordFailure(fmt.Sprintf("u%d@example.com", i))
	}
	if len(l.failures) > 4096 {
		t.Fatalf("map size = %d, want <= 4096 (entradas devem ser limitadas)", len(l.failures))
	}

	now = now.Add(16 * time.Minute)
	l.recordFailure("novo@example.com")
	if len(l.failures) != 1 {
		t.Fatalf("após a janela, tamanho = %d, want 1 (entradas expiradas removidas)", len(l.failures))
	}
	if !l.allow("novo@example.com") {
		t.Error("novo usuário deveria ser permitido")
	}
}
