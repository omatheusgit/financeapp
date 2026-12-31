package achievements

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/finance/reserve"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// now is June 2026, so the last closed month is May.
var lastClosed = monthOf(now) - 1

// run marks the months that count, given as distances before the last closed month.
func run(ago ...int) map[Month]bool {
	met := map[Month]bool{}
	for _, n := range ago {
		met[lastClosed.add(-n)] = true
	}
	return met
}

func TestStreak(t *testing.T) {
	tests := []struct {
		name                  string
		met                   map[Month]bool
		earned, current, next int
		month                 string
	}{
		{name: "nothing", met: run(), next: 3},
		{name: "short", met: run(0, 1), current: 2, next: 3},
		{name: "first mark", met: run(0, 1, 2), earned: 3, month: "2026-05", current: 3, next: 6},
		{name: "best is kept after a break", met: run(2, 3, 4, 5, 6, 7), earned: 6, month: "2026-03", next: 12},
		{name: "current differs from best", met: run(0, 2, 3, 4), earned: 3, month: "2026-03", current: 1, next: 6},
		{name: "first time the mark was reached", met: run(0, 1, 2, 4, 5, 6), earned: 3, month: "2026-01", current: 3, next: 6},
		{name: "all marks", met: run(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11), earned: 12, month: "2026-05", current: 12},
		{name: "the open month does not count", met: run(-1, 0, 1), current: 2, next: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := streak(KindSaving, tt.met, lastClosed)
			if got.EarnedMark != tt.earned || got.EarnedMonth != tt.month || got.CurrentStreak != tt.current || got.NextMark != tt.next {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func TestWithinLimits(t *testing.T) {
	tests := []struct {
		name         string
		spent, limit []int64
		want         bool
	}{
		{name: "no limit"},
		{name: "nothing spent in limited categories", spent: []int64{0}, limit: []int64{100}},
		{name: "exactly at the limit", spent: []int64{100, 0}, limit: []int64{100, 50}, want: true},
		{name: "one over", spent: []int64{10, 51}, limit: []int64{100, 50}},
	}

	for _, tt := range tests {
		if got := withinLimits(tt.spent, tt.limit); got != tt.want {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}

func TestBillsOnTime(t *testing.T) {
	may := lastClosed
	due := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC).Unix()
	bill := func(change func(d *Due)) Due {
		d := Due{Month: may, DueUnixTime: due, RegisteredUnixTime: unix(2026, 1, 1), Paid: true, PaidAmount: 100, PaidUnixTime: unix(2026, 5, 10)}
		if change != nil {
			change(&d)
		}
		return d
	}
	card := func(owed, paid int64) Due {
		return bill(func(d *Due) { d.Card, d.Owed, d.PaidAmount = true, owed, paid })
	}

	tests := []struct {
		name string
		dues []Due
		want bool
	}{
		{name: "nothing due"},
		{name: "paid on the due day", dues: []Due{bill(nil)}, want: true},
		{name: "paid a day late", dues: []Due{bill(func(d *Due) { d.PaidUnixTime = unix(2026, 5, 11) })}},
		{name: "one unpaid", dues: []Due{bill(nil), bill(func(d *Due) { d.Paid = false })}},
		{name: "bill registered later", dues: []Due{bill(func(d *Due) { d.RegisteredUnixTime = unix(2026, 6, 1) })}},
		{name: "statement covered", dues: []Due{card(500, 500)}, want: true},
		{name: "statement paid in part", dues: []Due{card(500, 499)}},
		{name: "statement with nothing owed is not due", dues: []Due{card(0, 0)}},
		{name: "other month", dues: []Due{bill(func(d *Due) { d.Month = may - 1 })}},
	}

	for _, tt := range tests {
		if got := onTime(tt.dues, may, time.UTC); got != tt.want {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}

func TestReserveMark(t *testing.T) {
	tests := []struct {
		tenths int64
		mark   int
	}{{0, 0}, {9, 0}, {10, 1}, {29, 1}, {30, 3}, {59, 3}, {60, 6}, {119, 6}, {120, 12}, {250, 12}}

	for _, tt := range tests {
		if got := reserveMark(tt.tenths); got != tt.mark {
			t.Errorf("%d tenths: got %d, want %d", tt.tenths, got, tt.mark)
		}
	}
}

type memoryResults struct{ records []*Record }

func (m *memoryResults) ListRecords(context.Context, int64) ([]*Record, error) { return m.records, nil }

func (m *memoryResults) AddRecord(_ context.Context, r *Record) (bool, error) {
	for _, old := range m.records {
		if old.Kind == r.Kind && old.month() == r.month() && old.Mark == r.Mark {
			return false, nil
		}
	}
	m.records = append(m.records, r)
	return true, nil
}

// fakeHistory has transactions from first on; every month earns 100 and spends 60.
type fakeHistory struct {
	first   Month
	saved   int64
	spent   int64
	balance int64
	asked   []Month
}

func (f *fakeHistory) FirstMonth(_ context.Context, _ int64, from, to Month, _ *time.Location) (Month, bool, error) {
	return max(f.first, from), f.first <= to, nil
}

func (f *fakeHistory) Totals(_ context.Context, _ int64, m Month, _ *time.Location) (int64, int64, error) {
	f.asked = append(f.asked, m)
	return 100, 60, nil
}

func (f *fakeHistory) Saved(context.Context, int64, Month, *time.Location) (int64, error) {
	return f.saved, nil
}

func (f *fakeHistory) Status(context.Context, int64, int, int, *time.Location) (*limits.MonthStatus, error) {
	return &limits.MonthStatus{Items: []limits.LimitStatus{{Spent: f.spent, Limit: 100}}}, nil
}

func (f *fakeHistory) Dues(context.Context, int64, []Month, time.Time) ([]Due, error) {
	return nil, nil
}

// Coverage runs the real reserve calculation over one box holding balance.
func (f *fakeHistory) Coverage(ctx context.Context, uid int64, at time.Time) (*reserve.Coverage, error) {
	module := &reserve.Service{Boxes: f, Goals: f, Company: f, Currencies: f,
		Costs: &forecast.Service{Accounts: f, History: f}}

	return module.Coverage(ctx, uid, at)
}

func (f *fakeHistory) ListBoxes(context.Context, int64, time.Time) ([]savings.BoxView, error) {
	return []savings.BoxView{{Box: &savings.Box{AccountId: 1, AssetClass: savings.ClassReserve}, Currency: "BRL", Balance: f.balance}}, nil
}

func (f *fakeHistory) ListGoals(context.Context, int64, time.Time) ([]goals.GoalWithProgress, error) {
	return nil, nil
}

func (f *fakeHistory) AccountIds(context.Context, int64) ([]int64, error) { return nil, nil }

func (f *fakeHistory) ListAccounts(context.Context, int64) ([]*models.Account, error) {
	return nil, nil
}

func (f *fakeHistory) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

// MonthTotals is what the reserve cost reads: nothing before the first transaction.
func (f *fakeHistory) MonthTotals(_ context.Context, _ int64, year, month int, _ string, _ *time.Location) (forecast.MonthTotals, error) {
	if Month(year*12+month-1) < f.first {
		return forecast.MonthTotals{}, nil
	}

	return forecast.MonthTotals{Income: 100, Expense: 60}, nil
}

func TestHistory(t *testing.T) {
	fake := &fakeHistory{first: lastClosed - 3, saved: 1, spent: 50, balance: 190}
	store := &memoryResults{}
	history := &History{Results: store, Money: fake, Limits: fake, Dues: fake, Reserve: fake}

	evaluate := func(at time.Time) *Result {
		result := Compute(Input{Now: at})
		if err := history.apply(context.Background(), 1, at, &result); err != nil {
			t.Fatal(err)
		}
		return &result
	}

	result := evaluate(now)
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	for _, part := range []string{
		`"count":4`, // saving, inBlack, withinLimits and reserve
		`{"kind":"saving","marks":[3,6,12],"earnedMark":3,"bestStreak":4,"earnedMonth":"2026-04","currentStreak":4,"nextMark":6}`,
		`{"kind":"billsOnTime","marks":[1,3,6],"earnedMark":0,"bestStreak":0,"earnedMonth":"","currentStreak":0,"nextMark":1}`,
		`"reserve":{"available":true,"months":31,"earnedMark":3,"earnedMonth":"2026-06","nextMark":6,"greenMonths":6,"fullMonths":12}`,
	} {
		if !strings.Contains(string(data), part) {
			t.Errorf("%s not in %s", part, data)
		}
	}
	if result.stored != 9 { // 4 months of limits and bills, 1 reserve mark
		t.Errorf("stored %d", result.stored)
	}

	// Later edits: the stored limit results stay, saving follows the transactions, the mark stays.
	fake.spent, fake.saved, fake.balance = 500, 0, 0
	result = evaluate(now)
	if result.stored != 0 || result.Streaks[2].CurrentStreak != 4 || result.Streaks[0].EarnedMark != 0 ||
		result.Reserve.Months != 0 || result.Reserve.EarnedMark != 3 || result.Count != 3 {
		t.Errorf("got %+v", result)
	}

	// The next month breaks the current streak but not the best one.
	result = evaluate(now.AddDate(0, 1, 0))
	if result.stored != 2 || result.Streaks[2].CurrentStreak != 0 || result.Streaks[2].EarnedMark != 3 {
		t.Errorf("got %+v", result.Streaks[2])
	}
}

func TestProvisionalMonth(t *testing.T) {
	brt := time.FixedZone("BRT", -3*60*60)
	at := func(day, hour int) time.Time { return time.Date(2026, 6, day, hour, 59, 0, 0, brt) }
	fake := &fakeHistory{first: lastClosed, spent: 500}
	store := &memoryResults{}
	history := &History{Results: store, Money: fake, Limits: fake, Dues: fake, Reserve: fake}

	// May is read live until the end of June 10th, then stored and frozen.
	steps := []struct {
		name            string
		now             time.Time
		spent           int64
		current, stored int
	}{
		{name: "over the limit on the 1st", now: at(1, 0), spent: 500},
		{name: "corrected on the 10th", now: at(10, 23), spent: 50, current: 1},
		{name: "stored on the 11th", now: at(11, 0), spent: 50, current: 1, stored: 2},
		{name: "a later edit changes nothing", now: at(12, 0), spent: 500, current: 1},
	}

	for _, step := range steps {
		fake.spent = step.spent
		result := Compute(Input{Now: step.now})
		if err := history.apply(context.Background(), 1, step.now, &result); err != nil {
			t.Fatal(err)
		}
		if got := result.Streaks[2].CurrentStreak; got != step.current || result.stored != step.stored {
			t.Errorf("%s: streak %d, stored %d", step.name, got, result.stored)
		}
	}
}

func TestHistoryBounds(t *testing.T) {
	tests := []struct {
		name      string
		first     Month
		months    int
		available bool
	}{
		{name: "no transaction before the current month", first: lastClosed + 1},
		{name: "two closed months are too few for the reserve", first: lastClosed - 1, months: 2},
		{name: "bounded", first: lastClosed - 100, months: historyMonths, available: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeHistory{first: tt.first}
			history := &History{Results: &memoryResults{}, Money: fake, Limits: fake, Dues: fake, Reserve: fake}
			result := Compute(Input{Now: now})

			if err := history.apply(context.Background(), 1, now, &result); err != nil {
				t.Fatal(err)
			}
			if len(fake.asked) != tt.months || result.Reserve.Available != tt.available {
				t.Errorf("asked %d months, available %v", len(fake.asked), result.Reserve.Available)
			}
		})
	}
}
