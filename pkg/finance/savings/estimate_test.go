package savings

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

type fakeRates struct{ days, savings []rates.Rate }

func (f fakeRates) SavingsRates(_ context.Context, from, to time.Time) ([]rates.Rate, error) {
	var out []rates.Rate
	for _, r := range f.savings {
		if !r.Date().Before(from) && !r.Date().After(to) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f fakeRates) LatestSavings(context.Context) (*rates.Rate, error) {
	if len(f.savings) == 0 {
		return nil, nil
	}
	r := f.savings[len(f.savings)-1]
	return &r, nil
}

func (f fakeRates) DailyCdi(_ context.Context, from, to time.Time) ([]rates.Rate, error) {
	var out []rates.Rate
	for _, r := range f.days {
		if !r.Date().Before(from) && !r.Date().After(to) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f fakeRates) LatestCdi(context.Context) (*rates.Rate, error) {
	if len(f.days) == 0 {
		return nil, nil
	}
	r := f.days[len(f.days)-1]
	return &r, nil
}

// businessDays returns one CDI value per weekday from start, count days.
func businessDays(start time.Time, count int, valueE8 int64) []rates.Rate {
	var out []rates.Rate
	for d := start; len(out) < count; d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		out = append(out, rates.Rate{Series: rates.SeriesCdiDaily, RateDate: d.Format(rates.DateLayout), ValueE8: valueE8})
	}
	return out
}

func at3(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, brt) }

func TestEstimate(t *testing.T) {
	// 0.05% a day, Monday 7 to Wednesday 9 December 2026; "now" is Thursday 10.
	dec7 := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	cdi := fakeRates{days: businessDays(dec7, 3, 5_000_000)}
	now := at3(2026, 12, 10, 10)
	cdi100 := &Box{YieldKind: YieldCdiPercent, YieldRateBp: 10000}

	dep := func(id int64, amount int64, when time.Time) Movement {
		return Movement{TransactionId: id, UnixTime: when.Unix(), Kind: MovementDeposit, Amount: amount}
	}

	cases := []struct {
		name        string
		box         *Box
		rates       fakeRates
		movements   []Movement
		anchor      time.Time
		wantPending int64
		wantDaily   int64
	}{
		// 100000 * (1.0005^3 - 1) = 150.075; daily on 100150: 50.075
		{"three days at 100% of CDI", cdi100, cdi, []Movement{dep(1, 100000, at3(2026, 12, 7, 9))}, time.Time{}, 150, 50},
		// 100000 * (1.00025^3 - 1) = 75.019
		{"half of CDI", &Box{YieldKind: YieldCdiPercent, YieldRateBp: 5000}, cdi, []Movement{dep(1, 100000, at3(2026, 12, 7, 9))}, time.Time{}, 75, 25},
		// After the check on the 8th the balance (100050) earns two days: 100.075
		{"from the last check", cdi100, cdi, []Movement{
			dep(1, 100000, at3(2026, 12, 7, 9)),
			{TransactionId: 2, UnixTime: at3(2026, 12, 8, 15).Unix(), Kind: MovementYield, Amount: 50},
		}, at3(2026, 12, 8, 15), 100, 50},
		// 50 + 50.025 + 100.050 = 200.075
		{"deposit in the middle", cdi100, cdi, []Movement{dep(1, 100000, at3(2026, 12, 7, 9)), dep(2, 100000, at3(2026, 12, 9, 9))}, time.Time{}, 200, 100},
		{"withdrawn the same day earns nothing", cdi100, cdi, []Movement{
			dep(1, 100000, at3(2026, 12, 7, 9)),
			{TransactionId: 2, UnixTime: at3(2026, 12, 7, 18).Unix(), Kind: MovementWithdrawal, Amount: -100000},
		}, time.Time{}, 0, 0},
		{"no rates yet", cdi100, fakeRates{}, []Movement{dep(1, 100000, at3(2026, 12, 7, 9))}, time.Time{}, 0, 0},
		{"box does not yield", &Box{YieldKind: YieldNone}, cdi, []Movement{dep(1, 100000, at3(2026, 12, 7, 9))}, time.Time{}, 0, 0},
		{"empty box", cdi100, cdi, nil, time.Time{}, 0, 0},
		{"deposit today has not earned yet", cdi100, cdi, []Movement{dep(1, 100000, at3(2026, 12, 10, 8))}, time.Time{}, 0, 50},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RateEstimator{Rates: tc.rates}.Estimate(context.Background(), tc.box, tc.movements, tc.anchor, now)
			if err != nil {
				t.Fatal(err)
			}
			if got.Pending != tc.wantPending || got.Daily != tc.wantDaily {
				t.Fatalf("got %+v, want pending %d daily %d", got, tc.wantPending, tc.wantDaily)
			}
			if tc.wantDaily > 0 && got.RateDate != "2026-12-09" {
				t.Fatalf("rate date %q", got.RateDate)
			}
		})
	}
}

