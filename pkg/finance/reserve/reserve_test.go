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
			json: `{"total":599999,"monthlyCost":200000,"months":2.9,"confirmed":true,"estimated":false,"suggestedCost":200000,"ownerCost":false,"greenMonths":6,"fullMonths":12}`},
		{name: "a new user still sees months", boxes: boxes, cost: forecast.ExpenseAverage{Amount: 100000},
			json: `{"total":599999,"monthlyCost":100000,"months":5.9,"confirmed":false,"estimated":false,"suggestedCost":100000,"ownerCost":false,"greenMonths":6,"fullMonths":12}`},
		{name: "no spending yet", boxes: boxes,
			json: `{"total":599999,"monthlyCost":0,"months":0.0,"confirmed":false,"estimated":false,"suggestedCost":0,"ownerCost":false,"greenMonths":6,"fullMonths":12}`},
		{name: "no boxes", cost: forecast.ExpenseAverage{Amount: 100000, Confirmed: true},
			json: `{"total":0,"monthlyCost":100000,"months":0.0,"confirmed":true,"estimated":false,"suggestedCost":100000,"ownerCost":false,"greenMonths":6,"fullMonths":12}`},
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

type memorySettings struct{ saved Settings }

func (m *memorySettings) Settings(context.Context, int64) (Settings, error) { return m.saved, nil }

func (m *memorySettings) SaveSettings(_ context.Context, _ int64, s Settings) error {
	m.saved = s
	return nil
}

func TestCoverageWithOwnerSettings(t *testing.T) {
	boxes := []savings.BoxView{box(1, savings.RedeemDaily, savings.Withdrawal{})}
	boxes[0].Balance = 600000

	tests := []struct {
		name     string
		settings Settings
		cost     forecast.ExpenseAverage
		want     Coverage
	}{
		{name: "the confirmed cost of the owner counts", settings: Settings{MonthlyCost: 100000, GreenMonths: 3, FullMonths: 9},
			cost: forecast.ExpenseAverage{Amount: 200000},
			want: Coverage{Total: 600000, MonthlyCost: 100000, Months: 60, Confirmed: true, SuggestedCost: 200000, OwnerCost: true, GreenMonths: 3, FullMonths: 9}},
		{name: "not set uses the average", settings: Settings{GreenMonths: 6, FullMonths: 12},
			cost: forecast.ExpenseAverage{Amount: 200000},
			want: Coverage{Total: 600000, MonthlyCost: 200000, Months: 30, SuggestedCost: 200000, GreenMonths: 6, FullMonths: 12}},
		{name: "owner cost without any spending", settings: Settings{MonthlyCost: 300000, GreenMonths: 6, FullMonths: 12},
			want: Coverage{Total: 600000, MonthlyCost: 300000, Months: 20, Confirmed: true, OwnerCost: true, GreenMonths: 6, FullMonths: 12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{boxes: boxes, cost: tt.cost}
			service := f.service()
			service.Settings = &memorySettings{saved: tt.settings}

			got, err := service.Coverage(context.Background(), 1, now)
			if err != nil {
				t.Fatal(err)
			}
			if *got != tt.want {
				t.Errorf("got %+v", *got)
			}
		})
	}
}

func TestSettingsValidate(t *testing.T) {
	tests := []struct {
		name     string
		settings Settings
		valid    bool
	}{
		{name: "defaults", settings: defaultSettings(), valid: true},
		{name: "bounds", settings: Settings{MonthlyCost: MaxMonthlyCost, GreenMonths: 1, FullMonths: 60}, valid: true},
		{name: "same step", settings: Settings{GreenMonths: 12, FullMonths: 12}, valid: true},
		{name: "negative cost", settings: Settings{MonthlyCost: -1, GreenMonths: 6, FullMonths: 12}},
		{name: "cost too big", settings: Settings{MonthlyCost: MaxMonthlyCost + 1, GreenMonths: 6, FullMonths: 12}},
		{name: "green zero", settings: Settings{FullMonths: 12}},
		{name: "full over 60", settings: Settings{GreenMonths: 6, FullMonths: 61}},
		{name: "green after full", settings: Settings{GreenMonths: 13, FullMonths: 12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.settings.Validate() == nil; got != tt.valid {
				t.Errorf("valid = %v", got)
			}
		})
	}
}
