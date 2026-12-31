package savings

import (
	"context"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// Withdrawal is what redeeming a box today would pay, by estimate, and how much of it the box's
// redeem rule actually releases. Gain - Iof - Ir is what the yield leaves after taxes, and
// Net = Available + Locked + Uncredited.
type Withdrawal struct {
	// Rule is the box's redeem rule, or "savings" for poupança (its rule is set by law).
	Rule string `json:"rule"`
	// Gain is the yield on top of the money still deposited: expected value - principal.
	Gain int64 `json:"gain"`
	Iof  int64 `json:"iof"`
	Ir   int64 `json:"ir"`
	// Net is the expected value minus IOF and income tax.
	Net int64 `json:"net"`
	// Available can be redeemed today. It is always 0 when the rule is unknown: the app does not
	// state that money can leave when it does not know.
	Available int64 `json:"available"`
	// Locked is held by a grace period or a maturity date; NextUnlockAmount of it is released on
	// NextUnlockDate.
	Locked           int64  `json:"locked"`
	NextUnlockDate   string `json:"nextUnlockDate"`
	NextUnlockAmount int64  `json:"nextUnlockAmount"`
	// Uncredited is poupança yield estimated since the last anniversary of each deposit, which
	// the bank does not pay when the money leaves before the next one.
	Uncredited int64 `json:"uncredited"`
	// LockedRecorded is the part of the recorded balance held by the rule, gross: no taxes taken
	// off and no estimated yield, unlike Locked.
	LockedRecorded int64 `json:"-"`
}

// LockedBalance is the part of the recorded balance that cannot be withdrawn within a day: what a
// grace period or a maturity date still holds, or all of it when the money takes more than a day
// to arrive. A box without a rule informed counts as withdrawable, as in the emergency reserve.
// Taxes and estimated yield alone lock nothing.
func (v BoxView) LockedBalance() int64 {
	balance := max(v.Balance, 0)
	if v.Box != nil && v.LiquidityDays > 1 {
		return balance
	}

	return min(v.Withdrawal.LockedRecorded, balance)
}

// lockedRecorded splits the recorded balance over the open lots and adds up those the redeem rule
// still holds. A maturity date holds the whole balance.
func lockedRecorded(box *Box, lots []Lot, estimates []int64, balance int64, now time.Time) int64 {
	balance = max(balance, 0)
	views, w := PlanWithdrawal(box, lots, estimates, balance, 0, now)
	switch w.Rule {
	case RedeemMaturity:
		if box.MaturityDate > now.Format(taxrules.DateLayout) {
			return balance
		}
	case RedeemGrace:
		var locked int64
		for _, lot := range views {
			if lot.UnlockDate != "" {
				locked += lot.Remaining + lot.Gain
			}
		}
		return min(locked, balance)
	}

	return 0
}

// RuleSavings is the Withdrawal rule of poupança boxes.
const RuleSavings = "savings"

// allotGain splits total over the lots in proportion to weights, keeping the sum exact.
func allotGain(total int64, weights []int64) []int64 {
	parts := make([]int64, len(weights))
	sum := new(big.Int)
	for _, w := range weights {
		sum.Add(sum, big.NewInt(w))
	}
	if total <= 0 || sum.Sign() <= 0 {
		return parts
	}

	seen := new(big.Int)
	var given int64
	for i, w := range weights {
		seen.Add(seen, big.NewInt(w))
		upTo := new(big.Int).Mul(big.NewInt(total), seen)
		upTo.Quo(upTo, sum)
		parts[i] = upTo.Int64() - given
		given = upTo.Int64()
	}

	return parts
}

// unlockDate returns the day a deposit can first leave the box ("" when the rule does not hold it).
func unlockDate(box *Box, deposit time.Time) string {
	switch {
	case box.TaxKind == TaxExempt:
		return ""
	case box.RedeemRule == RedeemGrace:
		return deposit.AddDate(0, 0, box.GraceDays).Format(taxrules.DateLayout)
	case box.RedeemRule == RedeemMaturity:
		return box.MaturityDate
	default:
		return ""
	}
}

// PlanWithdrawal works out each open lot and the box totals. expected is the value the box shows
// (recorded balance plus pending estimate), so the totals add up to the number on screen: the
// yield is expected - principal, split over the lots like the estimated yield of each (or by money
// and time when there is no estimate). uncredited is the poupança yield not paid yet.
func PlanWithdrawal(box *Box, lots []Lot, estimates []int64, expected, uncredited int64, now time.Time) ([]LotView, Withdrawal) {
	var principal, estimated int64
	for i, l := range lots {
		principal += l.Remaining
		if i < len(estimates) {
			estimated += estimates[i]
		}
	}

	gain := max(expected-principal, 0)
	weights := make([]int64, len(lots))
	for i, l := range lots {
		if estimated > 0 {
			if i < len(estimates) {
				weights[i] = estimates[i]
			}
			continue
		}
		days := taxrules.DaysHeld(time.Unix(l.UnixTime, 0).In(now.Location()), now)
		weights[i] = l.Remaining / 100 * int64(days+1)
	}

	views, total := LotTaxes(box, lots, allotGain(gain, weights), now)

	w := Withdrawal{Rule: box.RedeemRule, Gain: gain, Iof: total.Iof, Ir: total.Ir, Net: expected - total.Iof - total.Ir}
	if box.TaxKind == TaxExempt {
		w.Rule = RuleSavings
		w.Uncredited = min(max(uncredited, 0), gain)
	} else if w.Rule == "" {
		w.Rule = RedeemUnknown
	}

	today := now.Format(taxrules.DateLayout)
	for i := range views {
		date := unlockDate(box, time.Unix(views[i].UnixTime, 0).In(now.Location()))
		if date <= today {
			continue
		}
		views[i].UnlockDate = date
		w.Locked += views[i].Net
		switch {
		case w.NextUnlockDate == "" || date < w.NextUnlockDate:
			w.NextUnlockDate, w.NextUnlockAmount = date, views[i].Net
		case date == w.NextUnlockDate:
			w.NextUnlockAmount += views[i].Net
		}
	}
	// A maturity date holds the whole box, also money that is no deposit lot (leftover yield).
	if w.Rule == RedeemMaturity && box.MaturityDate > today {
		w.Locked = w.Net
		w.NextUnlockDate, w.NextUnlockAmount = box.MaturityDate, w.Net
	}

	if w.Rule != RedeemUnknown {
		w.Available = max(w.Net-w.Locked-w.Uncredited, 0)
	}

	return views, w
}

// SavingsAnniversary returns the last day, up to now, on which poupança credited the yield of a
// deposit: monthly on the deposit's day, and on the 1st of the next month for deposits of the
// 29th, 30th and 31st (Lei 8.177/1991, art. 12). Before the first one it is the deposit day.
func SavingsAnniversary(deposit, now time.Time) time.Time {
	first := time.Date(deposit.Year(), deposit.Month(), deposit.Day(), 0, 0, 0, 0, now.Location())
	if first.Day() > 28 {
		first = time.Date(first.Year(), first.Month()+1, 1, 0, 0, 0, 0, now.Location())
	}

	last := time.Date(now.Year(), now.Month(), first.Day(), 0, 0, 0, 0, now.Location())
	if last.After(now) {
		last = last.AddDate(0, -1, 0)
	}
	if last.Before(first) {
		return time.Date(deposit.Year(), deposit.Month(), deposit.Day(), 0, 0, 0, 0, now.Location())
	}

	return last
}

// uncreditedYield estimates the poupança yield of the open lots that was not credited yet.
func (s *Service) uncreditedYield(ctx context.Context, box *Box, lots []Lot, estimates []int64, now time.Time) (int64, error) {
	if box.TaxKind != TaxExempt || s.Estimator == nil {
		return 0, nil
	}

	var sum int64
	for i, l := range lots {
		if i >= len(estimates) || estimates[i] <= 0 {
			continue
		}
		credited, err := s.Estimator.LotGains(ctx, box, lots[i:i+1], SavingsAnniversary(time.Unix(l.UnixTime, 0).In(now.Location()), now))
		if err != nil {
			return 0, err
		}
		sum += estimates[i] - credited[0]
	}

	return sum, nil
}
