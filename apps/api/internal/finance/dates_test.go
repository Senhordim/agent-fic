package finance

import (
	"testing"
	"time"
)

func d(y int, m time.Month, day int) time.Time {
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}

func TestTodayUsesSaoPaulo(t *testing.T) {
	// 2026-12-19 02:30 UTC = 2026-12-18 23:30 em São Paulo (UTC-3)
	got := Today(time.Date(2026, 12, 19, 2, 30, 0, 0, time.UTC))
	if !got.Equal(d(2026, 12, 18)) {
		t.Errorf("Today(02:30Z) = %s, want 2026-12-18", FormatDate(got))
	}
	got = Today(time.Date(2026, 12, 19, 3, 0, 0, 0, time.UTC))
	if !got.Equal(d(2026, 12, 19)) {
		t.Errorf("Today(03:00Z) = %s, want 2026-12-19", FormatDate(got))
	}
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2026-12-18")
	if err != nil || !got.Equal(d(2026, 12, 18)) {
		t.Errorf("ParseDate válido = %v, %v", got, err)
	}
	for _, bad := range []string{"2026-2-3", "2026-02-30", "18/12/2026", "", "2026-12-18T00:00:00Z"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) error = nil, want error", bad)
		}
	}
}

func TestParseMonthAndRange(t *testing.T) {
	first, last, err := ParseMonth("2026-02")
	if err != nil {
		t.Fatalf("ParseMonth: %v", err)
	}
	if !first.Equal(d(2026, 2, 1)) || !last.Equal(d(2026, 2, 28)) {
		t.Errorf("ParseMonth(2026-02) = %s..%s", FormatDate(first), FormatDate(last))
	}
	first, last = MonthRange(d(2028, 2, 10))
	if !first.Equal(d(2028, 2, 1)) || !last.Equal(d(2028, 2, 29)) {
		t.Errorf("MonthRange(2028-02-10) = %s..%s", FormatDate(first), FormatDate(last))
	}
	first, last = MonthRange(d(2026, 12, 18))
	if !first.Equal(d(2026, 12, 1)) || !last.Equal(d(2026, 12, 31)) {
		t.Errorf("MonthRange(2026-12-18) = %s..%s", FormatDate(first), FormatDate(last))
	}
	for _, bad := range []string{"2026-13", "2026-1", "2026-01-01", ""} {
		if _, _, err := ParseMonth(bad); err == nil {
			t.Errorf("ParseMonth(%q) error = nil, want error", bad)
		}
	}
}

func TestAddMonthsClamped(t *testing.T) {
	cases := []struct {
		in   time.Time
		add  int
		want time.Time
	}{
		{d(2026, 1, 31), 1, d(2026, 2, 28)},
		{d(2026, 3, 31), -1, d(2026, 2, 28)},
		{d(2026, 12, 15), 2, d(2027, 2, 15)},
		{d(2028, 1, 31), 1, d(2028, 2, 29)},
		{d(2026, 5, 10), 0, d(2026, 5, 10)},
	}
	for _, c := range cases {
		got := AddMonthsClamped(c.in, c.add)
		if !got.Equal(c.want) {
			t.Errorf("AddMonthsClamped(%s, %d) = %s, want %s", FormatDate(c.in), c.add, FormatDate(got), FormatDate(c.want))
		}
	}
}

func TestNextMonthlyAfter(t *testing.T) {
	cases := []struct{ expected, after, want time.Time }{
		{d(2026, 12, 5), d(2026, 12, 10), d(2027, 1, 5)},
		{d(2026, 11, 5), d(2026, 12, 10), d(2027, 1, 5)},
		{d(2026, 1, 31), d(2026, 2, 1), d(2026, 2, 28)},
		{d(2026, 1, 31), d(2026, 3, 1), d(2026, 3, 31)},
		{d(2026, 12, 5), d(2026, 12, 4), d(2026, 12, 5)},
	}
	for _, c := range cases {
		got := NextMonthlyAfter(c.expected, c.after)
		if !got.Equal(c.want) {
			t.Errorf("NextMonthlyAfter(%s, %s) = %s, want %s", FormatDate(c.expected), FormatDate(c.after), FormatDate(got), FormatDate(c.want))
		}
	}
}
