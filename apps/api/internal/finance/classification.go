package finance

import (
	"regexp"
	"strings"
)

const (
	ClassIncome     = "income"
	ClassExpense    = "expense"
	ClassInvestment = "investment"
	ClassTransfer   = "transfer"
)

// InvestmentSQLPattern é o padrão (regex do Postgres, sobre o texto já em
// minúsculas e sem acentos) usado pelos agregados para ignorar aplicações e
// resgates. Mantém a mesma lista de termos de investmentRe.
const InvestmentSQLPattern = `(^|[^a-z0-9])(aplicacao|aplicar|resgate|resgatar|cdb|rdb|tesouro|lci|lca|fundo|poupanca|investimento|investir)([^a-z0-9]|$)`

var investmentRe = regexp.MustCompile(InvestmentSQLPattern)

var accentFolder = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c",
)

// NormalizeText deixa o texto em minúsculas e sem acentos para comparações
// determinísticas de descrições bancárias.
func NormalizeText(s string) string {
	return accentFolder.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// IsInvestmentDescription identifica aplicações, resgates e produtos de
// investimento pela descrição do extrato (ex.: "Aplicacao: CDB ...").
func IsInvestmentDescription(description string) bool {
	return investmentRe.MatchString(NormalizeText(description))
}

// Classify separa o movimento em receita, despesa, investimento ou
// transferência entre contas próprias. A classificação é derivada (não é
// armazenada) para manter os extratos já importados coerentes sem migração.
func Classify(kind, description string, transferGroup bool) string {
	if transferGroup {
		return ClassTransfer
	}
	if IsInvestmentDescription(description) {
		return ClassInvestment
	}
	if kind == ClassIncome {
		return ClassIncome
	}
	return ClassExpense
}
