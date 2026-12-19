package finance

import (
	"errors"
	"time"
	_ "time/tzdata"
)

const DateLayout = "2006-01-02"

var location = mustLocation()

func mustLocation() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("America/Sao_Paulo", -3*3600)
	}
	return loc
}

// Location devolve America/Sao_Paulo (tzdata embutido no binário).
func Location() *time.Location { return location }

// Today devolve a data civil corrente em São Paulo como time.Time UTC meia-noite.
func Today(now time.Time) time.Time {
	y, m, d := now.In(location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// ParseDate faz parse estrito de YYYY-MM-DD em data civil UTC.
func ParseDate(s string) (time.Time, error) {
	if len(s) != 10 {
		return time.Time{}, errors.New("data inválida: use YYYY-MM-DD")
	}
	t, err := time.ParseInLocation(DateLayout, s, time.UTC)
	if err != nil || t.Format(DateLayout) != s {
		return time.Time{}, errors.New("data inválida: use YYYY-MM-DD")
	}
	return t, nil
}

func FormatDate(d time.Time) string { return d.Format(DateLayout) }

// MonthRange devolve o primeiro e o último dia do mês de d (datas civis UTC).
func MonthRange(d time.Time) (first, last time.Time) {
	first = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	last = first.AddDate(0, 1, -1)
	return first, last
}

// ParseMonth faz parse estrito de YYYY-MM e devolve primeiro/último dia do mês.
func ParseMonth(s string) (first, last time.Time, err error) {
	if len(s) != 7 || s[4] != '-' {
		return time.Time{}, time.Time{}, errors.New("mês inválido: use YYYY-MM")
	}
	first, err = ParseDate(s + "-01")
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("mês inválido: use YYYY-MM")
	}
	_, last = MonthRange(first)
	return first, last, nil
}

// AddMonths soma meses preservando o dia (adequado a dias 1..28, como fechamento/vencimento).
func AddMonths(d time.Time, months int) time.Time {
	return time.Date(d.Year(), d.Month()+time.Month(months), d.Day(), 0, 0, 0, 0, time.UTC)
}

// AddMonthsClamped soma meses ajustando o dia para o último dia do mês alvo quando necessário.
func AddMonthsClamped(d time.Time, months int) time.Time {
	target := time.Date(d.Year(), d.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	y, m := target.Year(), target.Month()
	day := d.Day()
	if last := daysInMonth(y, m); day > last {
		day = last
	}
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}

func daysInMonth(y int, m time.Month) int {
	return time.Date(y, m+1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1).Day()
}

// NextMonthlyAfter devolve a menor ocorrência mensal de expectedOn (com clamping de dia)
// estritamente posterior a after.
func NextMonthlyAfter(expectedOn, after time.Time) time.Time {
	k := (after.Year()-expectedOn.Year())*12 + int(after.Month()-expectedOn.Month())
	if k < 0 {
		k = 0
	}
	for {
		cand := AddMonthsClamped(expectedOn, k)
		if cand.After(after) {
			return cand
		}
		k++
	}
}
