package savings

import (
	"context"
	"math"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

// Rates reads stored CDI values (pkg/finance/rates).
type Rates interface {
	// DailyCdi returns the CDI values between two dates (inclusive), oldest first.
	DailyCdi(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
	// LatestCdi returns the most recent CDI value, or nil when there is none yet.
	LatestCdi(ctx context.Context) (*rates.Rate, error)
	// SavingsRates returns the poupança rates between two start dates (inclusive), oldest first.
	SavingsRates(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
	// LatestSavings returns the most recent poupança rate, or nil when there is none yet.
	LatestSavings(ctx context.Context) (*rates.Rate, error)
}

// RateEstimator estimates yield with the official daily CDI. The CDI series has business days
// only, so it is also the calendar for fixed-rate boxes (252 business days a year).
type RateEstimator struct {
	Rates Rates
}

// precision of the big.Float math; money is rounded to centavos only at the end.
const precision = 256

// DailyRate returns the yield rate of one business day for a box, as a fraction (0.00055131 for
// 100% of a CDI of 0.055131% a day). It returns nil when the box does not yield.
func DailyRate(box *Box, cdi rates.Rate) *big.Float {
	switch box.YieldKind {
	case YieldCdiPercent:
		// cdi% * (bp / 10000) / 100
		r := new(big.Float).SetPrec(precision).SetInt64(cdi.ValueE8)
		r.Mul(r, new(big.Float).SetPrec(precision).SetInt64(int64(box.YieldRateBp)))
		r.Quo(r, new(big.Float).SetPrec(precision).SetInt64(rates.Scale*100*10000))
		return r
	case YieldFixedRate:
		// (1 + rate)^(1/252) - 1. The annual rate is a rate, not money; float64 has enough digits
		// for a daily factor (the result is rounded to centavos).
		annual := float64(box.YieldRateBp) / 10000
		return new(big.Float).SetPrec(precision).SetFloat64(math.Pow(1+annual, 1.0/252) - 1)
	default:
		return nil
	}
}

// roundCents rounds a non-negative amount to the nearest centavo (half up).
func roundCents(v *big.Float) int64 {
	if v.Sign() <= 0 {
		return 0
	}
	half := new(big.Float).SetPrec(precision).SetFloat64(0.5)
	i, _ := new(big.Float).SetPrec(precision).Add(v, half).Int(nil)
	return i.Int64()
}

func dateIn(unixTime int64, loc *time.Location) time.Time {
	t := time.Unix(unixTime, 0).In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Estimate implements Estimator.
//
// The pending yield starts at the last value check (the typed value is the truth at that moment)
// or, for a box never checked, at the first movement. For every business day d from that date up
// to yesterday, the money in the box at the end of d (balance + yield so far) earns the rate of d,
// which the bank credits the next business day. Movements after the check change the balance on
// their own dates.
func (e RateEstimator) Estimate(ctx context.Context, box *Box, movements []Movement, anchor, now time.Time) (Estimate, error) {
	today := dateIn(now.Unix(), now.Location())
	return e.estimate(ctx, box, movements, anchor, now, time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC))
}

// EstimateMonth estimates the yield of a past month, as the app would have shown it on the first
// instant of the next month: movements after the month are
// ignored (anchor must already be the last check before the month ends). Estimate.MonthPending is the unconfirmed yield of the month; Estimate.Pending also
// holds earlier unconfirmed days.
func (e RateEstimator) EstimateMonth(ctx context.Context, box *Box, movements []Movement, anchor time.Time, loc *time.Location, year int, month time.Month) (Estimate, error) {
	next := time.Date(year, month+1, 1, 0, 0, 0, 0, loc)
	within := make([]Movement, 0, len(movements))
	for _, m := range movements {
		if m.UnixTime < next.Unix() {
			within = append(within, m)
		}
	}
	if followsSavingsRule(box) {
		// what is credited on the 1st of the next month belongs to that month
		return e.estimateSavings(ctx, within, anchor, next.Add(-time.Second), time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
	}
	return e.estimate(ctx, box, within, anchor, next, time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

func (e RateEstimator) estimate(ctx context.Context, box *Box, movements []Movement, anchor, now, monthStart time.Time) (Estimate, error) {
	if box.YieldKind == YieldNone || len(movements) == 0 {
		return Estimate{}, nil
	}
	if followsSavingsRule(box) {
		return e.estimateSavings(ctx, movements, anchor, now, monthStart)
	}

	latest, err := e.Rates.LatestCdi(ctx)
	if err != nil || latest == nil {
		return Estimate{}, err
	}

	loc := now.Location()
	today := dateIn(now.Unix(), loc)
	start := dateIn(movements[0].UnixTime, loc)
	if !anchor.IsZero() {
		start = dateIn(anchor.Unix(), loc)
	}

	yesterday := today.AddDate(0, 0, -1)
	days, err := e.Rates.DailyCdi(ctx, start, yesterday)
	if err != nil {
		return Estimate{}, err
	}

	balance := new(big.Float).SetPrec(precision)
	next := 0
	addUntil := func(limit time.Time, inclusive bool) {
		for next < len(movements) {
			m := movements[next]
			if !anchor.IsZero() && m.UnixTime <= anchor.Unix() {
				// Already part of the balance the owner confirmed at the check.
				balance.Add(balance, new(big.Float).SetInt64(m.Amount))
				next++
				continue
			}
			d := dateIn(m.UnixTime, loc)
			if d.After(limit) || (!inclusive && d.Equal(limit)) {
				return
			}
			balance.Add(balance, new(big.Float).SetInt64(m.Amount))
			next++
		}
	}

	addUntil(start, false)
	earned := new(big.Float).SetPrec(precision)
	var earnedBeforeMonth *big.Float
	for _, day := range days {
		if earnedBeforeMonth == nil && !day.Date().Before(monthStart) {
			earnedBeforeMonth = new(big.Float).SetPrec(precision).Copy(earned)
		}
		addUntil(day.Date(), true)
		rate := DailyRate(box, day)
		if rate == nil {
			break
		}
		money := new(big.Float).SetPrec(precision).Add(balance, earned)
		if money.Sign() <= 0 {
			continue
		}
		earned.Add(earned, money.Mul(money, rate))
	}
	addUntil(today, true)

	pending := roundCents(earned)
	var monthPending int64
	if earnedBeforeMonth == nil {
		earnedBeforeMonth = earned // no rate day this month yet
	}
	monthPending = roundCents(new(big.Float).SetPrec(precision).Sub(earned, earnedBeforeMonth))

	// One business day at the latest rate, on what the box should hold now.
	expected := new(big.Float).SetPrec(precision).Add(balance, new(big.Float).SetInt64(pending))
	var daily int64
	if rate := DailyRate(box, *latest); rate != nil && expected.Sign() > 0 {
		daily = roundCents(expected.Mul(expected, rate))
	}

	return Estimate{Pending: pending, MonthPending: monthPending, Daily: daily, RateDate: latest.RateDate}, nil
}

// LotGains implements Estimator: the yield each open lot earned from its deposit date to
// yesterday, compounding the daily rate on what is left of it. Withdrawals took money from the
// oldest lots first (BuildLots), so a lot's remaining amount stands for the whole period.
func (e RateEstimator) LotGains(ctx context.Context, box *Box, lots []Lot, now time.Time) ([]int64, error) {
	gains := make([]int64, len(lots))
	if box.YieldKind == YieldNone || len(lots) == 0 {
		return gains, nil
	}

	if followsSavingsRule(box) {
		return e.savingsLotGains(ctx, lots, now)
	}

	loc := now.Location()
	first := dateIn(lots[0].UnixTime, loc)
	for _, l := range lots[1:] {
		if d := dateIn(l.UnixTime, loc); d.Before(first) {
			first = d
		}
	}

	days, err := e.Rates.DailyCdi(ctx, first, dateIn(now.Unix(), loc).AddDate(0, 0, -1))
	if err != nil || len(days) == 0 {
		return gains, err
	}

	one := new(big.Float).SetPrec(precision).SetInt64(1)
	for i, l := range lots {
		if l.Remaining <= 0 {
			continue
		}
		start := dateIn(l.UnixTime, loc)
		factor := new(big.Float).SetPrec(precision).SetInt64(1)
		for _, day := range days {
			if day.Date().Before(start) {
				continue
			}
			rate := DailyRate(box, day)
			if rate == nil {
				break
			}
			factor.Mul(factor, new(big.Float).SetPrec(precision).Add(one, rate))
		}
		factor.Sub(factor, one)
		gains[i] = roundCents(factor.Mul(factor, new(big.Float).SetPrec(precision).SetInt64(l.Remaining)))
	}

	return gains, nil
}

// ConfirmedYieldInMonth sums the yields the owner confirmed (value checks) dated in the month of
// now, in the zone of now.
func ConfirmedYieldInMonth(movements []Movement, now time.Time) int64 {
	loc := now.Location()
	var sum int64
	for _, m := range movements {
		if m.Kind != MovementYield {
			continue
		}
		t := time.Unix(m.UnixTime, 0).In(loc)
		if t.Year() == now.Year() && t.Month() == now.Month() {
			sum += m.Amount
		}
	}
	return sum
}
