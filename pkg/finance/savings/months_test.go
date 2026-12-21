package savings

import (
	"context"
	"math"
	"testing"
	"time"
)

type memMonths struct{ rows []*MonthYield }

func (m *memMonths) ListMonths(_ context.Context, uid, accountId int64) ([]*MonthYield, error) {
	var out []*MonthYield
	for _, r := range m.rows {
		if r.Uid == uid && (accountId == 0 || r.AccountId == accountId) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memMonths) AddMonth(_ context.Context, row *MonthYield) (bool, error) {
	for _, r := range m.rows {
		if r.AccountId == row.AccountId && r.Month == row.Month {
			return false, nil
		}
	}
	m.rows = append(m.rows, row)
	return true, nil
}

func (m *memMonths) BoxOwners(context.Context) ([]int64, error) { return []int64{alice}, nil }

func TestCloseMonths(t *testing.T) {
	ctx := context.Background()
	s, store, bank := newService()
	months := &memMonths{}
	// 0.05% a day on every weekday from Mon 30 Nov 2026 (28 weekdays, to Wed 6 Jan).
	cdi := fakeRates{days: businessDays(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), 28, 5_000_000)}
	s.Estimator = RateEstimator{Rates: cdi}
	s.Rates = cdi
	s.Months = months

	_ = store.SaveBox(ctx, &Box{AccountId: boxId, Uid: alice, YieldKind: YieldCdiPercent, YieldRateBp: 10000, TaxKind: TaxIrRegressive})
	bank.deposit(100000, at3(2026, 11, 30, 9))

	now := at3(2027, 1, 12, 10) // 12 Jan: November and December are over, January is not
	added, err := s.CloseMonths(ctx, alice, brt, now)
	if err != nil || added != 2 {
		t.Fatalf("added %d, %v", added, err)
	}

	hist, _ := s.MonthHistory(ctx, alice, 0)
	if len(hist) != 2 || hist[0].Month != "2026-11" || hist[1].Month != "2026-12" {
		t.Fatalf("history %+v", hist)
	}
	// 30 Nov earns one day: 100000 * 0.0005 = 50 centavos; the rest of the 24 business days to 31 Dec
	// falls in December. Together: 100000 * (1.0005^24 - 1).
	if hist[0].Estimated != 50 || hist[0].Confirmed != 0 || hist[0].Zone != brt.String() {
		t.Fatalf("november %+v", hist[0])
	}
	want := math.Round(100000 * (math.Pow(1.0005, 24) - 1))
	if got := float64(hist[0].Estimated + hist[1].Estimated); math.Abs(got-want) > 1 {
		t.Fatalf("november+december %v, want %v", got, want)
	}

	// Running again changes nothing.
	again, err := s.CloseMonths(ctx, alice, brt, now.Add(time.Hour))
	if err != nil || again != 0 || len(months.rows) != 2 {
		t.Fatalf("second run added %d rows (%d total), %v", again, len(months.rows), err)
	}
}

func TestCloseMonthsWaitsForRates(t *testing.T) {
	ctx := context.Background()
	s, store, bank := newService()
	months := &memMonths{}
	// Rates stop on 18 December: December cannot be closed yet, November can.
	cdi := fakeRates{days: businessDays(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), 15, 5_000_000)}
	s.Estimator = RateEstimator{Rates: cdi}
	s.Rates = cdi
	s.Months = months

	_ = store.SaveBox(ctx, &Box{AccountId: boxId, Uid: alice, YieldKind: YieldCdiPercent, YieldRateBp: 10000, TaxKind: TaxIrRegressive})
	bank.deposit(100000, at3(2026, 11, 30, 9))

	added, err := s.CloseMonths(ctx, alice, brt, at3(2027, 1, 12, 10))
	if err != nil || added != 1 || months.rows[0].Month != "2026-11" {
		t.Fatalf("added %d, %v, %+v", added, err, months.rows)
	}

	// Without a month store or rates nothing happens (and nothing fails).
	bare, _, _ := newService()
	if n, err := bare.CloseMonths(ctx, alice, brt, at3(2027, 1, 12, 10)); n != 0 || err != nil {
		t.Fatalf("bare service: %d, %v", n, err)
	}
}

func TestConfirmedBetween(t *testing.T) {
	ms := []Movement{
		{Kind: MovementYield, UnixTime: at3(2026, 11, 30, 23).Unix(), Amount: 5},
		{Kind: MovementYield, UnixTime: at3(2026, 12, 1, 0).Unix(), Amount: 70},
		{Kind: MovementYield, UnixTime: at3(2026, 12, 31, 23).Unix(), Amount: 30},
		{Kind: MovementYield, UnixTime: at3(2027, 1, 1, 0).Unix(), Amount: 9},
		{Kind: MovementDeposit, UnixTime: at3(2026, 12, 5, 0).Unix(), Amount: 999},
	}
	if got := confirmedBetween(ms, at3(2026, 12, 1, 0), at3(2027, 1, 1, 0)); got != 100 {
		t.Fatalf("got %d", got)
	}
}
