package finance

import "testing"

func TestInstallments(t *testing.T) {
	twelve := make([]int64, 12)
	for i := range twelve {
		twelve[i] = 10000
	}
	cases := []struct {
		total int64
		n     int
		want  []int64
	}{
		{1000, 3, []int64{334, 333, 333}},
		{100, 7, []int64{16, 14, 14, 14, 14, 14, 14}},
		{120000, 12, twelve},
		{5, 5, []int64{1, 1, 1, 1, 1}},
		{1, 1, []int64{1}},
	}
	for _, c := range cases {
		got := Installments(c.total, c.n)
		if len(got) != len(c.want) {
			t.Fatalf("Installments(%d,%d) len = %d, want %d", c.total, c.n, len(got), len(c.want))
		}
		var sum int64
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Errorf("Installments(%d,%d)[%d] = %d, want %d", c.total, c.n, i, got[i], c.want[i])
			}
			sum += got[i]
		}
		if sum != c.total {
			t.Errorf("Installments(%d,%d) soma = %d, want %d", c.total, c.n, sum, c.total)
		}
	}
}
