package ofx

import (
	"strings"
	"testing"
	"time"
)

func sampleOFX(transactions string) string {
	return `OFXHEADER:100
DATA:OFXSGML
VERSION:102
SECURITY:NONE
ENCODING:USASCII
CHARSET:1252

<OFX>
<BANKMSGSRSV1>
<STMTTRNRS>
<STMTRS>
<CURDEF>BRL</CURDEF>
<BANKACCTFROM>
<BANKID>077</BANKID>
<BRANCHID>0001-9</BRANCHID>
<ACCTID>1234567</ACCTID>
<ACCTTYPE>CHECKING</ACCTTYPE>
</BANKACCTFROM>
<BANKTRANLIST>
<DTSTART>20261201</DTSTART>
<DTEND>20261215</DTEND>
` + transactions + `
</BANKTRANLIST>
</STMTRS>
</STMTTRNRS>
</BANKMSGSRSV1>
</OFX>`
}

func TestParseSGMLEntries(t *testing.T) {
	raw := sampleOFX(`
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261218120000[-3:BRT]
<TRNAMT>-123.45
<FITID>fit-1
<MEMO>Pix &amp; Café
</STMTTRN>
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20261219
<TRNAMT>2500.00
<FITID>fit-2
<MEMO>
<NAME>Salário ACME
</STMTTRN>
`)
	st, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if st.BankID != "077" || st.AccountID != "1234567" || st.AccountType != "CHECKING" {
		t.Errorf("meta = %+v", st)
	}
	if FormatDate(st.PeriodStart) != "2026-12-01" || FormatDate(st.PeriodEnd) != "2026-12-15" {
		t.Errorf("period = %s..%s", FormatDate(st.PeriodStart), FormatDate(st.PeriodEnd))
	}
	if len(st.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(st.Entries))
	}
	e := st.Entries[0]
	if e.FitID != "fit-1" || e.Kind != "expense" || e.AmountCents != 12345 ||
		FormatDate(e.OccurredOn) != "2026-12-18" || e.Description != "Pix & Café" || e.TRNType != "PAYMENT" {
		t.Errorf("entry 0 = %+v (date %s)", e, FormatDate(e.OccurredOn))
	}
	e = st.Entries[1]
	if e.FitID != "fit-2" || e.Kind != "income" || e.AmountCents != 250000 ||
		e.Description != "Salário ACME" || e.Name != "Salário ACME" || e.TRNType != "CREDIT" {
		t.Errorf("entry 1 = %+v", e)
	}
}

func TestParseSGMLWithoutClosingLeafTags(t *testing.T) {
	raw := sampleOFX(`
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261205
<TRNAMT>-10,50
<FITID>fit-3
<MEMO>Padaria
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20261206
<TRNAMT>+100.00
<FITID>fit-4
<NAME>Reembolso
`)
	st, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(st.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(st.Entries))
	}
	if st.Entries[0].Description != "Padaria" || st.Entries[0].AmountCents != 1050 || st.Entries[0].Kind != "expense" {
		t.Errorf("entry 0 = %+v", st.Entries[0])
	}
	if st.Entries[1].Description != "Reembolso" || st.Entries[1].AmountCents != 10000 || st.Entries[1].Kind != "income" {
		t.Errorf("entry 1 = %+v", st.Entries[1])
	}
}

func TestParseWindows1252Fallback(t *testing.T) {
	// 0xE9 é "é" em Windows-1252 e byte inválido em UTF-8.
	data := []byte(sampleOFX(`
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20261206
<TRNAMT>50.00
<FITID>fit-win
<MEMO>Cr` + "\xe9" + `dito recebido
`))
	st, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(st.Entries) != 1 || st.Entries[0].Description != "Crédito recebido" {
		t.Errorf("descrição cp1252 = %q", st.Entries[0].Description)
	}
}

func TestParseMissingFITIDFallback(t *testing.T) {
	raw := sampleOFX(`
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261205
<TRNAMT>-20.00
<MEMO>Sem FITID
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261205
<TRNAMT>-20.00
<MEMO>Sem FITID
</STMTTRN>
`)
	st1, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	st2, _ := Parse([]byte(raw))
	if len(st1.Entries) != 2 {
		t.Fatalf("entries = %d", len(st1.Entries))
	}
	id1, id2 := st1.Entries[0].FitID, st1.Entries[1].FitID
	if !strings.HasPrefix(id1, "fallback:") || !strings.HasPrefix(id2, "fallback:") || id1 == id2 {
		t.Errorf("fallbacks = %q, %q", id1, id2)
	}
	if st2.Entries[0].FitID != id1 || st2.Entries[1].FitID != id2 {
		t.Errorf("fallback não determinístico: %q/%q vs %q/%q", st2.Entries[0].FitID, st2.Entries[1].FitID, id1, id2)
	}
}

