package auth

import (
	"errors"
	"strings"
	"testing"
)

var fastParams = PasswordParams{Memory: 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}

func TestHashPasswordRoundTrip(t *testing.T) {
	enc, err := HashPassword("segredo123", fastParams)
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	if !strings.HasPrefix(enc, "$argon2id$") {
		t.Fatalf("encoded = %q, want $argon2id$ prefix", enc)
	}
	ok, err := VerifyPassword("segredo123", enc)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword(correct) = %v, %v; want true, nil", ok, err)
	}
	ok, err = VerifyPassword("outra", enc)
	if err != nil || ok {
		t.Fatalf("VerifyPassword(wrong) = %v, %v; want false, nil", ok, err)
	}
}

func TestHashPasswordUniqueSalt(t *testing.T) {
	a, err := HashPassword("segredo123", fastParams)
	if err != nil {
		t.Fatalf("HashPassword a error = %v", err)
	}
	b, err := HashPassword("segredo123", fastParams)
	if err != nil {
		t.Fatalf("HashPassword b error = %v", err)
	}
	if a == b {
		t.Fatal("dois hashes da mesma senha são iguais; salt não é único")
	}
	for _, enc := range []string{a, b} {
		ok, err := VerifyPassword("segredo123", enc)
		if err != nil || !ok {
			t.Fatalf("VerifyPassword = %v, %v; want true, nil", ok, err)
		}
	}
}

func TestVerifyPasswordMalformed(t *testing.T) {
	valid, err := HashPassword("segredo123", fastParams)
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	for _, bad := range []string{"nada", "$argon2id$v=19$m=1", valid[:len(valid)-6]} {
		if _, err := VerifyPassword("segredo123", bad); err == nil {
			t.Errorf("VerifyPassword(%q) error = nil, want error", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("1234567"); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("7 chars: err = %v, want ErrPasswordTooShort", err)
	}
	if err := ValidatePassword("12345678"); err != nil {
		t.Errorf("8 chars: err = %v, want nil", err)
	}
	if err := ValidatePassword(strings.Repeat("a", 129)); !errors.Is(err, ErrPasswordTooLong) {
		t.Errorf("129 chars: err = %v, want ErrPasswordTooLong", err)
	}
	if err := ValidatePassword(strings.Repeat("a", 128)); err != nil {
		t.Errorf("128 chars: err = %v, want nil", err)
	}
	if err := ValidatePassword(" áéíóúçã"); err != nil {
		t.Errorf("8+ bytes unicode: err = %v, want nil", err)
	}
}
