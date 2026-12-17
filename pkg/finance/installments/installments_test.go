package installments

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSplit(t *testing.T) {
	cases := []struct {
		name  string
		total int64
		count int
		want  []int64
	}{
		{"100.00 in 3", 10000, 3, []int64{3334, 3333, 3333}},
		{"exact", 9000, 3, []int64{3000, 3000, 3000}},
		{"single", 12345, 1, []int64{12345}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Split(tc.total, tc.count)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("part %d = %d, want %d", i+1, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestSplitFridge(t *testing.T) {
	parts, err := Split(359900, 18)
	if err != nil {
		t.Fatal(err)
	}

	var sum int64
	for i, p := range parts {
		want := int64(19994)
		if i < 8 {
			want = 19995
		}
		if p != want {
			t.Fatalf("installment %d = %d, want %d", i+1, p, want)
		}
		sum += p
	}

	if sum != 359900 {
		t.Fatalf("sum = %d, want 359900", sum)
	}
}

func TestSplitInvalid(t *testing.T) {
	for _, tc := range []struct {
		total int64
		count int
	}{{0, 3}, {-1, 3}, {100, 0}, {100, 361}} {
		if _, err := Split(tc.total, tc.count); !errors.Is(err, ErrInvalidSplit) {
			t.Fatalf("Split(%d, %d) err = %v, want ErrInvalidSplit", tc.total, tc.count, err)
		}
	}
}

func fridgePlan() *Plan {
	return &Plan{
		PlanId:       1,
		Uid:          42,
		Description:  "Geladeira",
		TotalAmount:  359900,
		Count:        18,
		AlreadyPaid:  10,
		AccountId:    7,
		CategoryId:   9,
		NextDueYear:  2026,
		NextDueMonth: 12,
		DueDay:       10,
	}
}

func TestDueDateClampsShortMonths(t *testing.T) {
	p := &Plan{AlreadyPaid: 0, NextDueYear: 2027, NextDueMonth: 1, DueDay: 31}

	if d := p.DueDate(2); d.Month() != time.February || d.Day() != 28 {
		t.Fatalf("installment 2 due %v, want 2027-02-28", d)
	}
	if d := p.DueDate(3); d.Month() != time.March || d.Day() != 31 {
		t.Fatalf("installment 3 due %v, want 2027-03-31", d)
	}
}

func TestProgressFridge(t *testing.T) {
	p := fridgePlan()

	before, err := ComputeProgress(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if before.Paid != 10 || before.NextNumber != 11 || before.NextAmount != 19994 {
		t.Fatalf("before = %+v", before)
	}
	if before.PaidAmount != 8*19995+2*19994 {
		t.Fatalf("paid amount before = %d", before.PaidAmount)
	}

	after, err := ComputeProgress(p, []int{11})
	if err != nil {
		t.Fatal(err)
	}
	if after.Paid != 11 || after.PaidAmount != 219942 || after.Remaining != 139958 || after.Percent != 61.1 {
		t.Fatalf("after = %+v", after)
	}
	if after.NextNumber != 12 {
		t.Fatalf("next = %d, want 12", after.NextNumber)
	}
}

// fakeStore mimics the unique key (plan_id, number).
type fakeStore struct {
	plans   []*Plan
	entries map[[2]int64]*Entry
}

func newFakeStore(plans ...*Plan) *fakeStore {
	return &fakeStore{plans: plans, entries: map[[2]int64]*Entry{}}
}

func (s *fakeStore) ListActivePlans(_ context.Context, uid int64) ([]*Plan, error) {
	var out []*Plan
	for _, p := range s.plans {
		if uid == 0 || p.Uid == uid {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *fakeStore) CreatedNumbers(_ context.Context, p *Plan) ([]int, error) {
	var out []int
	for k := range s.entries {
		if k[0] == p.PlanId {
			out = append(out, int(k[1]))
		}
	}
	return out, nil
}

func (s *fakeStore) ClaimEntry(_ context.Context, e *Entry) (bool, error) {
	k := [2]int64{e.PlanId, int64(e.Number)}
	if _, ok := s.entries[k]; ok {
		return false, nil
	}
	s.entries[k] = e
	return true, nil
}

func (s *fakeStore) LinkTransaction(_ context.Context, e *Entry, id int64) error {
	e.TransactionId = id
	return nil
}

func (s *fakeStore) ReleaseEntry(_ context.Context, e *Entry) error {
	delete(s.entries, [2]int64{e.PlanId, int64(e.Number)})
	return nil
}

type fakeCreator struct {
	calls   []int
	amounts []int64
	fail    bool
}

func (f *fakeCreator) CreateInstallmentExpense(_ context.Context, _ *Plan, n int, amount int64, _ time.Time) (int64, error) {
	if f.fail {
		return 0, errors.New("ledger down")
	}
	f.calls = append(f.calls, n)
	f.amounts = append(f.amounts, amount)
	return int64(1000 + n), nil
}

func TestGenerateCreatesOnlyNextAndIsIdempotent(t *testing.T) {
	store := newFakeStore(fridgePlan())
	creator := &fakeCreator{}
	g := &Generator{Store: store, Creator: creator}
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)

	first, err := g.GenerateDue(context.Background(), 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Created != 1 || len(creator.calls) != 1 || creator.calls[0] != 11 || creator.amounts[0] != 19994 {
		t.Fatalf("first run = %+v, calls %v amounts %v", first, creator.calls, creator.amounts)
	}

	second, err := g.GenerateDue(context.Background(), 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if second.Created != 0 || len(creator.calls) != 1 {
		t.Fatalf("second run created %d, calls %v", second.Created, creator.calls)
	}
}

func TestGenerateNothingBeforeDueDate(t *testing.T) {
	store := newFakeStore(fridgePlan())
	creator := &fakeCreator{}
	g := &Generator{Store: store, Creator: creator}

	res, err := g.GenerateDue(context.Background(), 0, time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 0 || len(creator.calls) != 0 {
		t.Fatalf("created %d before the due date", res.Created)
	}
}

func TestGenerateReleasesEntryWhenLedgerFails(t *testing.T) {
	store := newFakeStore(fridgePlan())
	g := &Generator{Store: store, Creator: &fakeCreator{fail: true}}
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)

	res, err := g.GenerateDue(context.Background(), 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed != 1 || len(store.entries) != 0 {
		t.Fatalf("result %+v, entries left %d", res, len(store.entries))
	}
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "plan 1 installment 11/18") {
		t.Fatalf("errors %v, want one error naming plan 1 installment 11/18", res.Errors)
	}

	creator := &fakeCreator{}
	g.Creator = creator
	if res, _ := g.GenerateDue(context.Background(), 0, now); res.Created != 1 {
		t.Fatalf("retry created %d, want 1", res.Created)
	}
}

func TestGenerateOnlyForGivenUser(t *testing.T) {
	other := fridgePlan()
	other.PlanId, other.Uid = 2, 99
	store := newFakeStore(fridgePlan(), other)
	creator := &fakeCreator{}
	g := &Generator{Store: store, Creator: creator}

	res, err := g.GenerateDue(context.Background(), 42, time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 1 {
		t.Fatalf("created %d, want 1 (only uid 42)", res.Created)
	}
}

func TestValidate(t *testing.T) {
	p := fridgePlan()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}

	p.AlreadyPaid = 19
	if err := p.Validate(); err == nil {
		t.Fatal("alreadyPaid > count accepted")
	}

	for _, offset := range []int16{-721, 841, -10800} {
		p := fridgePlan()
		p.TimezoneUtcOffset = offset
		if err := p.Validate(); err == nil {
			t.Fatalf("timezone offset %d accepted", offset)
		}
	}

	p = fridgePlan()
	p.Description = strings.Repeat("a", MaxDescriptionLength)
	if err := p.Validate(); err != nil {
		t.Fatalf("description of %d runes rejected: %v", MaxDescriptionLength, err)
	}
	p.Description += "a"
	if err := p.Validate(); err == nil {
		t.Fatal("description longer than the transaction comment allows was accepted")
	}
}
