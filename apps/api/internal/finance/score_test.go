package finance

import "testing"

func TestScoreHealthy(t *testing.T) {
	res := Score(ScoreInputs{
		MonthlyIncomeCents:           500000,
		MonthlyExpenseCents:          100000,
		MonthlyDebtInstallmentsCents: 10000,
		CardOutstandingCents:         0,
		DebtOutstandingCents:         0,
		BalanceTotalCents:            500000,
	})
	if res.Score != 100 {
		t.Errorf("score = %d, want 100", res.Score)
	}
	if res.Band != BandSaudavel {
		t.Errorf("band = %q, want %q", res.Band, BandSaudavel)
	}
	if len(res.Components) != 4 {
		t.Fatalf("components = %d, want 4", len(res.Components))
	}
	weightSum := 0
	for _, c := range res.Components {
		if c.Key == "" || c.Label == "" || c.Explanation == "" {
			t.Errorf("componente incompleto: %+v", c)
		}
		if c.Score != 100 {
			t.Errorf("%s score = %d, want 100", c.Key, c.Score)
		}
		weightSum += c.Weight
	}
	if weightSum != 100 {
		t.Errorf("soma dos pesos = %d, want 100", weightSum)
	}
}

func TestScoreCritical(t *testing.T) {
	res := Score(ScoreInputs{
		MonthlyIncomeCents:           100000,
		MonthlyExpenseCents:          200000,
		MonthlyDebtInstallmentsCents: 50000,
		CardOutstandingCents:         100000,
		DebtOutstandingCents:         1100000,
		BalanceTotalCents:            0,
	})
	if res.Score != 0 {
		t.Errorf("score = %d, want 0 (%+v)", res.Score, res.Components)
	}
	if res.Band != BandCritico {
		t.Errorf("band = %q, want %q", res.Band, BandCritico)
	}
}

func TestScoreCurves(t *testing.T) {
	commitment := map[float64]int{0.10: 100, 0.30: 50, 0.50: 0, 0.0: 100, 0.8: 0}
	for r, want := range commitment {
		if got := commitmentScore(r); got != want {
			t.Errorf("commitmentScore(%v) = %d, want %d", r, got, want)
		}
	}
	slack := map[float64]int{0.20: 100, 0.05: 50, -0.10: 0, 0.5: 100, -0.2: 0}
	for r, want := range slack {
		if got := slackScore(r); got != want {
			t.Errorf("slackScore(%v) = %d, want %d", r, got, want)
		}
	}
	liquidity := map[float64]int{3: 100, 1.5: 50, 0: 0, 6: 100, -1: 0}
	for r, want := range liquidity {
		if got := liquidityScore(r); got != want {
			t.Errorf("liquidityScore(%v) = %d, want %d", r, got, want)
		}
	}
	debtRatio := map[float64]int{0: 100, 0.5: 50, 1: 0, 1.5: 0}
	for r, want := range debtRatio {
		if got := debtRatioScore(r); got != want {
			t.Errorf("debtRatioScore(%v) = %d, want %d", r, got, want)
		}
	}
}

func TestScoreWeightedPartial(t *testing.T) {
	// comprometimento 0.30 → 50 (peso 30); folga 0.50 → 100 (20); liquidez 1.5 → 50 (25); dívida 0.5 → 50 (25)
	// total = round((30*50 + 20*100 + 25*50 + 25*50)/100) = round(47.5) = 48
	res := Score(ScoreInputs{
		MonthlyIncomeCents:           100000,
		MonthlyExpenseCents:          0,
		MonthlyDebtInstallmentsCents: 30000,
		CardOutstandingCents:         0,
		DebtOutstandingCents:         600000, // 600000 / (100000*12) = 0.5
		BalanceTotalCents:            150000, // 150000 / despesas médias... ver abaixo
	})
	// sem despesas médias a liquidez seria 100 (saldo > 0); para exercitar 50, usamos
	// despesas médias = 100000: folga = (100000-100000-30000)/100000 = -0.30 → 0.
	_ = res
	// caso explícito com despesas:
	res = Score(ScoreInputs{
		MonthlyIncomeCents:           100000,
		MonthlyExpenseCents:          100000, // folga = (100000-100000-30000)/100000 = -0.3 → 0
		MonthlyDebtInstallmentsCents: 30000,
		CardOutstandingCents:         0,
		DebtOutstandingCents:         600000,
		BalanceTotalCents:            150000, // liquidez = 150000/100000 = 1.5 → 50
	})
	// total = round((30*50 + 20*0 + 25*50 + 25*50)/100) = round(40) = 40
	if res.Score != 40 {
		t.Errorf("score = %d, want 40 (%+v)", res.Score, res.Components)
	}
	if res.Band != BandAtencao {
		t.Errorf("band = %q, want %q", res.Band, BandAtencao)
	}
}

