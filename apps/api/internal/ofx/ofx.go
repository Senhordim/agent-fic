package ofx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

type Entry struct {
	Index       int
	FitID       string
	TRNType     string
	OccurredOn  time.Time
	AmountCents int64 // valor absoluto em centavos
	Kind        string
	Description string
	Memo        string
	Name        string
}

type Statement struct {
	BankID      string
	AccountID   string
	AccountType string
	PeriodStart time.Time
	PeriodEnd   time.Time
	Entries     []Entry
	IgnoredZero int
}

func FormatDate(d time.Time) string { return d.Format("2006-01-02") }

func decodeText(data []byte) string {
	if utf8.Valid(data) {
		return strings.TrimPrefix(string(data), "\ufeff")
	}
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(data)
	if err == nil {
		return strings.TrimPrefix(string(decoded), "\ufeff")
	}
	return string(data)
}

func findBlock(text, openTag, closeTag string) (string, bool) {
	openRe := regexp.MustCompile(`(?i)<` + openTag + `>`)
	loc := openRe.FindStringIndex(text)
	if loc == nil {
		return "", false
	}
	rest := text[loc[1]:]
	closeRe := regexp.MustCompile(`(?i)</` + closeTag + `>`)
	if cl := closeRe.FindStringIndex(rest); cl != nil {
		if next := openRe.FindStringIndex(rest); next == nil || cl[0] < next[0] {
			return rest[:cl[0]], true
		}
	}
	if next := openRe.FindStringIndex(rest); next != nil {
		return rest[:next[0]], true
	}
	return rest, true
}

func fieldValue(block, tag string) string {
	re := regexp.MustCompile(`(?i)<` + regexp.QuoteMeta(tag) + `>\s*([^<\r\n]*)`)
	m := re.FindStringSubmatch(block)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(m[1]))
}

func extractTransactions(text string) []string {
	openRe := regexp.MustCompile(`(?i)<STMTTRN>`)
	closeRe := regexp.MustCompile(`(?i)</STMTTRN>`)
	endRe := regexp.MustCompile(`(?i)</BANKTRANLIST>`)
	positions := openRe.FindAllStringIndex(text, -1)
	blocks := make([]string, 0, len(positions))
	for i, loc := range positions {
		start := loc[1]
		nextOpen := len(text)
		if i+1 < len(positions) {
			nextOpen = positions[i+1][0]
		}
		end := nextOpen
		if cl := closeRe.FindStringIndex(text[start:]); cl != nil {
			closePos := start + cl[0]
			if closePos < end {
				end = closePos
			}
		}
		if er := endRe.FindStringIndex(text[start:]); er != nil {
			endPos := start + er[0]
			if endPos < end {
				end = endPos
			}
		}
		if end < start {
			end = start
		}
		blocks = append(blocks, text[start:end])
	}
	return blocks
}

func parseOFXDate(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if len(s) < 8 {
		return time.Time{}, fmt.Errorf("data OFX inválida")
	}
	day := s[:8]
	for i := 0; i < 8; i++ {
		if day[i] < '0' || day[i] > '9' {
			return time.Time{}, fmt.Errorf("data OFX inválida")
		}
	}
	t, err := time.Parse("20060102", day)
	if err != nil {
		return time.Time{}, fmt.Errorf("data OFX inválida")
	}
	return t.UTC(), nil
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseAmountCents(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("valor OFX vazio")
	}
	s = strings.ReplaceAll(s, " ", "")
	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("valor OFX inválido")
	}
	var intPart, fracPart string
	switch {
	case strings.Contains(s, ".") && strings.Contains(s, ","):
		s = strings.ReplaceAll(s, ".", "")
		parts := strings.Split(s, ",")
		if len(parts) != 2 {
			return 0, fmt.Errorf("valor OFX inválido")
		}
		intPart, fracPart = parts[0], parts[1]
	case strings.Contains(s, ","):
		s = strings.ReplaceAll(s, ".", "")
		parts := strings.Split(s, ",")
		if len(parts) != 2 {
			return 0, fmt.Errorf("valor OFX inválido")
		}
		intPart, fracPart = parts[0], parts[1]
	case strings.Contains(s, "."):
		parts := strings.Split(s, ".")
		if len(parts) != 2 {
			return 0, fmt.Errorf("valor OFX inválido")
		}
		intPart, fracPart = parts[0], parts[1]
	default:
		intPart = s
	}
	if intPart == "" {
		intPart = "0"
	}
	if !allDigits(intPart) || (fracPart != "" && (!allDigits(fracPart) || len(fracPart) > 2)) {
		return 0, fmt.Errorf("valor OFX inválido")
	}
	fracPart = (fracPart + "00")[:2]
	cents, err := strconv.ParseInt(intPart+fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor OFX inválido")
	}
	if negative {
		cents = -cents
	}
	return cents, nil
}

