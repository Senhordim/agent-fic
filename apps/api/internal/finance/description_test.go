package finance

import "testing"

func TestCounterpartyKey(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`Pix enviado: "Cp :08561701-Lucas divino de sousa"`, "lucas divino de sousa"},
		{`Pix recebido: "Cp:123-Maria da Silva"`, "maria da silva"},
		{`Compra no debito: "No estabelecimento MP *SRBATATAS"`, "srbatatas"},
		{`Compra no credito: "No estabelecimento Padaria São João"`, "padaria sao joao"},
		{`Supermercado Baratao`, "supermercado baratao"},
		{`  `, ""},
	}
	for _, tc := range cases {
		if got := CounterpartyKey(tc.raw); got != tc.want {
			t.Errorf("CounterpartyKey(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
