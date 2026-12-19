package finance

import (
	"testing"
	"time"
)

func TestInvoiceClosingDate(t *testing.T) {
	cases := []struct {
		date       time.Time
		closingDay int
		want       time.Time
	}{
		{d(2026, 12, 10), 10, d(2026, 12, 10)},
		{d(2026, 12, 11), 10, d(2027, 1, 10)},
		{d(2027, 1, 10), 10, d(2027, 1, 10)},
		{d(2026, 2, 28), 28, d(2026, 2, 28)},
		{d(2026, 3, 1), 28, d(2026, 3, 28)},
		{d(2024, 2, 29), 28, d(2024, 3, 28)},
		{d(2026, 12, 1), 28, d(2026, 12, 28)},
	}
	for _, c := range cases {
		got := InvoiceClosingDate(c.date, c.closingDay)
		if !got.Equal(c.want) {
			t.Errorf("InvoiceClosingDate(%s, %d) = %s, want %s", FormatDate(c.date), c.closingDay, FormatDate(got), FormatDate(c.want))
		}
	}
}

func TestInvoiceDueDate(t *testing.T) {
	cases := []struct {
		closing            time.Time
		closingDay, dueDay int
		want               time.Time
	}{
		{d(2026, 12, 10), 10, 20, d(2026, 12, 20)},
		{d(2026, 12, 20), 20, 10, d(2027, 1, 10)},
		{d(2026, 12, 28), 28, 28, d(2027, 1, 28)},
		{d(2026, 12, 5), 5, 28, d(2026, 12, 28)},
	}
	for _, c := range cases {
		got := InvoiceDueDate(c.closing, c.closingDay, c.dueDay)
		if !got.Equal(c.want) {
			t.Errorf("InvoiceDueDate(%s, %d, %d) = %s, want %s", FormatDate(c.closing), c.closingDay, c.dueDay, FormatDate(got), FormatDate(c.want))
		}
	}
}

func TestPurchaseInvoiceClosings(t *testing.T) {
	got := PurchaseInvoiceClosings(d(2026, 12, 11), 10, 3)
	want := []time.Time{d(2027, 1, 10), d(2027, 2, 10), d(2027, 3, 10)}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("closings[%d] = %s, want %s", i, FormatDate(got[i]), FormatDate(want[i]))
		}
	}

	got = PurchaseInvoiceClosings(d(2026, 12, 10), 10, 2)
	want = []time.Time{d(2026, 12, 10), d(2027, 1, 10)}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("fechamento no dia: closings[%d] = %s, want %s", i, FormatDate(got[i]), FormatDate(want[i]))
		}
	}
}