func cleanDisplay(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func fallbackFitID(date time.Time, signedCents int64, kind, desc string, occurrence int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%s|%s|%d", FormatDate(date), signedCents, kind, desc, occurrence)))
	return "fallback:" + hex.EncodeToString(sum[:12])
}

// Parse lê um extrato OFX de conta bancária (SGML ou XML) em valores inteiros.
func Parse(data []byte) (Statement, error) {
	text := decodeText(data)
	if len(strings.TrimSpace(text)) == 0 {
		return Statement{}, fmt.Errorf("arquivo OFX vazio")
	}
	upper := strings.ToUpper(text)
	if !strings.Contains(upper, "<STMTRS>") || strings.Contains(upper, "<CCSTMTRS>") {
		return Statement{}, fmt.Errorf("OFX não suportado: envie um extrato de conta bancária")
	}
	var st Statement
	if block, ok := findBlock(text, "BANKACCTFROM", "BANKACCTFROM"); ok {
		st.BankID = fieldValue(block, "BANKID")
		st.AccountID = fieldValue(block, "ACCTID")
		st.AccountType = fieldValue(block, "ACCTTYPE")
	}

	blocks := extractTransactions(text)
	if len(blocks) == 0 {
		return Statement{}, fmt.Errorf("arquivo OFX sem lançamentos")
	}
	st.Entries = make([]Entry, 0, len(blocks))
	seenFitIDs := make(map[string]bool, len(blocks))
	fallbackOccurrences := make(map[string]int)
	var minDate, maxDate time.Time
	for i, block := range blocks {
		rawDate := fieldValue(block, "DTPOSTED")
		if rawDate == "" {
			return Statement{}, fmt.Errorf("lançamento %d sem data (DTPOSTED)", i+1)
		}
		occurredOn, err := parseOFXDate(rawDate)
		if err != nil {
			return Statement{}, fmt.Errorf("lançamento %d: %v", i+1, err)
		}
		rawAmount := fieldValue(block, "TRNAMT")
		signedCents, err := parseAmountCents(rawAmount)
		if err != nil {
			return Statement{}, fmt.Errorf("lançamento %d: %v", i+1, err)
		}
		if signedCents == 0 {
			st.IgnoredZero++
			continue
		}
		kind := "income"
		amountCents := signedCents
		if signedCents < 0 {
			kind = "expense"
			amountCents = -signedCents
		}
		memo := cleanDisplay(fieldValue(block, "MEMO"))
		name := cleanDisplay(fieldValue(block, "NAME"))
		desc := memo
		if desc == "" {
			desc = name
		}
		if desc == "" {
			desc = "Lançamento OFX"
		}
		desc = truncateRunes(desc, 120)
		memo = truncateRunes(memo, 120)
		name = truncateRunes(name, 120)

		fitid := strings.TrimSpace(fieldValue(block, "FITID"))
		if fitid == "" {
			sig := fmt.Sprintf("%s|%d|%s|%s", FormatDate(occurredOn), signedCents, kind, desc)
			occ := fallbackOccurrences[sig]
			fallbackOccurrences[sig] = occ + 1
			fitid = fallbackFitID(occurredOn, signedCents, kind, desc, occ)
		} else if seenFitIDs[fitid] {
			base := fitid
			for n := 2; ; n++ {
				suffix := "~" + strconv.Itoa(n)
				candidate := base
				if utf8.RuneCountInString(candidate)+len(suffix) > 200 {
					r := []rune(candidate)
					candidate = string(r[:200-len(suffix)])
				}
				candidate += suffix
				if !seenFitIDs[candidate] {
					fitid = candidate
					break
				}
			}
		}
		if utf8.RuneCountInString(fitid) > 200 {
			return Statement{}, fmt.Errorf("lançamento %d: FITID muito longo", i+1)
		}
		seenFitIDs[fitid] = true

		if minDate.IsZero() || occurredOn.Before(minDate) {
			minDate = occurredOn
		}
		if maxDate.IsZero() || occurredOn.After(maxDate) {
			maxDate = occurredOn
		}
		st.Entries = append(st.Entries, Entry{
			Index: i, FitID: fitid, TRNType: strings.ToUpper(fieldValue(block, "TRNTYPE")),
			OccurredOn: occurredOn, AmountCents: amountCents, Kind: kind,
			Description: desc, Memo: memo, Name: name,
		})
	}

	if raw := fieldValue(text, "DTSTART"); raw != "" {
		d, err := parseOFXDate(raw)
		if err != nil {
			return Statement{}, fmt.Errorf("DTSTART inválido")
		}
		st.PeriodStart = d
	} else {
		st.PeriodStart = minDate
	}
	if raw := fieldValue(text, "DTEND"); raw != "" {
		d, err := parseOFXDate(raw)
		if err != nil {
			return Statement{}, fmt.Errorf("DTEND inválido")
		}
		st.PeriodEnd = d
	} else {
		st.PeriodEnd = maxDate
	}
	if st.PeriodStart.After(st.PeriodEnd) {
		return Statement{}, fmt.Errorf("período inválido no OFX")
	}
	return st, nil
}
