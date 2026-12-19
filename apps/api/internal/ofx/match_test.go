package ofx

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestSimilarDescription(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{`Pix enviado: "Cp :18236120-Lais Braz Collares"`, "Lais Braz Collares", true},
		{"Supermercado Baratao", "SUPERMERCADO BARATÃO", true},
		{"Compra no debito: \"No estabelecimento PALATO RESTAURANTE\"", "Palato Restaurante", true},
		{"Uber do Brasil Tecnologia Ltda", "Supermercado Baratao", false},
		{"Pix recebido: Salario ACME", "Salário", true},
		{"A", "B", false},
	}
	for _, tc := range cases {
		if got := SimilarDescription(tc.a, tc.b); got != tc.want {
			t.Errorf("SimilarDescription(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestMatchByFITID(t *testing.T) {
	existing := []ExistingTxn{{
		ID: uuid.New(), OccurredOn: day(2026, 12, 5), AmountCents: 8500, Kind: "expense",
		Description: "Supermercado", ImportFitID: ptr("fit-1"),
	}}
	entries := []Entry{{Index: 0, FitID: "fit-1", OccurredOn: day(2026, 12, 5), AmountCents: 8500, Kind: "expense", Description: "Outra desc"}}
	out := Match(entries, existing)
	if out.Statuses[0] != StatusAlreadyImported {
		t.Errorf("status = %q, want already_imported", out.Statuses[0])
	}
	if len(out.MatchedTxnID) != 0 {
		t.Errorf("matched txn = %v, should be empty", out.MatchedTxnID)
	}
}

func TestMatchFuzzyDescriptionAndDateWindow(t *testing.T) {
	txID := uuid.New()
	existing := []ExistingTxn{{
		ID: txID, OccurredOn: day(2026, 12, 5), AmountCents: 8500, Kind: "expense",
		Description: "Supermercado Baratao",
	}}
	// Data +1 dia e descrição semelhante casa.
	out := Match([]Entry{{Index: 0, FitID: "a", OccurredOn: day(2026, 12, 6), AmountCents: 8500, Kind: "expense", Description: "Compra no debito: Supermercado Baratao"}}, existing)
	if out.Statuses[0] != StatusMatchedExisting || out.MatchedTxnID[0] != txID || !out.MatchedExisting[txID] {
		t.Errorf("match ±1 dia = %+v", out)
	}
	// Data +2 dias não casa.
	out = Match([]Entry{{Index: 0, FitID: "a", OccurredOn: day(2026, 12, 7), AmountCents: 8500, Kind: "expense", Description: "Supermercado Baratao"}}, existing)
	if out.Statuses[0] != StatusNew {
		t.Errorf("match ±2 dias = %q, want new", out.Statuses[0])
	}
	// Descrição diferente não casa só por valor/data.
	out = Match([]Entry{{Index: 0, FitID: "a", OccurredOn: day(2026, 12, 5), AmountCents: 8500, Kind: "expense", Description: "Oficina mecânica"}}, existing)
	if out.Statuses[0] != StatusNew {
		t.Errorf("descrição diferente = %q, want new", out.Statuses[0])
	}
	// Tipo diferente não casa.
	out = Match([]Entry{{Index: 0, FitID: "a", OccurredOn: day(2026, 12, 5), AmountCents: 8500, Kind: "income", Description: "Supermercado Baratao"}}, existing)
	if out.Statuses[0] != StatusNew {
		t.Errorf("kind diferente = %q, want new", out.Statuses[0])
	}
}

func TestMatchOneToOneRepeatedAmounts(t *testing.T) {
	txID := uuid.New()
	existing := []ExistingTxn{{
		ID: txID, OccurredOn: day(2026, 12, 5), AmountCents: 2000, Kind: "expense", Description: "Uber",
	}}
	entries := []Entry{
		{Index: 0, FitID: "a", OccurredOn: day(2026, 12, 5), AmountCents: 2000, Kind: "expense", Description: "Uber"},
		{Index: 1, FitID: "b", OccurredOn: day(2026, 12, 5), AmountCents: 2000, Kind: "expense", Description: "Uber"},
	}
	out := Match(entries, existing)
	if out.Statuses[0] != StatusMatchedExisting || out.Statuses[1] != StatusNew {
		t.Errorf("statuses = %v, want [matched_existing new]", out.Statuses)
	}
	if !out.MatchedExisting[txID] {
		t.Errorf("existing deveria estar marcado")
	}
}

func TestMatchDoesNotFuzzyMatchAlreadyImportedTransaction(t *testing.T) {
	txID := uuid.New()
	existing := []ExistingTxn{{
		ID: txID, OccurredOn: day(2026, 12, 5), AmountCents: 2000, Kind: "expense",
		Description: "Uber", ImportFitID: ptr("other-fit"),
	}}
	entries := []Entry{{Index: 0, FitID: "new-fit", OccurredOn: day(2026, 12, 5), AmountCents: 2000, Kind: "expense", Description: "Uber"}}
	out := Match(entries, existing)
	if out.Statuses[0] != StatusNew {
		t.Errorf("status = %q, want new (não pode reutilizar transação já importada)", out.Statuses[0])
	}
}

func ptr(s string) *string { return &s }
