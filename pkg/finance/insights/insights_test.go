package insights

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
)

var (
	brt = time.FixedZone("BRT", -3*3600)
	now = time.Date(2026, 12, 21, 10, 0, 0, 0, brt)
)

func ago(days int) int64 { return now.Add(-time.Duration(days) * day).Unix() }

func goal(id int64, name string, createdDaysAgo int, p goals.Progress) goals.GoalWithProgress {
	return goals.GoalWithProgress{
		Goal:     &goals.Goal{GoalId: id, Name: name, Status: goals.StatusActive, CreatedUnixTime: ago(createdDaysAgo)},
		Progress: p,
	}
}

func kinds(d Daily) []string {
	out := []string{}
	for _, i := range d.Insights {
		out = append(out, i.Kind)
	}
	return out
}

func TestCompute(t *testing.T) {
	cases := []struct {
		name  string
		in    Input
		kinds []string
		mood  string
	}{
		{"no data", Input{Now: now}, []string{}, MoodNeutral},
		{"data and nothing to say", Input{Now: now, RecentTransactions: 4, Limits: []LimitItem{{1, "Food", 5000, 100000, nil}}}, []string{}, MoodGood},
		{"goal without deposits for 30 days", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 60, goals.Progress{})},
			LastContribution: map[int64]int64{1: ago(30)}}, []string{KindGoalNoDeposits}, MoodNeutral},
		{"29 days is not enough", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 60, goals.Progress{})},
			LastContribution: map[int64]int64{1: ago(29)}}, []string{KindGoalsStale}, MoodGood},
		{"never deposited uses creation date", Input{Now: now, RecentTransactions: 1,
			Goals: []goals.GoalWithProgress{goal(1, "Trip", 45, goals.Progress{})}}, []string{KindGoalNoDeposits}, MoodNeutral},
		{"young goal is left alone", Input{Now: now, RecentTransactions: 1,
			Goals: []goals.GoalWithProgress{goal(1, "Trip", 10, goals.Progress{})}}, []string{KindGoalsStale}, MoodGood},
		{"recent deposit silences stale", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 90, goals.Progress{}), goal(2, "Car", 90, goals.Progress{})},
			LastContribution: map[int64]int64{1: ago(40), 2: ago(2)}}, []string{KindGoalNoDeposits}, MoodNeutral},
		{"stale is aggregated, not duplicated", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{}), goal(2, "Car", 20, goals.Progress{})},
			LastContribution: map[int64]int64{1: ago(9), 2: ago(12)}}, []string{KindGoalsStale}, MoodGood},
		{"off track", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{HasTargetDate: true, OnTrack: false, MonthlyNeeded: 50000})},
			LastContribution: map[int64]int64{1: ago(1)}}, []string{KindGoalOffTrack}, MoodNeutral},
		{"on track", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{HasTargetDate: true, OnTrack: true})},
			LastContribution: map[int64]int64{1: ago(1)}}, []string{}, MoodGood},
		{"overdue wins and is not also off track", Input{Now: now, RecentTransactions: 1,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{HasTargetDate: true, Overdue: true})},
			LastContribution: map[int64]int64{1: ago(1)}}, []string{KindGoalOverdue}, MoodWorried},
		{"reached is positive", Input{Now: now, RecentTransactions: 1,
			Goals: []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{Reached: true})}}, []string{KindGoalReached}, MoodGreat},
		{"reached with a warning is not great", Input{Now: now, RecentTransactions: 1,
			Goals:  []goals.GoalWithProgress{goal(1, "Trip", 20, goals.Progress{Reached: true})},
			Limits: []LimitItem{{1, "Food", 85, 100, nil}}}, []string{KindLimitNear, KindGoalReached}, MoodNeutral},
		{"done goal is ignored", Input{Now: now, RecentTransactions: 1, Goals: []goals.GoalWithProgress{{
			Goal:     &goals.Goal{GoalId: 1, Name: "Old", Status: goals.StatusDone, CreatedUnixTime: ago(90)},
			Progress: goals.Progress{Reached: true}}}}, []string{}, MoodGood},
		{"limit exactly at 80%", Input{Now: now, RecentTransactions: 1, Limits: []LimitItem{{1, "Food", 80, 100, nil}}}, []string{KindLimitNear}, MoodNeutral},
		{"limit just below 80%", Input{Now: now, RecentTransactions: 1, Limits: []LimitItem{{1, "Food", 799, 1000, nil}}}, []string{}, MoodGood},
		{"limit exactly at 100% is still near", Input{Now: now, RecentTransactions: 1, Limits: []LimitItem{{1, "Food", 100, 100, nil}}}, []string{KindLimitNear}, MoodNeutral},
		{"limit one centavo over", Input{Now: now, RecentTransactions: 1, Limits: []LimitItem{{1, "Food", 10001, 10000, nil}}}, []string{KindLimitOver}, MoodNeutral},
		{"two limits over", Input{Now: now, RecentTransactions: 1, Limits: []LimitItem{{1, "Food", 101, 100, nil}, {2, "Home", 101, 100, nil}}}, []string{KindLimitOver, KindLimitOver}, MoodWorried},
		{"the money does not cover the month", Input{Now: now, RecentTransactions: 1, SafeNegative: true}, []string{}, MoodWorried},
		{"a late payment", Input{Now: now, RecentTransactions: 1, OverdueBills: 1}, []string{}, MoodWorried},
		{"no entries lately", Input{Now: now, TotalTransactions: 50}, []string{KindNoEntriesDays}, MoodGood},
		{"never had entries is not reported", Input{Now: now, Goals: []goals.GoalWithProgress{goal(1, "Trip", 3, goals.Progress{})}}, []string{}, MoodGood},
		{"yield box unchecked for 30 days", Input{Now: now, RecentTransactions: 1,
			Savings: []SavingsItem{{AccountId: 5, Name: "Reserva", Yields: true, HasMoney: true, LastCheckUnix: ago(30), CreatedUnix: ago(90)}}}, []string{KindSavingsCheckStale}, MoodGood},
		{"29 days is fine", Input{Now: now, RecentTransactions: 1,
			Savings: []SavingsItem{{AccountId: 5, Name: "Reserva", Yields: true, HasMoney: true, LastCheckUnix: ago(29), CreatedUnix: ago(90)}}}, []string{}, MoodGood},
		{"never checked counts from the creation", Input{Now: now, RecentTransactions: 1,
			Savings: []SavingsItem{{AccountId: 5, Name: "Reserva", Yields: true, HasMoney: true, CreatedUnix: ago(45)}}}, []string{KindSavingsCheckStale}, MoodGood},
		{"empty or non-yield boxes are left alone", Input{Now: now, RecentTransactions: 1, Savings: []SavingsItem{
			{AccountId: 5, Name: "Empty", Yields: true, HasMoney: false, CreatedUnix: ago(90)},
			{AccountId: 6, Name: "Cash", Yields: false, HasMoney: true, CreatedUnix: ago(90)}}}, []string{}, MoodGood},
		{"IOF ends in 3 days", Input{Now: now, RecentTransactions: 1,
			Savings: []SavingsItem{{AccountId: 5, Name: "Reserva", UnderIof: 100000, IofFreeDate: "2026-12-24"}}}, []string{KindSavingsIofSoon}, MoodGood},
		{"IOF ends in 8 days or today is not reported", Input{Now: now, RecentTransactions: 1, Savings: []SavingsItem{
			{AccountId: 5, Name: "Far", UnderIof: 100000, IofFreeDate: "2026-12-29"},
			{AccountId: 6, Name: "Today", UnderIof: 100000, IofFreeDate: "2026-12-21"}}}, []string{}, MoodGood},
		{"limit over comes first, cut to three", Input{Now: now, TotalTransactions: 9,
			Goals:            []goals.GoalWithProgress{goal(1, "Trip", 90, goals.Progress{}), goal(2, "Car", 20, goals.Progress{HasTargetDate: true})},
			LastContribution: map[int64]int64{1: ago(50), 2: ago(1)},
			Limits:           []LimitItem{{1, "Food", 90, 100, nil}, {2, "Fun", 130, 100, nil}}},
			[]string{KindLimitOver, KindLimitNear, KindGoalOffTrack}, MoodNeutral},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Compute(tc.in)
			if !reflect.DeepEqual(kinds(got), tc.kinds) {
				t.Errorf("kinds = %v, want %v", kinds(got), tc.kinds)
			}
			if got.Mood != tc.mood {
				t.Errorf("mood = %s, want %s", got.Mood, tc.mood)
			}
		})
	}
}

