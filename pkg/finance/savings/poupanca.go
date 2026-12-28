package savings

import (
	"context"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

// Poupança is not chosen by the owner: the law sets what it yields (the official series has it
// ready) and it is credited once a month on the day of each deposit, nothing in between. The CDI
// percent or rate a box may have stored is ignored.

func followsSavingsRule(box *Box) bool {
	return box.TaxKind == TaxExempt && box.YieldKind != YieldNone
}

// firstPeriod is the day a deposit starts its first period: deposits of the 29th, 30th and 31st
// start on the 1st of the next month (Lei 8.177/1991, art. 12).
func firstPeriod(deposit time.Time) time.Time {
	if deposit.Day() > 28 {
		return time.Date(deposit.Year(), deposit.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	}
	return deposit
}

// savingsRates returns the rate of each period start between two dates.
func (e RateEstimator) savingsRates(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	list, err := e.Rates.SavingsRates(ctx, from, to)
	if err != nil {
		return nil, err
	}
	byStart := make(map[string]int64, len(list))
	for _, r := range list {
		byStart[r.RateDate] = r.ValueE8
	}
	return byStart, nil
}

func monthlyYield(amount *big.Float, valueE8 int64) *big.Float {
	r := new(big.Float).SetPrec(precision).SetInt64(valueE8)
	r.Quo(r, new(big.Float).SetPrec(precision).SetInt64(rates.Scale*100))
	return r.Mul(r, amount)
}

type savingsDeposit struct {
	start  time.Time // start of the period still open
	amount *big.Float
}

// estimateSavings credits each deposit on its anniversaries up to now. Withdrawals take the oldest
// deposits first. Credits up to the last value check are already in the confirmed balance.
func (e RateEstimator) estimateSavings(ctx context.Context, movements []Movement, anchor, now, monthStart time.Time) (Estimate, error) {
	if len(movements) == 0 {
		return Estimate{}, nil
	}
	latest, err := e.Rates.LatestSavings(ctx)
	if err != nil || latest == nil {
		return Estimate{}, err
	}

	loc := now.Location()
	today := dateIn(now.Unix(), loc)
	byStart, err := e.savingsRates(ctx, dateIn(movements[0].UnixTime, loc), today)
	if err != nil {
		return Estimate{}, err
	}
	var checked time.Time
	if !anchor.IsZero() {
		checked = dateIn(anchor.Unix(), loc)
	}

	earned := new(big.Float).SetPrec(precision)
	month := new(big.Float).SetPrec(precision)
	var deposits []*savingsDeposit
	credit := func(limit time.Time) {
		for _, d := range deposits {
			for {
				end := d.start.AddDate(0, 1, 0)
				value, known := byStart[d.start.Format(rates.DateLayout)]
				if end.After(limit) || !known {
					break
				}
				if checked.IsZero() || end.After(checked) {
					y := monthlyYield(d.amount, value)
					d.amount.Add(d.amount, y)
					earned.Add(earned, y)
					if !end.Before(monthStart) {
						month.Add(month, y)
					}
				}
				d.start = end
			}
		}
	}

	for _, m := range movements {
		day := dateIn(m.UnixTime, loc)
		credit(day)
		amount := new(big.Float).SetPrec(precision).SetInt64(m.Amount)
		if m.Amount > 0 {
			deposits = append(deposits, &savingsDeposit{start: firstPeriod(day), amount: amount})
			continue
		}
		left := amount.Neg(amount)
		for _, d := range deposits {
			if left.Sign() <= 0 {
				break
			}
			taken := new(big.Float).SetPrec(precision).Set(left)
			if d.amount.Cmp(taken) < 0 {
				taken.Set(d.amount)
			}
			d.amount.Sub(d.amount, taken)
			left.Sub(left, taken)
		}
	}
	credit(today)

	// Nothing accrues between anniversaries, so there is no daily figure.
	return Estimate{Pending: roundCents(earned), MonthPending: roundCents(month), RateDate: latest.RateDate}, nil
}

// savingsLotGains is LotGains under the poupança rule.
func (e RateEstimator) savingsLotGains(ctx context.Context, lots []Lot, now time.Time) ([]int64, error) {
	gains := make([]int64, len(lots))
	loc := now.Location()
	today := dateIn(now.Unix(), loc)

	for i, l := range lots {
		if l.Remaining <= 0 {
			continue
		}
		start := firstPeriod(dateIn(l.UnixTime, loc))
		byStart, err := e.savingsRates(ctx, start, today)
		if err != nil {
			return gains, err
		}
		amount := new(big.Float).SetPrec(precision).SetInt64(l.Remaining)
		for {
			end := start.AddDate(0, 1, 0)
			value, known := byStart[start.Format(rates.DateLayout)]
			if end.After(today) || !known {
				break
			}
			amount.Add(amount, monthlyYield(amount, value))
			start = end
		}
		gains[i] = roundCents(amount.Sub(amount, new(big.Float).SetInt64(l.Remaining)))
	}

	return gains, nil
}
