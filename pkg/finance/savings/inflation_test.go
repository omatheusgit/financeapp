package savings

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

type fakeIpca struct{ months []rates.Rate }

func (f fakeIpca) MonthlyIpca(_ context.Context, from, to time.Time) ([]rates.Rate, error) {
	var out []rates.Rate
	for _, m := range f.months {
		if !m.Date().Before(from) && !m.Date().After(to) {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f fakeIpca) LatestIpca(context.Context) (*rates.Rate, error) {
	if len(f.months) == 0 {
		return nil, nil
	}
	m := f.months[len(f.months)-1]
	return &m, nil
}

// ipcaMonths returns count months ending at November 2026, each with valueE8.
func ipcaMonths(count int, valueE8 int64) []rates.Rate {
	var out []rates.Rate
	for i := count - 1; i >= 0; i-- {
		d := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		out = append(out, rates.Rate{Series: rates.SeriesIpcaMonthly, RateDate: d.Format(rates.DateLayout), ValueE8: valueE8})
	}
	return out
}

func TestInflationFor(t *testing.T) {
	ctx := context.Background()
	box := &Box{YieldKind: YieldCdiPercent, YieldRateBp: 10000}
	// 0.05% a day on every weekday from 1 Dec 2025 to the end of Dec 2026.
	cdi := fakeRates{days: businessDays(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), 282, 5_000_000)}

	s := &Service{Rates: cdi, Ipca: fakeIpca{months: ipcaMonths(12, 30_000_000)}} // 0.30% a month
	got, err := s.InflationFor(ctx, box)
	if err != nil || got == nil {
		t.Fatalf("got %+v, %v", got, err)
	}
	// November 2026 has 21 business days: 1.0005^21 - 1 = 1.0555%.
	if got.Month != "2026-11-01" || math.Abs(got.MonthYield-(math.Pow(1.0005, 21)-1)*100) > 1e-6 || got.MonthIpca != 0.3 || !got.AboveMonth {
		t.Fatalf("month: %+v", got)
	}
	// 12 months: 1.003^12 - 1 = 3.66%; the box paid more (about 262 business days at 0.05%).
	if !got.Has12 || math.Abs(got.Ipca12-(math.Pow(1.003, 12)-1)*100) > 1e-6 || !got.Above12 || got.Yield12 < 10 {
		t.Fatalf("12 months: %+v", got)
	}

	// Inflation above the yield: not above.
	s.Ipca = fakeIpca{months: ipcaMonths(12, 200_000_000)} // 2% a month
	got, _ = s.InflationFor(ctx, box)
	if got.AboveMonth || got.Above12 {
		t.Fatalf("below inflation reported above: %+v", got)
	}

	// Fewer than 12 IPCA months: only the month.
	s.Ipca = fakeIpca{months: ipcaMonths(8, 30_000_000)}
	got, _ = s.InflationFor(ctx, box)
	if got == nil || got.Has12 {
		t.Fatalf("partial: %+v", got)
	}

	// No yield, no IPCA, or rates that stop before the month: nothing.
	if g, _ := s.InflationFor(ctx, &Box{YieldKind: YieldNone}); g != nil {
		t.Fatal("box without yield")
	}
	if g, _ := (&Service{Rates: cdi, Ipca: fakeIpca{}}).InflationFor(ctx, box); g != nil {
		t.Fatal("no ipca")
	}
	short := fakeRates{days: businessDays(time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), 150, 5_000_000)}
	if g, _ := (&Service{Rates: short, Ipca: fakeIpca{months: ipcaMonths(12, 30_000_000)}}).InflationFor(ctx, box); g != nil {
		t.Fatalf("rates do not cover the month: %+v", g)
	}
}
