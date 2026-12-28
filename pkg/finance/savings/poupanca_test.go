package savings

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

// monthlyRates returns 0.5% for a period starting on each day from start.
func monthlyRates(start time.Time, days int) []rates.Rate {
	var out []rates.Rate
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i)
		out = append(out, rates.Rate{Series: rates.SeriesSavings, RateDate: d.Format(rates.DateLayout), ValueE8: 50_000_000})
	}
	return out
}

func TestPoupancaYieldsOnlyOnAnniversaries(t *testing.T) {
	source := fakeRates{savings: monthlyRates(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 120)}
	estimator := RateEstimator{Rates: source}
	// the stored percent of CDI is ignored
	box := &Box{TaxKind: TaxExempt, YieldKind: YieldCdiPercent, YieldRateBp: 10000}
	move := func(amount int64, when time.Time) Movement {
		return Movement{UnixTime: when.Unix(), Kind: MovementDeposit, Amount: amount}
	}
	estimate := func(now, anchor time.Time, movements ...Movement) Estimate {
		e, err := estimator.Estimate(context.Background(), box, movements, anchor, now)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	jan10 := move(100_000, at3(2026, 1, 10, 12))

	if e := estimate(at3(2026, 2, 9, 10), time.Time{}, jan10); e.Pending != 0 || e.Daily != 0 {
		t.Errorf("before the first anniversary: %+v", e)
	}
	if e := estimate(at3(2026, 2, 10, 10), time.Time{}, jan10); e.Pending != 500 {
		t.Errorf("on the first anniversary: %d", e.Pending)
	}
	// 1000.00 x 1.005 x 1.005
	if e := estimate(at3(2026, 3, 10, 10), time.Time{}, jan10); e.Pending != 1003 || e.MonthPending != 503 {
		t.Errorf("second month: %+v", e)
	}
	// a withdrawal before the anniversary loses the yield of what was taken
	if e := estimate(at3(2026, 2, 10, 10), time.Time{}, jan10, move(-40_000, at3(2026, 2, 9, 12))); e.Pending != 300 {
		t.Errorf("after a withdrawal: %d", e.Pending)
	}
	// what the owner confirmed is not counted again
	if e := estimate(at3(2026, 3, 10, 10), at3(2026, 2, 15, 10), jan10); e.Pending != 500 {
		t.Errorf("after a check: %d", e.Pending)
	}
	// a deposit of the 31st starts on the 1st
	jan31 := move(100_000, at3(2026, 1, 31, 12))
	if e := estimate(at3(2026, 2, 28, 10), time.Time{}, jan31); e.Pending != 0 {
		t.Errorf("day 31 too early: %d", e.Pending)
	}
	if e := estimate(at3(2026, 3, 1, 10), time.Time{}, jan31); e.Pending != 500 {
		t.Errorf("day 31: %d", e.Pending)
	}

	gains, err := estimator.LotGains(context.Background(), box, []Lot{{UnixTime: jan10.UnixTime, Remaining: 100_000}}, at3(2026, 2, 20, 10))
	if err != nil || gains[0] != 500 {
		t.Errorf("lot gains: %v %v", gains, err)
	}

	month, err := estimator.EstimateMonth(context.Background(), box, []Movement{jan10}, time.Time{}, brt, 2026, time.February)
	if err != nil || month.MonthPending != 500 {
		t.Errorf("february: %+v %v", month, err)
	}
}