func TestComputeParams(t *testing.T) {
	got := Compute(Input{Now: now, RecentTransactions: 1,
		Goals:            []goals.GoalWithProgress{goal(7, "Trip", 90, goals.Progress{})},
		LastContribution: map[int64]int64{7: ago(35)},
		Limits:           []LimitItem{{3, "Food", 1234, 1000, nil}}})

	want := []Insight{
		{Id: "limit_over:3", Kind: KindLimitOver, Severity: SeverityWarning, Params: map[string]any{"categoryName": "Food", "percent": 123}},
		{Id: "goal_no_deposits:7", Kind: KindGoalNoDeposits, Severity: SeverityWarning, Params: map[string]any{"goalId": "7", "goalName": "Trip", "days": 35}},
	}
	for i := range got.Insights {
		got.Insights[i].priority = 0
	}
	if !reflect.DeepEqual(got.Insights, want) {
		t.Errorf("insights = %+v, want %+v", got.Insights, want)
	}
}

func TestSavingsParams(t *testing.T) {
	got := Compute(Input{Now: now, RecentTransactions: 1, Savings: []SavingsItem{
		{AccountId: 5, Name: "Far", UnderIof: 100, IofFreeDate: "2026-12-27", Yields: true, HasMoney: true, LastCheckUnix: ago(31)},
		{AccountId: 6, Name: "Near", UnderIof: 90000, IofFreeDate: "2026-12-23"},
		{AccountId: 7, Name: "Older", Yields: true, HasMoney: true, LastCheckUnix: ago(50)},
	}})

	if len(got.Insights) != 2 {
		t.Fatalf("insights %+v", got.Insights)
	}
	// One tip per rule: the soonest IOF end (box 6, 2 days, not box 5 at 6 days) and the longest
	// unchecked box (7, 50 days, not box 5 at 31).
	first, second := got.Insights[0], got.Insights[1]
	if first.Id != "savings_iof_soon:6" || first.Params["days"] != 2 || first.Params["amount"] != int64(90000) || first.Params["boxName"] != "Near" {
		t.Errorf("iof tip %+v", first)
	}
	if second.Id != "savings_check_stale:7" || second.Params["days"] != 50 {
		t.Errorf("stale tip %+v", second)
	}
}

