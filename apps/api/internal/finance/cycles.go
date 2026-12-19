package finance

import "time"

// InvoiceClosingDate devolve a data de fechamento da fatura cujo ciclo contém d,
// para um cartão com dia de fechamento closingDay (1..28).
func InvoiceClosingDate(d time.Time, closingDay int) time.Time {
	y, m, day := d.Date()
	if day <= closingDay {
		return time.Date(y, m, closingDay, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(y, m+1, closingDay, 0, 0, 0, 0, time.UTC)
}

// InvoiceDueDate devolve o vencimento da fatura que fecha em closingDate:
// primeiro dueDay após o fechamento (mesmo mês se dueDay > closingDay, senão mês seguinte).
func InvoiceDueDate(closingDate time.Time, closingDay, dueDay int) time.Time {
	y, m, _ := closingDate.Date()
	if dueDay > closingDay {
		return time.Date(y, m, dueDay, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(y, m+1, dueDay, 0, 0, 0, 0, time.UTC)
}

// PurchaseInvoiceClosings devolve as datas de fechamento das faturas das parcelas
// 1..n de uma compra: a parcela 1 cai na fatura que contém purchaseDate.
func PurchaseInvoiceClosings(purchaseDate time.Time, closingDay, n int) []time.Time {
	first := InvoiceClosingDate(purchaseDate, closingDay)
	out := make([]time.Time, n)
	for i := 0; i < n; i++ {
		out[i] = AddMonths(first, i)
	}
	return out
}
