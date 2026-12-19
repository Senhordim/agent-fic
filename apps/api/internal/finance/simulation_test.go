package finance

import (
	"testing"

	"github.com/google/uuid"
)

func ptrInt(v int) *int     { return &v }
func ptrI64(v int64) *int64 { return &v }
func id(n int) uuid.UUID {
	return uuid.MustParse("00000000-0000-0000-0000-00000000000" + string(rune('0'+n)))
}

func TestOrderForStrategy(t *testing.T) {
	a := SimDebt{ID: id(1), Name: "A", BalanceCents: 1000, RateMonthlyBps: ptrInt(1000), InstallmentAmountCents: ptrI64(100)}
	b := SimDebt{ID: id(2), Name: "B", BalanceCents: 500, RateMonthlyBps: ptrInt(200), InstallmentAmountCents: ptrI64(100)}
	c := SimDebt{ID: id(3), Name: "C", BalanceCents: 100, RateMonthlyBps: nil, InstallmentAmountCents: ptrI64(50)}
	d := SimDebt{ID: id(4), Name: "D", BalanceCents: 2000, RateMonthlyBps: ptrInt(1000), InstallmentAmountCents: ptrI64(100)}
	debts := []SimDebt{a, b, c, d}
	av := OrderForStrategy(debts, "avalanche")
	// bps desc; empate 1000 entre A (1000) e D (2000) → saldo desc: D antes de A
	wantAv := []uuid.UUID{id(4), id(1), id(2), id(3)}
	for i := range wantAv {
		if av[i] != wantAv[i] {
			t.Fatalf("avalanche[%d] = %v, want %v (ordem %v)", i, av[i], wantAv, av)
		}
	}
	sn := OrderForStrategy(debts, "snowball")
	// saldo asc: C (100), B (500), A (1000), D (2000)
	wantSn := []uuid.UUID{id(3), id(2), id(1), id(4)}
	for i := range wantSn {
		if sn[i] != wantSn[i] {
			t.Fatalf("snowball[%d] = %v, want %v (ordem %v)", i, sn[i], wantSn, sn)
		}
	}
}

func TestSimulateSingleDebtHandComputed(t *testing.T) {
	debt := SimDebt{ID: id(1), Name: "Única", BalanceCents: 100000, RateMonthlyBps: ptrInt(1000), InstallmentAmountCents: ptrI64(20000)}
	res := SimulateDebts([]SimDebt{debt}, []uuid.UUID{id(1)}, 0)
	if res.Unpayable || res.Months != 8 {
		t.Fatalf("months=%d unpayable=%v, want 8/false", res.Months, res.Unpayable)
	}
	if res.TotalInterestCents != 45641 {
		t.Errorf("juros totais = %d, want 45641", res.TotalInterestCents)
	}
	if res.TotalPaidCents != 145641 {
		t.Errorf("total pago = %d, want 145641", res.TotalPaidCents)
	}
	if len(res.Timeline) != 8 {
		t.Fatalf("timeline len = %d, want 8", len(res.Timeline))
	}
	first := res.Timeline[0]
	if first.Month != 1 || first.TotalBalanceCents != 90000 || first.InterestCents != 10000 || first.PaidCents != 20000 {
		t.Errorf("timeline[0] = %+v", first)
	}
	last := res.Timeline[7]
	if last.TotalBalanceCents != 0 || last.PaidCents != 5641 || last.InterestCents != 513 {
		t.Errorf("timeline[7] = %+v", last)
	}
	if len(res.Debts) != 1 || res.Debts[0].PayoffMonth != 8 || res.Debts[0].TotalInterestCents != 45641 {
		t.Errorf("debts = %+v", res.Debts)
	}
}

func TestSimulateZeroInterest(t *testing.T) {
	debt := SimDebt{ID: id(1), Name: "Sem juros", BalanceCents: 10000, RateMonthlyBps: nil, InstallmentAmountCents: ptrI64(5000)}
	res := SimulateDebts([]SimDebt{debt}, []uuid.UUID{id(1)}, 0)
	if res.Months != 2 || res.TotalInterestCents != 0 || res.TotalPaidCents != 10000 || res.Unpayable {
		t.Errorf("res = months %d interest %d paid %d unpayable %v", res.Months, res.TotalInterestCents, res.TotalPaidCents, res.Unpayable)
	}
}

