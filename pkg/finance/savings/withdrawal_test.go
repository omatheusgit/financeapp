package savings

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPlanWithdrawal(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	at := func(month time.Month, day int) int64 {
		return time.Date(2026, month, day, 12, 0, 0, 0, time.UTC).Unix()
	}
	// An old deposit (past the IOF days) and one of 10 days ago; the box shows 2 133.00.
	lots := []Lot{{UnixTime: at(10, 1), Remaining: 100000}, {UnixTime: at(12, 17), Remaining: 100000}}
	estimates := []int64{3000, 300}

	cases := []struct {
		name              string
		box               Box
		available, locked int64
		nextDate          string
	}{
		{"daily: a new deposit holds nothing", Box{RedeemRule: RedeemDaily}, 0, 0, ""},
		{"unknown: never says it can leave", Box{RedeemRule: RedeemUnknown}, 0, 0, ""},
		{"grace: only the new deposit waits", Box{RedeemRule: RedeemGrace, GraceDays: 30}, 0, 1, "2027-01-16"},
		{"maturity: everything waits", Box{RedeemRule: RedeemMaturity, MaturityDate: "2027-06-01"}, 0, 1, "2027-06-01"},
		{"maturity reached", Box{RedeemRule: RedeemMaturity, MaturityDate: "2026-12-27"}, 0, 0, ""},
	}

	for _, c := range cases {
		c.box.TaxKind = TaxIrRegressive
		views, w := PlanWithdrawal(&c.box, lots, estimates, 203300, 0, now)

		assert.Equal(t, int64(3300), w.Gain, c.name)
		assert.Equal(t, int64(203300)-w.Iof-w.Ir, w.Net, c.name)
		assert.Equal(t, w.Net, views[0].Net+views[1].Net, c.name)
		assert.Equal(t, c.nextDate, w.NextUnlockDate, c.name)
		assert.Positive(t, w.Iof, c.name) // only the 10-day deposit pays it
		assert.Zero(t, views[0].Tax.Iof, c.name)

		switch {
		case w.Rule == RedeemUnknown:
			assert.Zero(t, w.Available, c.name)
		case c.locked == 0:
			assert.Equal(t, w.Net, w.Available, c.name)
		case c.box.RedeemRule == RedeemGrace:
			assert.Equal(t, views[1].Net, w.Locked, c.name)
			assert.Equal(t, views[0].Net, w.Available, c.name)
		default:
			assert.Equal(t, w.Net, w.Locked, c.name)
			assert.Zero(t, w.Available, c.name)
		}
	}
}

func TestPlanWithdrawalSavingsKeepsUncreditedYield(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	lots := []Lot{{UnixTime: now.AddDate(0, -2, 0).Unix(), Remaining: 100000}}

	_, w := PlanWithdrawal(&Box{TaxKind: TaxExempt, RedeemRule: RedeemUnknown}, lots, []int64{1000}, 101000, 300, now)

	assert.Equal(t, RuleSavings, w.Rule)
	assert.Equal(t, int64(101000), w.Net)
	assert.Equal(t, int64(100700), w.Available)
}

func TestAllotGainKeepsTheTotal(t *testing.T) {
	assert.Equal(t, []int64{33, 33, 34}, allotGain(100, []int64{1, 1, 1}))
	assert.Equal(t, []int64{0, 0}, allotGain(100, []int64{0, 0}))
}

func TestSavingsAnniversary(t *testing.T) {
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	now := day(2026, 12, 27)

	assert.Equal(t, day(2026, 12, 10), SavingsAnniversary(day(2026, 10, 10), now))
	assert.Equal(t, day(2026, 11, 28), SavingsAnniversary(day(2026, 10, 28), now))
	assert.Equal(t, day(2026, 12, 1), SavingsAnniversary(day(2026, 10, 31), now))
	assert.Equal(t, day(2026, 12, 20), SavingsAnniversary(day(2026, 12, 20), now))
}

// LockedBalance is checked against what PlanWithdrawal really returns.
func TestLockedBalance(t *testing.T) {
	now := time.Date(2026, time.December, 21, 9, 0, 0, 0, time.UTC)
	lots := []Lot{
		{UnixTime: now.AddDate(0, 0, -100).Unix(), Amount: 30000, Remaining: 30000},
		{UnixTime: now.AddDate(0, 0, -10).Unix(), Amount: 70000, Remaining: 70000},
	}

	for _, test := range []struct {
		name string
		box  Box
		want int64
	}{
		{"unknown", Box{TaxKind: TaxIrRegressive}, 0},
		{"daily", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemDaily}, 0},
		{"grace holds the new deposit", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemGrace, GraceDays: 30}, 70000},
		{"grace over", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemGrace, GraceDays: 5}, 0},
		{"maturity ahead", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemMaturity, MaturityDate: "2027-01-01"}, 100000},
		{"maturity today", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemMaturity, MaturityDate: "2026-12-21"}, 0},
		{"poupanca", Box{TaxKind: TaxExempt, RedeemRule: RedeemGrace, GraceDays: 30}, 0},
		{"one day to arrive", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemDaily, LiquidityDays: 1}, 0},
		{"two days to arrive", Box{TaxKind: TaxIrRegressive, RedeemRule: RedeemDaily, LiquidityDays: 2}, 100000},
	} {
		// Taxes on confirmed yield and pending estimated yield never change what is locked.
		for _, yield := range []struct{ balance, pending int64 }{{100000, 0}, {110000, 0}, {100000, 30000}, {110000, 30000}} {
			_, w := PlanWithdrawal(&test.box, lots, nil, yield.balance+yield.pending, 0, now)
			w.LockedRecorded = lockedRecorded(&test.box, lots, nil, yield.balance, now)
			view := BoxView{Box: &test.box, Balance: yield.balance, Withdrawal: w}
			want := test.want
			if want == 100000 {
				want = yield.balance
			}
			// The locked deposit gets its share of the recorded gain, by money and days held.
			low, high := want, want
			if want == 70000 {
				high += yield.balance - 100000
			}
			if got := view.LockedBalance(); got < low || got > high {
				t.Errorf("%s %+v: locked %d, want %d..%d", test.name, yield, got, low, high)
			}
		}
	}
}
