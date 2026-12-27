package achievements

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func unix(y int, m time.Month, d int) int64 {
	return time.Date(y, m, d, 12, 0, 0, 0, time.UTC).Unix()
}

// plan is a purchase of 100.00 in 3 installments, the first paid before the app.
func plan(change func(p *PlanFact)) PlanFact {
	p := PlanFact{PlanId: 1, Name: "Sofa", Count: 3, AlreadyPaid: 1, TotalAmount: 10000, Posted: []PostedFact{
		{Number: 2, Amount: 3333, TransactionId: 102, DueUnixTime: unix(2026, 4, 10)},
		{Number: 3, Amount: 3333, TransactionId: 103, DueUnixTime: unix(2026, 5, 10)},
	}}
	if change != nil {
		change(&p)
	}
	return p
}

func paidCard(change func(c *CardFact)) func(p *PlanFact) {
	return func(p *PlanFact) {
		p.Card = &CardFact{Configured: true, Paid: true, PaidAmount: 5000, Amount: 5000, PaidUnixTime: unix(2026, 5, 20)}
		if change != nil {
			change(p.Card)
		}
	}
}

func TestPaidOffPurchase(t *testing.T) {
	tests := []struct {
		name       string
		change     func(p *PlanFact)
		finished   int64 // 0: not a paid-off purchase
		inProgress int
	}{
		{name: "account: last installment posted", finished: unix(2026, 5, 10)},
		{name: "registered already paid", change: func(p *PlanFact) { p.AlreadyPaid, p.Posted = 3, nil }},
		{name: "posted transaction deleted", change: func(p *PlanFact) { p.MissingTransaction = true }},
		{name: "installment left", change: func(p *PlanFact) { p.Posted = p.Posted[:1] }, inProgress: 1},
		{name: "nothing posted yet", change: func(p *PlanFact) { p.Posted = nil }, inProgress: 1},
		{name: "card paid in full", change: paidCard(nil), finished: unix(2026, 5, 20)},
		{name: "card not marked paid", change: paidCard(func(c *CardFact) { c.Paid = false }), inProgress: 1},
		{name: "card paid in part", change: paidCard(func(c *CardFact) { c.PaidAmount = 4999 })},
		{name: "card paid with zero", change: paidCard(func(c *CardFact) { c.PaidAmount, c.Amount = 0, 0 })},
		{name: "card below the informed total", change: paidCard(func(c *CardFact) { c.DeclaredTotal = 5001 })},
		{name: "card with the informed total paid", change: paidCard(func(c *CardFact) { c.DeclaredTotal = 5000 }), finished: unix(2026, 5, 20)},
		{name: "card without closing and due day", change: paidCard(func(c *CardFact) { c.Configured = false })},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Compute(Input{Now: now, Plans: []PlanFact{plan(tt.change)}})

			var finished, freed, total int64
			if len(result.Purchases) == 1 {
				finished = result.Purchases[0].FinishedUnixTime
			}
			if tt.finished != 0 {
				freed, total = 3333, 10000
			}

			if finished != tt.finished || result.FreedPerMonth != freed || result.PaidOffTotal != total {
				t.Errorf("got finished=%d freed=%d total=%d", finished, result.FreedPerMonth, result.PaidOffTotal)
			}
			if len(result.InProgress) != tt.inProgress {
				t.Errorf("got %d in progress, want %d", len(result.InProgress), tt.inProgress)
			}
			// ADR-0018: a purchase never counts as an achievement.
			if result.Count != 0 {
				t.Errorf("got count %d", result.Count)
			}
		})
	}
}

func TestSumsAndOrder(t *testing.T) {
	old := plan(func(p *PlanFact) { p.PlanId = 2; p.Posted[1].DueUnixTime = unix(2025, 6, 1) })
	foreign := plan(func(p *PlanFact) { p.PlanId = 3; p.OtherCurrency = true; p.Posted[1].DueUnixTime = unix(2026, 6, 1) })
	open := func(name string, count int) PlanFact {
		return PlanFact{Name: name, Count: count, AlreadyPaid: 1, TotalAmount: 100}
	}

	result := Compute(Input{Now: now, Plans: []PlanFact{old, open("far", 10), plan(nil), foreign, open("near", 2)}})

	var ids []int64
	for _, p := range result.Purchases {
		ids = append(ids, p.PlanId)
	}

	if !reflect.DeepEqual(ids, []int64{3, 1, 2}) {
		t.Errorf("purchases %v, want newest first", ids)
	}
	if result.FreedPerMonth != 3333 || result.PaidOffTotal != 20000 {
		t.Errorf("freed=%d total=%d", result.FreedPerMonth, result.PaidOffTotal)
	}
	if len(result.InProgress) != 2 || result.InProgress[0].Name != "near" {
		t.Errorf("in progress %+v", result.InProgress)
	}
}