func TestEstimateFixedRateCompoundsToTheAnnualRate(t *testing.T) {
	start := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	days := businessDays(start, 252, 5_000_000)
	box := &Box{YieldKind: YieldFixedRate, YieldRateBp: 1200}
	lastDay := days[len(days)-1].Date()
	now := time.Date(lastDay.Year(), lastDay.Month(), lastDay.Day()+1, 10, 0, 0, 0, brt)

	got, err := RateEstimator{Rates: fakeRates{days: days}}.Estimate(context.Background(), box,
		[]Movement{{TransactionId: 1, UnixTime: at3(2025, 1, 6, 9).Unix(), Kind: MovementDeposit, Amount: 100000}}, time.Time{}, now)
	if err != nil {
		t.Fatal(err)
	}
	// 252 business days at 12% a year: 12% of 1000.00 = 120.00.
	if got.Pending < 11999 || got.Pending > 12001 {
		t.Fatalf("one year at 12%%: %d", got.Pending)
	}
}

func TestDailyRate(t *testing.T) {
	r := DailyRate(&Box{YieldKind: YieldCdiPercent, YieldRateBp: 10200}, rates.Rate{ValueE8: 5_513_100})
	// 0.055131% * 1.02 = 0.05623362% = 0.0005623362
	if f, _ := r.Float64(); f < 0.00056233619 || f > 0.00056233621 {
		t.Fatalf("got %v", f)
	}
	if DailyRate(&Box{YieldKind: YieldNone}, rates.Rate{ValueE8: 1}) != nil {
		t.Fatal("rate for a box that does not yield")
	}
}

func TestEstimateMonthPending(t *testing.T) {
	box := &Box{YieldKind: YieldCdiPercent, YieldRateBp: 10000}
	dep := []Movement{{TransactionId: 1, UnixTime: at3(2026, 12, 29, 9).Unix(), Kind: MovementDeposit, Amount: 100000}}
	cdi := fakeRates{days: businessDays(time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC), 5, 5_000_000)}

	// Dec 29, 30, 31, Jan 1, Jan 4 at 0.05% a day; "now" is Jan 5. Only Jan 1 and Jan 4 are in
	// the month: 100000 * (1.0005^5 - 1.0005^3) = 100.175.
	got, err := RateEstimator{Rates: cdi}.Estimate(context.Background(), box, dep, time.Time{}, at3(2027, 1, 5, 10))
	if err != nil {
		t.Fatal(err)
	}
	if got.Pending != 250 || got.MonthPending != 100 {
		t.Fatalf("got pending %d month %d, want 250 and 100", got.Pending, got.MonthPending)
	}

	// Before the first rate day of the month nothing is earned in it.
	got, err = RateEstimator{Rates: cdi}.Estimate(context.Background(), box, dep, time.Time{}, at3(2026, 12, 29, 20))
	if err != nil || got.MonthPending != 0 {
		t.Fatalf("got %+v, %v", got, err)
	}

	// Confirmed yields count only inside the month.
	ms := []Movement{
		{Kind: MovementYield, UnixTime: at3(2026, 12, 31, 20).Unix(), Amount: 70},
		{Kind: MovementYield, UnixTime: at3(2027, 1, 3, 20).Unix(), Amount: 30},
		{Kind: MovementDeposit, UnixTime: at3(2027, 1, 3, 20).Unix(), Amount: 999},
	}
	if sum := ConfirmedYieldInMonth(ms, at3(2027, 1, 5, 10)); sum != 30 {
		t.Fatalf("confirmed %d", sum)
	}
}