func TestSimulateAvalancheSavesMoreInterest(t *testing.T) {
	caro := SimDebt{ID: id(1), Name: "Caro", BalanceCents: 100000, RateMonthlyBps: ptrInt(1000), InstallmentAmountCents: ptrI64(15000)}
	barato := SimDebt{ID: id(2), Name: "Barato", BalanceCents: 20000, RateMonthlyBps: ptrInt(0), InstallmentAmountCents: ptrI64(10000)}
	debts := []SimDebt{caro, barato}
	av := SimulateDebts(debts, OrderForStrategy(debts, "avalanche"), 10000)
	sn := SimulateDebts(debts, OrderForStrategy(debts, "snowball"), 10000)
	if av.Unpayable || sn.Unpayable {
		t.Fatalf("não deveriam ser impagáveis: %v %v", av.Unpayable, sn.Unpayable)
	}
	if av.TotalInterestCents >= sn.TotalInterestCents {
		t.Errorf("juros avalanche (%d) deveriam ser menores que snowball (%d)", av.TotalInterestCents, sn.TotalInterestCents)
	}
	if av.Months > sn.Months {
		t.Errorf("meses avalanche (%d) não deveriam exceder snowball (%d)", av.Months, sn.Months)
	}
	if av.TotalPaidCents != 120000+av.TotalInterestCents {
		t.Errorf("total pago avalanche = %d, esperado principal + juros", av.TotalPaidCents)
	}
	payoff := func(r SimResult, name string) int {
		for _, d := range r.Debts {
			if d.Name == name {
				return d.PayoffMonth
			}
		}
		return -1
	}
	if payoff(av, "Caro") >= payoff(sn, "Caro") {
		t.Errorf("avalanche deveria quitar a dívida cara antes (av %d, sn %d)", payoff(av, "Caro"), payoff(sn, "Caro"))
	}
	if payoff(av, "Barato") <= payoff(sn, "Barato") {
		t.Errorf("snowball deveria quitar a dívida barata antes (av %d, sn %d)", payoff(av, "Barato"), payoff(sn, "Barato"))
	}
}

func TestSimulateExtraGoesToPriority(t *testing.T) {
	debt := SimDebt{ID: id(1), Name: "Única", BalanceCents: 100000, RateMonthlyBps: ptrInt(0), InstallmentAmountCents: ptrI64(10000)}
	res := SimulateDebts([]SimDebt{debt}, []uuid.UUID{id(1)}, 10000)
	if res.Months != 5 || res.TotalInterestCents != 0 || res.TotalPaidCents != 100000 {
		t.Fatalf("res = months %d interest %d paid %d", res.Months, res.TotalInterestCents, res.TotalPaidCents)
	}
	if res.Timeline[0].PaidCents != 20000 || res.Timeline[0].TotalBalanceCents != 80000 {
		t.Errorf("timeline[0] = %+v, want paid 20000 saldo 80000", res.Timeline[0])
	}
}

func TestSimulateInstallmentFallback(t *testing.T) {
	debt := SimDebt{ID: id(1), Name: "Sem parcela", BalanceCents: 100000, RateMonthlyBps: ptrInt(0), InstallmentAmountCents: nil}
	res := SimulateDebts([]SimDebt{debt}, []uuid.UUID{id(1)}, 0)
	// mínimo = 5% de 100000 = 5000 → 20 meses
	if res.Months != 20 || res.TotalInterestCents != 0 || res.TotalPaidCents != 100000 {
		t.Errorf("months=%d interest=%d paid=%d, want 20/0/100000", res.Months, res.TotalInterestCents, res.TotalPaidCents)
	}
}

func TestSimulateUnpayable(t *testing.T) {
	debt := SimDebt{ID: id(1), Name: "Bola de neve", BalanceCents: 100000, RateMonthlyBps: ptrInt(2000), InstallmentAmountCents: ptrI64(5000)}
	res := SimulateDebts([]SimDebt{debt}, []uuid.UUID{id(1)}, 0)
	if !res.Unpayable {
		t.Fatal("unpayable = false, want true")
	}
	if res.Months != MaxSimulationMonths || len(res.Timeline) != MaxSimulationMonths {
		t.Errorf("months=%d timeline=%d, want %d", res.Months, len(res.Timeline), MaxSimulationMonths)
	}
	if res.Timeline[len(res.Timeline)-1].TotalBalanceCents <= 0 {
		t.Error("saldo deveria continuar positivo em dívida impagável")
	}
}

func TestSimulateNoDebts(t *testing.T) {
	res := SimulateDebts(nil, nil, 5000)
	if res.Months != 0 || res.Unpayable || len(res.Timeline) != 0 || len(res.Debts) != 0 || len(res.Order) != 0 {
		t.Errorf("res vazio = %+v", res)
	}
}
