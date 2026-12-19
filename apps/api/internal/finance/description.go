package finance

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	cpPrefixRe     = regexp.MustCompile(`(?i)^\s*(?:cp|cnpj|conta|ag(?:encia)?)\s*:?\s*[\d./-]+\s*[-–]?\s*`)
	estabPrefixRe  = regexp.MustCompile(`(?i)^\s*(?:no\s+)?estabelecimento\s*:?\s*`)
	mpPrefixRe     = regexp.MustCompile(`(?i)^\s*MP\s*\*?\s*(.+)$`)
	knownBankPref  = regexp.MustCompile(`(?i)^(pix|compra|transfer|ted|doc|boleto|saque|deposito)`)
	pixTransferPre = regexp.MustCompile(`(?i)^(pix|transfer|ted|doc)`)
)

func stripQuotes(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		first, last := v[0], v[len(v)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') ||
			(strings.HasPrefix(v, "“") && strings.HasSuffix(v, "”")) {
			return strings.TrimSpace(v[1 : len(v)-1])
		}
	}
	return v
}

// NormalizeWords remove acentos, baixa caixa e mantém apenas letras/dígitos
// separados por espaço — adequado para chaves de regra e comparação.
func NormalizeWords(s string) string {
	decomposed := norm.NFD.String(s)
	var b strings.Builder
	lastSpace := true
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

// CounterpartyKey extrai o favorecido/estabelecimento de descrições bancárias
// (Pix, compras no débito/crédito) e devolve uma chave normalizada para regras
// de categorização ("lembrar para este favorecido").
func CounterpartyKey(raw string) string {
	original := strings.TrimSpace(raw)
	if original == "" {
		return ""
	}
	key := original
	if idx := strings.Index(original, ":"); idx > 0 {
		prefix := strings.TrimSpace(original[:idx])
		rest := strings.TrimSpace(original[idx+1:])
		body := stripQuotes(rest)
		normPrefix := NormalizeWords(prefix)
		if pixTransferPre.MatchString(normPrefix) {
			cleaned := strings.TrimSpace(cpPrefixRe.ReplaceAllString(body, ""))
			cleaned = strings.TrimRight(cleaned, "-– ")
			if cleaned != "" {
				key = cleaned
			} else {
				key = body
			}
		} else if strings.HasPrefix(normPrefix, "compra") {
			merchant := strings.TrimSpace(estabPrefixRe.ReplaceAllString(body, ""))
			if m := mpPrefixRe.FindStringSubmatch(merchant); len(m) == 2 {
				merchant = m[1]
			}
			merchant = strings.Trim(merchant, "* ")
			if merchant != "" {
				key = merchant
			} else {
				key = body
			}
		} else if knownBankPref.MatchString(normPrefix) || strings.HasPrefix(rest, "\"") || strings.HasPrefix(rest, "“") {
			if body != "" {
				key = body
			}
		}
	}
	normalized := NormalizeWords(key)
	r := []rune(normalized)
	if len(r) > 120 {
		normalized = string(r[:120])
	}
	return strings.TrimSpace(normalized)
}
