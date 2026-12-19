package finance

// Installments divide total em n parcelas inteiras; a sobra da divisão vai na
// primeira parcela. Requer total >= n >= 1 (cada parcela >= 1 centavo).
func Installments(total int64, n int) []int64 {
	out := make([]int64, n)
	base := total / int64(n)
	rem := total % int64(n)
	for i := range out {
		out[i] = base
	}
	out[0] += rem
	return out
}
