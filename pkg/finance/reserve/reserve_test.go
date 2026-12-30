package reserve

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

type fake struct {
	boxes   []savings.BoxView
	goals   []goals.GoalWithProgress
	company []int64
	cost    forecast.ExpenseAverage
	err     error
}

func (f *fake) ListBoxes(context.Context, int64, time.Time) ([]savings.BoxView, error) {
	return f.boxes, f.err
}

func (f *fake) ListGoals(context.Context, int64, time.Time) ([]goals.GoalWithProgress, error) {
	return f.goals, nil
}

func (f *fake) AccountIds(context.Context, int64) ([]int64, error) { return f.company, nil }

func (f *fake) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

func (f *fake) ExpenseAverage(context.Context, int64, time.Time, *time.Location) (forecast.ExpenseAverage, error) {
	return f.cost, nil
}

func (f *fake) service() *Service {
	return &Service{Boxes: f, Goals: f, Company: f, Currencies: f, Costs: f}
}

// box is a reserve box in BRL; w is its withdrawal estimate.
func box(id int64, rule string, w savings.Withdrawal) savings.BoxView {
	return savings.BoxView{Box: &savings.Box{AccountId: id, AssetClass: savings.ClassReserve, RedeemRule: rule},
		Currency: "BRL", Balance: 100000, Withdrawal: w}
}

func TestBoxValue(t *testing.T) {
	net := savings.Withdrawal{Net: 99000, Available: 99000}
	with := func(rule string, w savings.Withdrawal) savings.Withdrawal {
		w.Rule = rule
		return w
	}

	tests := []struct {
		name string
		box  savings.BoxView
		want int64
	}{
		{name: "daily is net of taxes", box: box(1, savings.RedeemDaily, with(savings.RedeemDaily, net)), want: 99000},
		{name: "unknown rule counts, though nothing is stated as available", box: box(1, savings.RedeemUnknown,
			savings.Withdrawal{Rule: savings.RedeemUnknown, Net: 99000}), want: 99000},
		{name: "poupança leaves the yield not credited yet out", box: box(1, savings.RedeemUnknown,
			savings.Withdrawal{Rule: savings.RuleSavings, Net: 100500, Uncredited: 300}), want: 100200},
		{name: "grace counts only what is available", box: box(1, savings.RedeemGrace,
			savings.Withdrawal{Rule: savings.RedeemGrace, Net: 99000, Available: 40000, Locked: 59000}), want: 40000},
		{name: "maturity ahead counts nothing", box: box(1, savings.RedeemMaturity,
			savings.Withdrawal{Rule: savings.RedeemMaturity, Net: 99000, Locked: 99000}), want: 0},
		{name: "no estimate: recorded balance", box: box(1, savings.RedeemDaily, savings.Withdrawal{}), want: 100000},
		{name: "no estimate and held by grace", box: box(1, savings.RedeemGrace, savings.Withdrawal{}), want: 0},
		{name: "no estimate and held by maturity", box: box(1, savings.RedeemMaturity, savings.Withdrawal{}), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := withdrawable(tt.box); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestTotal(t *testing.T) {
	plain := func(id int64, change func(*savings.BoxView)) savings.BoxView {
		b := box(id, savings.RedeemDaily, savings.Withdrawal{})
		b.Balance = id * 100
		if change != nil {
			change(&b)
		}
		return b
	}
	goal := []goals.GoalWithProgress{{Goal: &goals.Goal{GoalId: 9, AccountId: 4}}}

	tests := []struct {
		name      string
		box       savings.BoxView
		want      int64
		estimated bool
	}{
		{name: "reserve box", box: plain(1, nil), want: 100},
		{name: "other asset class", box: plain(2, func(b *savings.BoxView) { b.AssetClass = savings.ClassFixedIncome })},
		{name: "linked by the box to a goal", box: plain(3, func(b *savings.BoxView) { b.GoalId = 9 })},
		{name: "account of a goal", box: plain(4, nil)},
		{name: "another currency", box: plain(5, func(b *savings.BoxView) { b.Currency = "USD" })},
		{name: "company", box: plain(6, nil)},
		{name: "goal that no longer exists", box: plain(7, func(b *savings.BoxView) { b.GoalId = 8 }), want: 700},
		{name: "estimated yield", box: plain(1, func(b *savings.BoxView) {
			b.PendingYield = 10
			b.Withdrawal = savings.Withdrawal{Rule: savings.RedeemDaily, Net: 110}
		}), want: 110, estimated: true},
		{name: "estimated taxes", box: plain(1, func(b *savings.BoxView) {
			b.Withdrawal = savings.Withdrawal{Rule: savings.RedeemDaily, Net: 90, Ir: 10}
		}), want: 90, estimated: true},
		{name: "negative balance", box: plain(1, func(b *savings.BoxView) { b.Balance = -500 })},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, estimated := total([]savings.BoxView{tt.box}, goal, []int64{6}, "BRL")
			if got != tt.want || estimated != tt.estimated {
				t.Errorf("got %d %v, want %d %v", got, estimated, tt.want, tt.estimated)
			}
		})
	}
}

func TestCoverage(t *testing.T) {
	boxes := []savings.BoxView{box(1, savings.RedeemDaily, savings.Withdrawal{})}
	boxes[0].Balance = 599999

	tests := []struct {
		name  string
		boxes []savings.BoxView
		cost  forecast.ExpenseAverage
		json  string
	}{
		{name: "rounded down", boxes: boxes, cost: forecast.ExpenseAverage{Amount: 200000, Confirmed: true},
			json: `{"total":599999,"monthlyCost":200000,"months":2.9,"confirmed":true,"estimated":false}`},
		{name: "a new user still sees months", boxes: boxes, cost: forecast.ExpenseAverage{Amount: 100000},
			json: `{"total":599999,"monthlyCost":100000,"months":5.9,"confirmed":false,"estimated":false}`},
		{name: "no spending yet", boxes: boxes,
			json: `{"total":599999,"monthlyCost":0,"months":0.0,"confirmed":false,"estimated":false}`},
		{name: "no boxes", cost: forecast.ExpenseAverage{Amount: 100000, Confirmed: true},
			json: `{"total":0,"monthlyCost":100000,"months":0.0,"confirmed":true,"estimated":false}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{boxes: tt.boxes, cost: tt.cost}
			got, err := f.service().Coverage(context.Background(), 1, now)
			if err != nil {
				t.Fatal(err)
			}

			data, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.json {
				t.Errorf("got %s", data)
			}
		})
	}

	failing := &fake{err: errors.New("storage")}
	if _, err := failing.service().Coverage(context.Background(), 1, now); err == nil {
		t.Error("expected the error of the boxes")
	}
}
