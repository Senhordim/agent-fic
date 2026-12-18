package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"strings"
)

var inviteBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewSessionToken() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, HashToken(raw), nil
}

func HashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))
	return h[:]
}

func NewInviteCode() (display string, hash []byte, err error) {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	enc := inviteBase32.EncodeToString(b) // 16 chars A-Z2-7
	display = enc[0:4] + "-" + enc[4:8] + "-" + enc[8:12] + "-" + enc[12:16]
	return display, HashInviteCode(display), nil
}

func NormalizeInviteCode(input string) string {
	var sb strings.Builder
	for _, r := range strings.ToUpper(input) {
		if (r >= 'A' && r <= 'Z') || (r >= '2' && r <= '7') {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func HashInviteCode(input string) []byte {
	h := sha256.Sum256([]byte(NormalizeInviteCode(input)))
	return h[:]
}
