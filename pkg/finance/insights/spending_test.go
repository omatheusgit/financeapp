package insights

import (
	"testing"
	"time"
)

func tipOf(d Daily, kind string) *Insight {
	for _, i := range d.Insights {
		if i.Kind == kind {
			return &i
		}
	}

	return nil
}

func TestSubscriptionUp(t *testing.T) {
	steady := Expected{Name: "Stream", Amount: 5590, PreviousAmount: 4490, LastUnix: ago(5), NewPrice: true}

	cases := []struct {
		name string
		item Expected
		want bool
	}{
		{"new price", steady, true},
		{"old news", Expected{Name: "Stream", Amount: 5590, PreviousAmount: 4490, LastUnix: ago(40), NewPrice: true}, false},
		{"cheaper", Expected{Name: "Stream", Amount: 3000, PreviousAmount: 4490, LastUnix: ago(5), NewPrice: true}, false},
		{"a bill that varies", Expected{Name: "Power", Amount: 5590, PreviousAmount: 4490, LastUnix: ago(5)}, false},
	}

	for _, c := range cases {
		got := Compute(Input{Now: now, RecentTransactions: 1, Recurring: []Expected{c.item}})
		if (got.Tip != nil) != c.want {
			t.Errorf("%s: tip %+v", c.name, got.Tip)
		}
		if got.Mood != MoodGood {
			t.Errorf("%s: a tip must not change the mood, got %s", c.name, got.Mood)
		}
	}
}

func TestLimitPace(t *testing.T) {
	at := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	entry := Expense{Unix: at.Add(-day).Unix(), Amount: 100, CategoryId: 11}
	limit := LimitItem{CategoryId: 1, CategoryName: "Food", Spent: 6000, Limit: 10000, CategoryIds: []int64{1, 11}}
	three := []Expense{entry, entry, entry}

	got := limitPace(Input{Now: at, Limits: []LimitItem{limit}, Expenses: three})
	// 6000 in 15 days is 400 a day: 10000 is reached on day 25 and passed on day 26.
	if got == nil || got.Params["day"] != 26 || got.Params["categoryName"] != "Food" {
		t.Fatalf("pace %+v", got)
	}

	slow := limit
	slow.Spent = 3000
	for name, in := range map[string]Input{
		"slow":         {Now: at, Limits: []LimitItem{slow}, Expenses: three},
		"rent":         {Now: at, Limits: []LimitItem{limit}, Expenses: three, Recurring: []Expected{{CategoryId: 11, Fixed: true}}},
		"few entries":  {Now: at, Limits: []LimitItem{limit}, Expenses: three[:2]},
		"month starts": {Now: at.AddDate(0, 0, -12), Limits: []LimitItem{limit}, Expenses: three},
	} {
		if got := limitPace(in); got != nil {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestWeekdaySpend(t *testing.T) {
	// now is a given day; build 12 weeks where its weekday costs three times the others.
	var expenses []Expense
	for i := 0; i < 84; i++ {
		amount := int64(1000)
		if i%7 == 0 {
			amount = 3000
		}
		expenses = append(expenses, Expense{Unix: ago(i), Amount: amount})
	}

	got := weekdaySpend(Input{Now: now, Expenses: expenses})
	if got == nil || got.Params["weekday"] != int(now.Weekday()) {
		t.Fatalf("weekday %+v", got)
	}

	if got := weekdaySpend(Input{Now: now.Add(day), Expenses: expenses}); got != nil {
		t.Errorf("only on that weekday: %+v", got)
	}

	if got := weekdaySpend(Input{Now: now, Expenses: expenses[:35]}); got != nil {
		t.Errorf("short history: %+v", got)
	}

	one := append([]Expense(nil), expenses...)
	for i := range one {
		one[i].Amount = 1000
	}
	one[0].Amount = 900000
	if got := weekdaySpend(Input{Now: now, Expenses: one}); got != nil {
		t.Errorf("one big purchase: %+v", got)
	}
}

func TestSteadyTipOrder(t *testing.T) {
	got := Compute(Input{Now: now, RecentTransactions: 1,
		Recurring: []Expected{{Name: "Stream", Amount: 5590, PreviousAmount: 4490, LastUnix: ago(5), NewPrice: true}},
		Limits:    []LimitItem{{CategoryId: 1, CategoryName: "Food", Spent: 200, Limit: 100}}})

	if got.Tip == nil || got.Tip.Kind != KindSubscriptionUp || tipOf(got, KindLimitOver) == nil {
		t.Fatalf("tip %+v insights %+v", got.Tip, got.Insights)
	}
}
