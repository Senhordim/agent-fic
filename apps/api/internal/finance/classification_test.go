package finance

import "testing"

func TestClassifyInvestmentDescriptions(t *testing.T) {
	cases := []struct {
		kind string
		desc string
		tr   bool
		want string
	}{
		{"expense", `Aplicacao: "CDB 123456"`, false, ClassInvestment},
		{"expense", "APLICAÇÃO CDB", false, ClassInvestment},
		{"income", "Resgate CDB 123456", false, ClassInvestment},
		{"income", "Resgate poupança", false, ClassInvestment},
		{"expense", "Compra no debito: Mercado", false, ClassExpense},
		{"income", "Salário", false, ClassIncome},
		{"expense", "Pix para João", false, ClassExpense},
		{"expense", "Aplicacao: CDB", true, ClassTransfer},
		{"income", "Transferência recebida", true, ClassTransfer},
	}
	for _, c := range cases {
		if got := Classify(c.kind, c.desc, c.tr); got != c.want {
			t.Errorf("Classify(%q, %q, %v) = %q, want %q", c.kind, c.desc, c.tr, got, c.want)
		}
	}
}

func TestNormalizeText(t *testing.T) {
	if got := NormalizeText("  Aplicação CDB — Poupança  "); got != "aplicacao cdb — poupanca" {
		t.Errorf("NormalizeText = %q", got)
	}
}