func TestMinPayments(t *testing.T) {
	if got := MinCardPayment(100000); got != 15000 {
		t.Errorf("MinCardPayment(100000) = %d, want 15000", got)
	}
	if got := MinCardPayment(333); got != 50 {
		t.Errorf("MinCardPayment(333) = %d, want 50", got)
	}
	eight := int64(8000)
	cases := []struct {
		inst    *int64
		balance int64
		want    int64
	}{
		{nil, 100000, 5000},
		{nil, 200000, 10000},
		{nil, 2000, 2000},
		{&eight, 5000, 5000},
		{&eight, 10000, 8000},
	}
	for _, c := range cases {
		if got := DebtMinPayment(c.inst, c.balance); got != c.want {
			t.Errorf("DebtMinPayment(%v, %d) = %d, want %d", c.inst, c.balance, got, c.want)
		}
	}
}

func TestBandForAndRank(t *testing.T) {
	cases := map[int]string{100: BandSaudavel, 70: BandSaudavel, 69: BandAtencao, 40: BandAtencao, 39: BandCritico, 0: BandCritico}
	for s, want := range cases {
		if got := BandFor(s); got != want {
			t.Errorf("BandFor(%d) = %q, want %q", s, got, want)
		}
	}
	if BandRank(BandSaudavel) <= BandRank(BandAtencao) || BandRank(BandAtencao) <= BandRank(BandCritico) {
		t.Error("BandRank deve ordenar saudavel > atencao > critico")
	}
}

func TestScoreNoDataComponentsRedistributeWeights(t *testing.T) {
	res := Score(ScoreInputs{
		MonthlyIncomeCents:  500000,
		MonthlyExpenseCents: 500000,
		BalanceTotalCents:   0,
	})
	if !res.HasData {
		t.Fatal("score deveria ter dados suficientes (folga e liquidez)")
	}
	if res.Score != 15 {
		t.Errorf("score = %d, want 15 (%+v)", res.Score, res.Components)
	}
	byKey := map[string]ScoreComponent{}
	for _, c := range res.Components {
		byKey[c.Key] = c
	}
	if byKey["comprometimento_renda"].HasData || byKey["peso_dividas"].HasData {
		t.Errorf("componentes de dívida deveriam ficar sem dados: %+v", byKey)
	}
	if !byKey["folga_mensal"].HasData || !byKey["liquidez"].HasData {
		t.Errorf("folga/liquidez deveriam ter dados: %+v", byKey)
	}
	if byKey["comprometimento_renda"].Explanation == "" || byKey["peso_dividas"].Explanation == "" {
		t.Error("componentes sem dados precisam de explicação")
	}
	if byKey["folga_mensal"].Label != "Folga mensal (3 meses)" {
		t.Errorf("label = %q", byKey["folga_mensal"].Label)
	}
}

func TestScoreAllNoData(t *testing.T) {
	res := Score(ScoreInputs{MonthlyIncomeCents: 300000})
	if res.HasData {
		t.Fatalf("sem despesas, dívidas ou cartões não deveria haver score: %+v", res)
	}
	if len(res.Components) != 4 {
		t.Fatalf("components = %d, want 4", len(res.Components))
	}
	for _, c := range res.Components {
		if c.HasData {
			t.Errorf("%s deveria estar sem dados", c.Key)
		}
	}
}

func TestScoreLiquidityExplanationPtBR(t *testing.T) {
	res := Score(ScoreInputs{
		MonthlyIncomeCents:  500000,
		MonthlyExpenseCents: 500000,
		BalanceTotalCents:   -100000,
	})
	var liq ScoreComponent
	for _, c := range res.Components {
		if c.Key == "liquidez" {
			liq = c
		}
	}
	if !liq.HasData {
		t.Fatal("liquidez deveria ter dados")
	}
	if liq.Explanation != "O saldo em contas cobre -0,2 meses de despesas médias." {
		t.Errorf("explanation = %q", liq.Explanation)
	}
}
