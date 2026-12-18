package auth

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestSessionToken(t *testing.T) {
	raw, hash, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken error = %v", err)
	}
	if len(raw) != 43 {
		t.Errorf("len(raw) = %d, want 43", len(raw))
	}
	if len(hash) != 32 {
		t.Errorf("len(hash) = %d, want 32", len(hash))
	}
	if !bytes.Equal(hash, HashToken(raw)) {
		t.Error("hash não corresponde a sha256(raw)")
	}
	raw2, _, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken 2 error = %v", err)
	}
	if raw == raw2 {
		t.Error("dois tokens de sessão iguais")
	}
}

func TestInviteCode(t *testing.T) {
	display, hash, err := NewInviteCode()
	if err != nil {
		t.Fatalf("NewInviteCode error = %v", err)
	}
	re := regexp.MustCompile(`^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`)
	if !re.MatchString(display) {
		t.Errorf("display = %q, não casa com o formato esperado", display)
	}
	if !bytes.Equal(hash, HashInviteCode(display)) {
		t.Error("hash não corresponde a HashInviteCode(display)")
	}
	messy := " " + strings.ToLower(display) + " "
	if !bytes.Equal(HashInviteCode(messy), hash) {
		t.Errorf("HashInviteCode(%q) difere de HashInviteCode(display)", messy)
	}
	if got := NormalizeInviteCode("abcd-efgh"); got != "ABCDEFGH" {
		t.Errorf("NormalizeInviteCode(abcd-efgh) = %q, want ABCDEFGH", got)
	}
	if got := NormalizeInviteCode(" ab cd-efgh "); got != "ABCDEFGH" {
		t.Errorf("NormalizeInviteCode com espaços = %q, want ABCDEFGH", got)
	}
}