type fakeGoals struct {
	list []goals.GoalWithProgress
	last map[int64]int64
	err  error
}

func (f fakeGoals) ListGoals(context.Context, int64, time.Time) ([]goals.GoalWithProgress, error) {
	return f.list, f.err
}
func (f fakeGoals) LastContributionTimes(context.Context, int64) (map[int64]int64, error) {
	return f.last, nil
}

type fakeLimits struct{ items []LimitItem }

func (f fakeLimits) MonthItems(_ context.Context, _ int64, year, month int, _ *time.Location) ([]LimitItem, error) {
	if year != 2026 || month != 12 {
		return nil, errors.New("wrong month")
	}
	return f.items, nil
}

type fakeTx struct{ recent, total int64 }

func (f fakeTx) Count(_ context.Context, _ int64, minUnix, _ int64) (int64, error) {
	if minUnix > 0 {
		return f.recent, nil
	}
	return f.total, nil
}

type fakeMembers int64

func (f fakeMembers) RegisteredAt(context.Context, int64) (int64, error) { return int64(f), nil }

func TestServiceDaily(t *testing.T) {
	s := &Service{
		Goals:        fakeGoals{},
		Limits:       fakeLimits{items: []LimitItem{{1, "Food", 120, 100, nil}}},
		Transactions: fakeTx{total: 5},
	}

	got, err := s.Daily(context.Background(), 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Mood != MoodNeutral || !reflect.DeepEqual(kinds(*got), []string{KindLimitOver, KindNoEntriesDays}) {
		t.Errorf("got mood %s kinds %v", got.Mood, kinds(*got))
	}

	// Registered yesterday: nothing was forgotten yet.
	s.Members = fakeMembers(now.AddDate(0, 0, -1).Unix())
	got, err = s.Daily(context.Background(), 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Missing != nil || !reflect.DeepEqual(kinds(*got), []string{KindLimitOver}) {
		t.Errorf("new user: missing %+v kinds %v", got.Missing, kinds(*got))
	}

	s.Goals = fakeGoals{err: errors.New("boom")}
	if _, err := s.Daily(context.Background(), 1, now); err == nil {
		t.Error("expected the goals error")
	}
}

func TestTipAndMissing(t *testing.T) {
	now := time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC)
	ago := func(days int) int64 { return now.AddDate(0, 0, -days).Unix() }

	got := Compute(Input{Now: now, TotalTransactions: 5, Limits: []LimitItem{{1, "Food", 101, 100, nil}}})
	if got.Tip != nil {
		t.Errorf("tip = %+v, want none: limits and missing entries are said elsewhere", got.Tip)
	}
	if got.Missing == nil || got.Missing.Kind != MissingNoEntries {
		t.Errorf("missing = %+v, want no entries", got.Missing)
	}
	if got.Reason == nil || got.Reason.Kind != ReasonLimitsOver || got.Reason.Count != 1 {
		t.Errorf("reason = %+v", got.Reason)
	}

	got = Compute(Input{Now: now, RecentTransactions: 1, Expected: []Expected{
		{Name: "Soon", NextUnix: ago(1)}, {Name: "Gym", NextUnix: ago(3)}, {Name: "Gone", NextUnix: ago(80)},
	}})
	if got.Missing == nil || got.Missing.Name != "Gym" || got.Missing.Day != 20 {
		t.Errorf("missing = %+v, want Gym on day 20", got.Missing)
	}
}