func TestReachedGoal(t *testing.T) {
	add := func(id, amount, at int64) ContributionFact {
		return ContributionFact{Id: id, Amount: amount, CreatedUnixTime: at}
	}

	tests := []struct {
		name     string
		initial  int64
		list     []ContributionFact
		achieved int64 // 0: not reached
	}{
		{name: "reached", list: []ContributionFact{add(2, 600, 20), add(1, 400, 10)}, achieved: 20},
		{name: "reached again after a withdrawal", list: []ContributionFact{add(1, 1000, 10), add(2, -1, 20), add(3, 1, 30), add(4, 50, 40)}, achieved: 30},
		{name: "withdrawn", list: []ContributionFact{add(1, 1000, 10), add(2, -1, 20)}},
		{name: "not enough", initial: 500, list: []ContributionFact{add(1, 499, 10)}},
		{name: "started already reached", initial: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goal := GoalFact{GoalId: 7, Name: "Trip", TargetAmount: 1000, InitialAmount: tt.initial, Saved: tt.initial, Contributions: tt.list}
			for _, c := range tt.list {
				goal.Saved += c.Amount
			}

			result := Compute(Input{Now: now, Goals: []GoalFact{goal}})

			var achieved int64
			if len(result.Goals) == 1 {
				achieved = result.Goals[0].AchievedUnixTime
			}
			if achieved != tt.achieved || result.Count != len(result.Goals) {
				t.Errorf("got achieved=%d count=%d", achieved, result.Count)
			}
		})
	}
}

type fakePlans struct{ entries []*installments.Entry }

func (f fakePlans) ListActivePlans(context.Context, int64) ([]*installments.Plan, error) {
	return []*installments.Plan{{PlanId: 1, Description: "Sofa", Count: 1, TotalAmount: 5000}}, nil
}

func (f fakePlans) PostedEntries(context.Context, int64, int64) ([]*installments.Entry, error) {
	return f.entries, nil
}

type fakeGoals struct{}

func (fakeGoals) ListGoals(context.Context, int64, time.Time) ([]goals.GoalWithProgress, error) {
	return []goals.GoalWithProgress{{Goal: &goals.Goal{GoalId: 7, Name: "Trip", TargetAmount: 1000}, Progress: goals.Progress{Saved: 1000, Reached: true}}}, nil
}

func (fakeGoals) ListContributions(context.Context, int64, int64) ([]goals.ContributionView, error) {
	return []goals.ContributionView{{Contribution: &goals.Contribution{ContributionId: 1, Amount: 1000, CreatedUnixTime: 10}}}, nil
}

type fakeCards struct{ view *cards.StatementView }

func (f fakeCards) StatementHolding(context.Context, int64, int64, time.Time, time.Time) (*cards.StatementView, error) {
	return f.view, nil
}

type fakeLedger struct{ category models.AccountCategory }

func (fakeLedger) Transactions(context.Context, int64, []int64) ([]*models.Transaction, error) {
	return []*models.Transaction{{TransactionId: 101, AccountId: 10, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(unix(2026, 5, 10))}}, nil
}

func (f fakeLedger) Account(context.Context, int64, int64) (*models.Account, error) {
	return &models.Account{AccountId: 10, Currency: "BRL", Category: f.category}, nil
}

func (fakeLedger) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

func TestList(t *testing.T) {
	service := &Service{
		Plans:  fakePlans{entries: []*installments.Entry{{Number: 1, Amount: 5000, TransactionId: 101}}},
		Goals:  fakeGoals{},
		Cards:  fakeCards{view: &cards.StatementView{Status: cards.StatusPaid, PaidAmount: 5000, Amount: 5000, PaidUnixTime: unix(2026, 5, 20)}},
		Ledger: fakeLedger{category: models.ACCOUNT_CATEGORY_CREDIT_CARD},
	}

	result, err := service.List(context.Background(), 1, now)
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{`"count":1`, `"goalId":"7"`, `"achievedUnixTime":10`, `"planId":"1"`, `"lastAmount":5000`,
		`"freedPerMonth":5000`, `"paidOffTotal":5000`, `"inProgress":[]`}
	for _, part := range want {
		if !strings.Contains(string(data), part) {
			t.Errorf("%s not in %s", part, data)
		}
	}
}
