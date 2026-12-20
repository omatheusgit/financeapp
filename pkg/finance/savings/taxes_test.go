package savings

import (
	"context"
	"testing"
	"time"
)

func TestLotGains(t *testing.T) {
	dec7 := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	cdi := fakeRates{days: businessDays(dec7, 3, 5_000_000)}
	now := at3(2026, 12, 10, 10)
	box := &Box{YieldKind: YieldCdiPercent, YieldRateBp: 10000}

	lots := []Lot{
		{TransactionId: 1, UnixTime: at3(2026, 12, 7, 9).Unix(), Amount: 100000, Remaining: 100000}, // 3 days: 150.075
		{TransactionId: 2, UnixTime: at3(2026, 12, 9, 9).Unix(), Amount: 50000, Remaining: 50000},   // 1 day: 25
		{TransactionId: 3, UnixTime: at3(2026, 12, 10, 8).Unix(), Amount: 7000, Remaining: 7000},    // today: 0
	}
	gains, err := RateEstimator{Rates: cdi}.LotGains(context.Background(), box, lots, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(gains) != 3 || gains[0] != 150 || gains[1] != 25 || gains[2] != 0 {
		t.Fatalf("gains %v", gains)
	}

	none, _ := RateEstimator{Rates: cdi}.LotGains(context.Background(), &Box{YieldKind: YieldNone}, lots, now)
	if len(none) != 3 || none[0] != 0 {
		t.Fatalf("no-yield gains %v", none)
	}
}

func TestLotTaxes(t *testing.T) {
	now := at3(2027, 3, 1, 10)
	lots := []Lot{
		{TransactionId: 1, UnixTime: at3(2027, 2, 19, 9).Unix(), Amount: 100000, Remaining: 100000}, // day 10
		{TransactionId: 2, UnixTime: at3(2026, 12, 1, 9).Unix(), Amount: 50000, Remaining: 50000},   // day 90
	}
	gains := []int64{1000, 1500}

	views, total := LotTaxes(&Box{TaxKind: TaxIrRegressive}, lots, gains, now)
	// Lot 1: IOF 66% of 10.00 = 6.60, IR 22.5% of 3.40 = 0.77, net 1000.00 + 10.00 - 7.37.
	if views[0].Tax.Iof != 660 || views[0].Tax.Ir != 77 || views[0].Net != 100263 {
		t.Fatalf("lot 1: %+v", views[0])
	}
	// Lot 2: no IOF, IR 22.5% of 15.00 = 3.375 -> 3.38.
	if views[1].Tax.Iof != 0 || views[1].Tax.Ir != 338 || views[1].Net != 51162 {
		t.Fatalf("lot 2: %+v", views[1])
	}
	if total.Gain != 2500 || total.Iof != 660 || total.Ir != 415 || total.Net != 151425 {
		t.Fatalf("total %+v", total)
	}

	// LCA bought in December 2026 stays exempt (Lei 15.588/2026, art. 38); one bought in 2027 pays 5%.
	views, _ = LotTaxes(&Box{TaxKind: TaxLca}, lots, gains, now)
	if views[0].Tax.Ir != 50 || views[0].Tax.Iof != 0 || views[1].Tax.Ir != 0 {
		t.Fatalf("LCA: %+v / %+v", views[0].Tax, views[1].Tax)
	}

	amount, free := UnderIof(&Box{TaxKind: TaxIrRegressive}, lots, now)
	if amount != 100000 || free != "2027-03-21" {
		t.Fatalf("under IOF: %d %q", amount, free)
	}

	// Two lots inside the 30 days: the date is when both are free, not the first one.
	two := append(lots, Lot{TransactionId: 3, UnixTime: at3(2027, 2, 25, 9).Unix(), Amount: 20000, Remaining: 20000})
	if amount, free := UnderIof(&Box{TaxKind: TaxIrRegressive}, two, now); amount != 120000 || free != "2027-03-27" {
		t.Fatalf("under IOF, two lots: %d %q", amount, free)
	}
	if amount, free := UnderIof(&Box{TaxKind: TaxExempt}, lots, now); amount != 0 || free != "" {
		t.Fatalf("poupança under IOF: %d %q", amount, free)
	}
}