func TestParseDisambiguatesDuplicateFITID(t *testing.T) {
	raw := sampleOFX(`
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261205
<TRNAMT>-20.00
<FITID>dup
<MEMO>Um
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261206
<TRNAMT>-30.00
<FITID>dup
<MEMO>Dois
</STMTTRN>
`)
	st, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse duplicado: %v", err)
	}
	if len(st.Entries) != 2 || st.Entries[0].FitID == st.Entries[1].FitID || st.Entries[1].FitID != "dup~2" {
		t.Errorf("fitids = %+v", st.Entries)
	}
}

func TestParseRejectsInvalidFiles(t *testing.T) {
	cases := map[string]string{
		"sem lançamentos":   sampleOFX(""),
		"sem STMTRS":        "<OFX><BANKMSGSRSV1></BANKMSGSRSV1></OFX>",
		"valor inválido":    sampleOFX(`<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>20261205<TRNAMT>abc<FITID>z<MEMO>X</STMTTRN>`),
		"data inválida":     sampleOFX(`<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>20261399<TRNAMT>-10.00<FITID>z<MEMO>X</STMTTRN>`),
		"FITID muito longo": sampleOFX(`<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>20261205<TRNAMT>-10.00<FITID>` + strings.Repeat("a", 201) + `<MEMO>X</STMTTRN>`),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(raw)); err == nil {
				t.Errorf("Parse deveria falhar para %s", name)
			}
		})
	}
}

func TestParseFallsBackPeriodFromEntries(t *testing.T) {
	raw := strings.Replace(sampleOFX(`
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261203
<TRNAMT>-10.00
<FITID>a
<MEMO>A
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261209
<TRNAMT>-10.00
<FITID>b
<MEMO>B
</STMTTRN>
`), "<DTSTART>20261201</DTSTART>\n<DTEND>20261215</DTEND>\n", "", 1)
	st, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if FormatDate(st.PeriodStart) != "2026-12-03" || FormatDate(st.PeriodEnd) != "2026-12-09" {
		t.Errorf("period = %s..%s", FormatDate(st.PeriodStart), FormatDate(st.PeriodEnd))
	}
	if st.PeriodStart.Location() != time.UTC {
		t.Errorf("period location = %v, want UTC", st.PeriodStart.Location())
	}
}

func TestParseIgnoresZeroAmount(t *testing.T) {
	raw := sampleOFX(`<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>20261205<TRNAMT>0.00<FITID>z1<MEMO>Zero</STMTTRN>` +
		`<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>20261206<TRNAMT>-10.00<FITID>z2<MEMO>Dez</STMTTRN>`)
	st, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if st.IgnoredZero != 1 || len(st.Entries) != 1 || st.Entries[0].Description != "Dez" {
		t.Errorf("entries=%d ignored=%d", len(st.Entries), st.IgnoredZero)
	}
}

func TestFallbackFitIDStableAcrossOverlappingPeriods(t *testing.T) {
	entry := func(day, memo string) string {
		return `<STMTTRN><TRNTYPE>PAYMENT<DTPOSTED>202603` + day + `<TRNAMT>-15.00<MEMO>` + memo + `</STMTTRN>`
	}
	firstRaw := sampleOFX(entry("02", "Padaria") + entry("10", "Mercado") + entry("15", "Cafe"))
	secondRaw := sampleOFX(entry("10", "Mercado") + entry("15", "Cafe") + entry("25", "Farmacia"))
	first, err := Parse([]byte(firstRaw))
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := Parse([]byte(secondRaw))
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	byDate := map[string]string{}
	for _, e := range first.Entries {
		byDate[e.OccurredOn.Format("2006-01-02")] = e.FitID
	}
	for _, e := range second.Entries {
		if e.OccurredOn.Format("2006-01-02") == "2026-03-10" || e.OccurredOn.Format("2006-01-02") == "2026-03-15" {
			if byDate[e.OccurredOn.Format("2006-01-02")] != e.FitID {
				t.Errorf("fitid instável em %s: %q vs %q", e.OccurredOn, byDate[e.OccurredOn.Format("2006-01-02")], e.FitID)
			}
		}
	}
}
