package finance

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	ScoreVersion           = "v1"
	BandSaudavel           = "saudavel"
	BandAtencao            = "atencao"
	BandCritico            = "critico"
	MinCardPaymentPct      = 15
	DebtFallbackPct        = 5
	DebtFallbackFloorCents = 5000
)

type ScoreInputs struct {
	MonthlyIncomeCents           int64
	MonthlyExpenseCents          int64
	MonthlyDebtInstallmentsCents int64
	CardOutstandingCents         int64
	DebtOutstandingCents         int64
	BalanceTotalCents            int64
}

type ScoreComponent struct {
	Key         string  `json:"key"`
	Label       string  `json:"label"`
	Weight      int     `json:"weight"`
	Score       int     `json:"score"`
	Value       float64 `json:"value"`
	Explanation string  `json:"explanation"`
}

type ScoreResult struct {
	Score      int
	Band       string
	Components []ScoreComponent
}

// MinCardPayment: pagamento mínimo da fatura = 15% do saldo em aberto dos cartões (round half up).
func MinCardPayment(cardOutstandingCents int64) int64 {
	if cardOutstandingCents <= 0 {
		return 0
	}
	return (cardOutstandingCents*MinCardPaymentPct + 50) / 100
}

// DebtMinPayment: parcela mínima da dívida = installment_amount_cents ou 5% do saldo
// (mínimo R$ 50,00), sempre limitada ao saldo devedor.
func DebtMinPayment(installment *int64, balanceCents int64) int64 {
	if balanceCents <= 0 {
		return 0
	}
	var pay int64
	if installment != nil {
		pay = *installment
	} else {
		pay = (balanceCents*DebtFallbackPct + 50) / 100
		if pay < DebtFallbackFloorCents {
			pay = DebtFallbackFloorCents
		}
	}
	if pay > balanceCents {
		pay = balanceCents
	}
	if pay < 0 {
		pay = 0
	}
	return pay
}

func BandFor(score int) string {
	switch {
	case score >= 70:
		return BandSaudavel
	case score >= 40:
		return BandAtencao
	default:
		return BandCritico
	}
}

func BandRank(band string) int {
	switch band {
	case BandSaudavel:
		return 2
	case BandAtencao:
		return 1
	default:
		return 0
	}
}

func commitmentScore(r float64) int {
	return clampLinearScore(100*(0.50-r)/0.40, r <= 0.10, r >= 0.50)
}

func slackScore(r float64) int {
	return clampLinearScore(100*(r+0.10)/0.30, r >= 0.20, r <= -0.10)
}

func liquidityScore(r float64) int {
	return clampLinearScore(100*r/3.0, r >= 3, r <= 0)
}

func debtRatioScore(r float64) int {
	return clampLinearScore(100*(1-r), r <= 0, r >= 1)
}

func clampLinearScore(v float64, full, zero bool) int {
	if zero && !full {
		return 0
	}
	if full {
		return 100
	}
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	return int(math.Round(v))
}

func round4(r float64) float64 { return math.Round(r*10000) / 10000 }

func pct(r float64) string {
	return strings.ReplaceAll(strconv.FormatFloat(r*100, 'f', 1, 64), ".", ",") + "%"
}

func Score(in ScoreInputs) ScoreResult {
	income := float64(in.MonthlyIncomeCents)
	minCard := MinCardPayment(in.CardOutstandingCents)
	commitCents := float64(in.MonthlyDebtInstallmentsCents + minCard)

	var rCommit float64
	if income > 0 {
		rCommit = commitCents / income
	}
	commitComp := ScoreComponent{
		Key: "comprometimento_renda", Label: "Comprometimento de renda", Weight: 30,
		Score: commitmentScore(rCommit), Value: round4(rCommit),
		Explanation: fmt.Sprintf("Parcelas de dívidas e pagamento mínimo das faturas comprometem %s da renda mensal.", pct(rCommit)),
	}

	var rSlack float64
	if income > 0 {
		rSlack = (income - float64(in.MonthlyExpenseCents) - commitCents) / income
	}
	slackComp := ScoreComponent{
		Key: "folga_mensal", Label: "Folga mensal", Weight: 20,
		Score: slackScore(rSlack), Value: round4(rSlack),
		Explanation: fmt.Sprintf("Sobra %s da renda após despesas e parcelas.", pct(rSlack)),
	}

	var liqScore int
	var rLiq float64
	var liqExpl string
	if in.MonthlyExpenseCents <= 0 {
		if in.BalanceTotalCents > 0 {
			liqScore = 100
		}
		liqExpl = "Sem despesas médias registradas; liquidez considerada pelo saldo disponível."
	} else {
		rLiq = float64(in.BalanceTotalCents) / float64(in.MonthlyExpenseCents)
		liqScore = liquidityScore(rLiq)
		liqExpl = fmt.Sprintf("O saldo em contas cobre %.1f meses de despesas médias.", rLiq)
	}
	liqComp := ScoreComponent{
		Key: "liquidez", Label: "Liquidez", Weight: 25,
		Score: liqScore, Value: round4(rLiq), Explanation: liqExpl,
	}

	totalDebt := float64(in.CardOutstandingCents + in.DebtOutstandingCents)
	annualIncome := income * 12
	var rDebt float64
	if annualIncome > 0 {
		rDebt = totalDebt / annualIncome
	}
	debtScore := 0
	if annualIncome > 0 {
		debtScore = debtRatioScore(rDebt)
	} else if totalDebt <= 0 {
		debtScore = 100
	}
	debtComp := ScoreComponent{
		Key: "peso_dividas", Label: "Peso das dívidas", Weight: 25,
		Score: debtScore, Value: round4(rDebt),
		Explanation: fmt.Sprintf("As dívidas equivalem a %s da renda anual.", pct(rDebt)),
	}

	components := []ScoreComponent{commitComp, slackComp, liqComp, debtComp}
	total := 0
	for _, c := range components {
		total += c.Score * c.Weight
	}
	final := int(math.Round(float64(total) / 100.0))
	return ScoreResult{Score: final, Band: BandFor(final), Components: components}
}
