package bills

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

var brt = time.FixedZone("BRT", -3*60*60)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, brt) }

func TestDueDate(t *testing.T) {
	cases := []struct {
		name        string
		year, month int
		dueDay      int
		want        time.Time
	}{
		{"regular", 2027, 1, 10, date(2027, time.January, 10)},
		{"31 in February", 2027, 2, 31, date(2027, time.February, 28)},
		{"31 in leap February", 2028, 2, 31, date(2028, time.February, 29)},
		{"31 in April", 2027, 4, 31, date(2027, time.April, 30)},
		{"31 in December", 2027, 12, 31, date(2027, time.December, 31)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DueDate(tc.year, tc.month, tc.dueDay, brt); !got.Equal(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func rent() *Bill {
	return &Bill{BillId: 1, Uid: 7, Name: "Aluguel", ExpectedAmount: 150000, DueDay: 5, StartYear: 2027, StartMonth: 1, Active: true}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		mod  func(b *Bill)
		ok   bool
	}{
		{"valid", func(b *Bill) {}, true},
		{"with end month", func(b *Bill) { b.EndYear, b.EndMonth = 2027, 12 }, true},
		{"end equals start", func(b *Bill) { b.EndYear, b.EndMonth = 2027, 1 }, true},
		{"zero amount allowed", func(b *Bill) { b.ExpectedAmount = 0 }, true},
		{"empty name", func(b *Bill) { b.Name = "" }, false},
		{"negative amount", func(b *Bill) { b.ExpectedAmount = -1 }, false},
		{"due day 0", func(b *Bill) { b.DueDay = 0 }, false},
		{"due day 32", func(b *Bill) { b.DueDay = 32 }, false},
		{"start month 13", func(b *Bill) { b.StartMonth = 13 }, false},
		{"end before start", func(b *Bill) { b.EndYear, b.EndMonth = 2026, 12 }, false},
		{"end month without year", func(b *Bill) { b.EndMonth = 3 }, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := rent()
			tc.mod(b)
			if err := b.Validate(); (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

func TestActiveIn(t *testing.T) {
	cases := []struct {
		name        string
		mod         func(b *Bill)
		year, month int
		want        bool
	}{
		{"before start", func(b *Bill) {}, 2026, 12, false},
		{"start month", func(b *Bill) {}, 2027, 1, true},
		{"no end", func(b *Bill) {}, 2030, 6, true},
		{"end month", func(b *Bill) { b.EndYear, b.EndMonth = 2027, 6 }, 2027, 6, true},
		{"after end", func(b *Bill) { b.EndYear, b.EndMonth = 2027, 6 }, 2027, 7, false},
		{"inactive", func(b *Bill) { b.Active = false }, 2027, 3, false},
		{"deleted", func(b *Bill) { b.Deleted = true }, 2027, 3, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := rent()
			tc.mod(b)
			if got := b.ActiveIn(tc.year, tc.month); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOverdue(t *testing.T) {
	due := date(2027, time.January, 5).Unix()
	cases := []struct {
		name string
		paid bool
		now  time.Time
		want bool
	}{
		{"before due", false, date(2027, time.January, 4), false},
		{"on due day", false, date(2027, time.January, 5).Add(23 * time.Hour), false},
		{"day after", false, date(2027, time.January, 6), true},
		{"paid is never overdue", true, date(2027, time.February, 1), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Overdue(tc.paid, due, tc.now, brt); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// fakes

type fakeStore struct {
	bills       []*Bill
	occurrences []*Occurrence
	nextId      int64
}

func (s *fakeStore) id() int64 { s.nextId++; return s.nextId }

func (s *fakeStore) ListBills(_ context.Context, uid int64) ([]*Bill, error) {
	var out []*Bill
	for _, b := range s.bills {
		if b.Uid == uid && !b.Deleted {
			c := *b
			out = append(out, &c)
		}
	}
	return out, nil
}

func (s *fakeStore) GetBill(_ context.Context, uid, billId int64) (*Bill, error) {
	for _, b := range s.bills {
		if b.Uid == uid && b.BillId == billId && !b.Deleted {
			c := *b
			return &c, nil
		}
	}
	return nil, nil
}

func (s *fakeStore) GetDeletedBill(_ context.Context, uid, billId int64) (*Bill, error) {
	for _, b := range s.bills {
		if b.Uid == uid && b.BillId == billId && b.Deleted {
			c := *b
			return &c, nil
		}
	}
	return nil, nil
}

func (s *fakeStore) AddBill(_ context.Context, b *Bill) error {
	b.BillId = s.id()
	c := *b
	s.bills = append(s.bills, &c)
	return nil
}

func (s *fakeStore) UpdateBill(_ context.Context, b *Bill) error {
	for i, e := range s.bills {
		if e.BillId == b.BillId && e.Uid == b.Uid {
			c := *b
			s.bills[i] = &c
		}
	}
	return nil
}

func (s *fakeStore) DeleteBill(_ context.Context, uid, billId int64) error {
	for _, e := range s.bills {
		if e.BillId == billId && e.Uid == uid {
			e.Deleted = true
		}
	}
	return nil
}

func (s *fakeStore) ListOccurrences(_ context.Context, uid int64, year, month int) ([]*Occurrence, error) {
	var out []*Occurrence
	for _, o := range s.occurrences {
		if o.Uid == uid && o.ReferenceYear == year && o.ReferenceMonth == month {
			c := *o
			out = append(out, &c)
		}
	}
	return out, nil
}

func (s *fakeStore) ListUnpaidOccurrences(_ context.Context, uid, billId int64) ([]*Occurrence, error) {
	var out []*Occurrence
	for _, o := range s.occurrences {
		if o.Uid == uid && o.BillId == billId && !o.Paid {
			c := *o
			out = append(out, &c)
		}
	}
	return out, nil
}

func (s *fakeStore) ListUnpaidBefore(_ context.Context, uid int64, year, month int) ([]*Occurrence, error) {
	var out []*Occurrence
	for _, o := range s.occurrences {
		if o.Uid == uid && !o.Paid && monthIndex(o.ReferenceYear, o.ReferenceMonth) < monthIndex(year, month) {
			c := *o
			out = append(out, &c)
		}
	}
	return out, nil
}

func (s *fakeStore) GetOccurrence(_ context.Context, uid, occurrenceId int64) (*Occurrence, error) {
	for _, o := range s.occurrences {
		if o.Uid == uid && o.OccurrenceId == occurrenceId {
			c := *o
			return &c, nil
		}
	}
	return nil, nil
}

// ClaimOccurrence mimics the unique key (bill_id, reference_year, reference_month).
func (s *fakeStore) ClaimOccurrence(_ context.Context, o *Occurrence) (bool, error) {
	for _, e := range s.occurrences {
		if e.BillId == o.BillId && e.ReferenceYear == o.ReferenceYear && e.ReferenceMonth == o.ReferenceMonth {
			return false, nil
		}
	}
	o.OccurrenceId = s.id()
	c := *o
	s.occurrences = append(s.occurrences, &c)
	return true, nil
}

func (s *fakeStore) UpdateOccurrence(_ context.Context, o *Occurrence) error {
	for i, e := range s.occurrences {
		if e.OccurrenceId == o.OccurrenceId && e.Uid == o.Uid {
			c := *o
			s.occurrences[i] = &c
		}
	}
	return nil
}

func (s *fakeStore) DeleteOccurrence(_ context.Context, uid, occurrenceId int64) error {
	for i, e := range s.occurrences {
		if e.OccurrenceId == occurrenceId && e.Uid == uid {
			s.occurrences = append(s.occurrences[:i], s.occurrences[i+1:]...)
			return nil
		}
	}
	return nil
}

type fakeRefs struct{}

func (fakeRefs) CheckAccount(_ context.Context, uid, accountId int64) *errs.Error {
	if uid == 7 && accountId == 11 {
		return nil
	}
	return errs.ErrAccountNotFound
}

func (fakeRefs) CheckCategory(_ context.Context, uid, categoryId int64) *errs.Error {
	if uid == 7 && categoryId == 21 {
		return nil
	}
	return errs.ErrTransactionCategoryNotFound
}

const (
	userA = int64(7)
	userB = int64(8)
)

func rentInput() BillInput {
	return BillInput{Name: "Aluguel", ExpectedAmount: 150000, DueDay: 31, AccountId: 11, CategoryId: 21, StartYear: 2027, StartMonth: 1, Active: true}
}

func newService(t *testing.T) (*Service, *fakeStore, *Bill) {
	store := &fakeStore{}
	svc := &Service{Store: store, References: fakeRefs{}, Expenses: &fakeExpenses{}}
	bill, e := svc.AddBill(context.Background(), userA, rentInput())
	if e != nil {
		t.Fatal(e)
	}
	return svc, store, bill
}

func TestEnsureMonthIsIdempotent(t *testing.T) {
	svc, store, _ := newService(t)
	ctx := context.Background()

	ended := rentInput()
	ended.Name, ended.EndYear, ended.EndMonth = "Curso", 2027, 1
	if _, e := svc.AddBill(ctx, userA, ended); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.AddBill(ctx, userB, BillInput{Name: "Internet", ExpectedAmount: 9990, DueDay: 10, StartYear: 2027, StartMonth: 1, Active: true}); e != nil {
		t.Fatal(e)
	}

	runs := []struct {
		name        string
		year, month int
		created     int
		total       int
	}{
		{"first run for January", 2027, 1, 2, 2},
		{"second run for January", 2027, 1, 0, 2},
		{"February skips the ended bill", 2027, 2, 1, 3},
		{"February again", 2027, 2, 0, 3},
		{"before start", 2026, 12, 0, 3},
	}

	for _, run := range runs {
		created, err := svc.EnsureMonth(ctx, userA, run.year, run.month, brt)
		if err != nil {
			t.Fatal(err)
		}
		if created != run.created {
			t.Fatalf("%s: created = %d, want %d", run.name, created, run.created)
		}
		if got := len(store.occurrences); got != run.total {
			t.Fatalf("%s: total = %d, want %d", run.name, got, run.total)
		}
	}

	items, e := svc.ListMonth(ctx, userA, 2027, 2, date(2027, time.February, 1), brt)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 1 || items[0].Name != "Aluguel" || items[0].DueUnixTime != date(2027, time.February, 28).Unix() || items[0].ExpectedAmount != 150000 {
		t.Fatalf("items = %+v", items[0])
	}
	if len(store.occurrences) != 3 {
		t.Fatalf("listing created extra occurrences: %d", len(store.occurrences))
	}
}

func TestSetPaidToggle(t *testing.T) {
	svc, store, _ := newService(t)
	ctx := context.Background()
	now := date(2027, time.February, 2) // January bill (due Jan 31) is late

	items, e := svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	if e != nil || len(items) != 1 {
		t.Fatalf("items = %v, err = %v", items, e)
	}
	occId := items[0].OccurrenceId
	if !items[0].Overdue || items[0].Paid {
		t.Fatalf("before: %+v", items[0])
	}

	steps := []struct {
		name    string
		paid    bool
		amount  int64
		overdue bool
	}{
		{"mark paid", true, 152000, false},
		{"mark paid again with a new amount", true, 150000, false},
		{"unmark", false, 0, true},
	}

	for _, step := range steps {
		v, e := svc.SetPaid(ctx, userA, occId, step.paid, step.amount, now.Unix(), now, brt)
		if e != nil {
			t.Fatalf("%s: %v", step.name, e)
		}
		if v.Paid != step.paid || v.PaidAmount != step.amount || v.Overdue != step.overdue {
			t.Fatalf("%s: view = %+v", step.name, v)
		}
		row := store.occurrences[0]
		if row.Paid != step.paid || row.PaidAmount != step.amount {
			t.Fatalf("%s: row = %+v", step.name, row)
		}
		if !step.paid && row.PaidUnixTime != 0 {
			t.Fatalf("%s: paid date kept: %+v", step.name, row)
		}
	}

	if _, e := svc.SetPaid(ctx, userA, occId, true, 100, 0, now, brt); e == nil {
		t.Fatal("paid without date accepted")
	}
	if _, e := svc.SetPaid(ctx, userA, occId, true, -1, now.Unix(), now, brt); e == nil {
		t.Fatal("negative amount accepted")
	}
}

func TestOwnership(t *testing.T) {
	svc, store, bill := newService(t)
	ctx := context.Background()
	now := date(2027, time.January, 2)
	items, _ := svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	occId := items[0].OccurrenceId

	if _, e := svc.SetPaid(ctx, userB, occId, true, 1, now.Unix(), now, brt); e == nil {
		t.Fatal("other user marked the occurrence as paid")
	}
	if store.occurrences[0].Paid {
		t.Fatal("occurrence changed by other user")
	}
	if _, e := svc.UpdateBill(ctx, userB, bill.BillId, rentInput(), brt); e == nil {
		t.Fatal("other user edited the bill")
	}
	if e := svc.DeleteBill(ctx, userB, bill.BillId); e == nil {
		t.Fatal("other user deleted the bill")
	}
	if other, _ := svc.ListMonth(ctx, userB, 2027, 1, now, brt); len(other) != 0 {
		t.Fatalf("other user sees %d items", len(other))
	}

	refs := []struct {
		name string
		mod  func(in *BillInput)
		want *errs.Error
	}{
		{"other user's account", func(in *BillInput) { in.AccountId = 99 }, errs.ErrAccountNotFound},
		{"other user's category", func(in *BillInput) { in.CategoryId = 99 }, errs.ErrTransactionCategoryNotFound},
		{"no account and no category", func(in *BillInput) { in.AccountId, in.CategoryId = 0, 0 }, nil},
	}
	for _, tc := range refs {
		t.Run(tc.name, func(t *testing.T) {
			in := rentInput()
			tc.mod(&in)
			if _, e := svc.AddBill(ctx, userA, in); e != tc.want {
				t.Fatalf("err = %v, want %v", e, tc.want)
			}
		})
	}
}

func TestUpdateAndDeleteKeepPaidHistory(t *testing.T) {
	svc, store, bill := newService(t)
	ctx := context.Background()
	now := date(2027, time.January, 2)

	jan, _ := svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	if _, e := svc.ListMonth(ctx, userA, 2027, 2, now, brt); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.ListMonth(ctx, userA, 2027, 3, now, brt); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.SetPaid(ctx, userA, jan[0].OccurrenceId, true, 150000, now.Unix(), now, brt); e != nil {
		t.Fatal(e)
	}

	in := rentInput()
	in.ExpectedAmount, in.DueDay, in.EndYear, in.EndMonth = 160000, 10, 2027, 2
	if _, e := svc.UpdateBill(ctx, userA, bill.BillId, in, brt); e != nil {
		t.Fatal(e)
	}

	if len(store.occurrences) != 2 {
		t.Fatalf("occurrences after update = %d, want 2 (paid January, unpaid February)", len(store.occurrences))
	}
	for _, o := range store.occurrences {
		switch o.ReferenceMonth {
		case 1:
			if o.ExpectedAmount != 150000 || !o.Paid {
				t.Fatalf("paid January changed: %+v", o)
			}
		case 2:
			if o.ExpectedAmount != 160000 || o.DueUnixTime != date(2027, time.February, 10).Unix() {
				t.Fatalf("February not refreshed: %+v", o)
			}
		default:
			t.Fatalf("unexpected occurrence %+v", o)
		}
	}

	if e := svc.DeleteBill(ctx, userA, bill.BillId); e != nil {
		t.Fatal(e)
	}
	if len(store.occurrences) != 1 || !store.occurrences[0].Paid {
		t.Fatalf("after delete: %+v", store.occurrences)
	}
	if items, _ := svc.ListMonth(ctx, userA, 2027, 1, now, brt); len(items) != 0 {
		t.Fatalf("deleted bill still listed: %+v", items)
	}
}

func TestCheckReferences(t *testing.T) {
	accounts := []struct {
		name    string
		account *models.Account
		want    *errs.Error
	}{
		{"own", &models.Account{Uid: 7, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}, nil},
		{"missing", nil, errs.ErrAccountNotFound},
		{"other user", &models.Account{Uid: 8, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}, errs.ErrAccountNotFound},
		{"parent", &models.Account{Uid: 7, Type: models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS}, errs.ErrCannotAddTransactionToParentAccount},
		{"hidden", &models.Account{Uid: 7, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Hidden: true}, errs.ErrCannotAddTransactionToHiddenAccount},
	}
	for _, tc := range accounts {
		t.Run("account "+tc.name, func(t *testing.T) {
			if got := CheckAccount(tc.account, 7); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	categories := []struct {
		name     string
		category *models.TransactionCategory
		want     *errs.Error
	}{
		{"own expense subcategory", &models.TransactionCategory{Uid: 7, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 5}, nil},
		{"missing", nil, errs.ErrTransactionCategoryNotFound},
		{"other user", &models.TransactionCategory{Uid: 8, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 5}, errs.ErrTransactionCategoryNotFound},
		{"income", &models.TransactionCategory{Uid: 7, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 5}, errs.ErrTransactionCategoryTypeInvalid},
		{"primary", &models.TransactionCategory{Uid: 7, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: models.LevelOneTransactionCategoryParentId}, errs.ErrCannotUsePrimaryCategoryForTransaction},
	}
	for _, tc := range categories {
		t.Run("category "+tc.name, func(t *testing.T) {
			if got := CheckCategory(tc.category, 7); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func (s *fakeStore) ClaimPayment(_ context.Context, uid, occurrenceId int64) (bool, error) {
	for _, e := range s.occurrences {
		if e.OccurrenceId == occurrenceId && e.Uid == uid && !e.Paid {
			e.Paid = true
			return true, nil
		}
	}
	return false, nil
}

type fakeExpenses struct {
	created []Expense
	deleted []int64
	fail    error
}

func (f *fakeExpenses) CreateExpense(_ context.Context, e Expense) (int64, error) {
	if f.fail != nil {
		return 0, f.fail
	}
	f.created = append(f.created, e)
	return int64(900 + len(f.created)), nil
}

func (f *fakeExpenses) ExpenseExists(_ context.Context, _ int64, transactionId int64) (bool, error) {
	return !slices.Contains(f.deleted, transactionId), nil
}

func (f *fakeExpenses) DeleteExpense(_ context.Context, _ int64, transactionId int64) error {
	f.deleted = append(f.deleted, transactionId)
	return nil
}

func TestPayCreatesOneExpenseAndUnmarkDeletesIt(t *testing.T) {
	svc, store, _ := newService(t)
	expenses := svc.Expenses.(*fakeExpenses)
	ctx := context.Background()
	now := date(2027, time.February, 2)

	items, e := svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	if e != nil || len(items) != 1 {
		t.Fatalf("items = %v, err = %v", items, e)
	}
	occId := items[0].OccurrenceId
	in := PayInput{Amount: 152000, UnixTime: now.Unix(), AccountId: 11, CategoryId: 21}

	expenses.fail = errs.ErrOperationFailed
	if _, e := svc.Pay(ctx, userA, occId, in, now, brt); e == nil || store.occurrences[0].Paid {
		t.Fatalf("a failed expense must leave the bill unpaid: %v %+v", e, store.occurrences[0])
	}
	expenses.fail = nil

	v, e := svc.Pay(ctx, userA, occId, in, now, brt)
	if e != nil || !v.Paid || !v.HasExpense || v.PaidAmount != 152000 {
		t.Fatalf("pay: %+v, %v", v, e)
	}
	if _, e := svc.Pay(ctx, userA, occId, in, now, brt); e == nil || len(expenses.created) != 1 {
		t.Fatalf("paying twice: %v, %d expenses", e, len(expenses.created))
	}
	if got := expenses.created[0]; got.Amount != 152000 || got.AccountId != 11 || got.Comment != "Aluguel" || got.TimezoneUtcOffset != -180 {
		t.Fatalf("expense: %+v", got)
	}

	v, e = svc.SetPaid(ctx, userA, occId, false, 0, 0, now, brt)
	if e != nil || v.Paid || v.HasExpense || len(expenses.deleted) != 1 || expenses.deleted[0] != 901 {
		t.Fatalf("unmark: %+v, %v, deleted %v", v, e, expenses.deleted)
	}
}

func TestScreenListKeepsLateBillsInTheCurrentMonth(t *testing.T) {
	svc, _, _ := newService(t)
	ctx := context.Background()

	// January is seen (and left unpaid) before the month turns.
	if _, e := svc.ListMonth(ctx, userA, 2027, 1, date(2027, time.January, 5), brt); e != nil {
		t.Fatal(e)
	}

	now := date(2027, time.February, 2)
	current, e := svc.ListForScreen(ctx, userA, 2027, 2, now, brt)
	if e != nil {
		t.Fatal(e)
	}
	if len(current) != 2 || current[0].Month != 1 || !current[0].Overdue || current[1].Month != 2 {
		t.Fatalf("current month = %+v", current)
	}

	// Another month shows only its own bills.
	next, e := svc.ListForScreen(ctx, userA, 2027, 3, now, brt)
	if e != nil {
		t.Fatal(e)
	}
	if len(next) != 1 || next[0].Month != 3 {
		t.Fatalf("next month = %+v", next)
	}
}

func TestBillIsUnpaidAgainWhenItsExpenseIsDeleted(t *testing.T) {
	svc, _, _ := newService(t)
	ctx := context.Background()

	list, e := svc.ListMonth(ctx, userA, 2027, 1, time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC), time.UTC)
	if e != nil || len(list) != 1 {
		t.Fatalf("month: %v %v", list, e)
	}
	paid, e := svc.Pay(ctx, userA, list[0].OccurrenceId, PayInput{Amount: 100, UnixTime: list[0].DueUnixTime, AccountId: 11, CategoryId: 21},
		time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC), time.UTC)
	if e != nil || !paid.Paid {
		t.Fatalf("pay: %+v %v", paid, e)
	}

	// The user deletes the expense in the ledger.
	if err := svc.Expenses.DeleteExpense(ctx, userA, 901); err != nil {
		t.Fatal(err)
	}

	list, e = svc.ListMonth(ctx, userA, 2027, 1, time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC), time.UTC)
	if e != nil || list[0].Paid || list[0].HasExpense {
		t.Fatalf("after deleting the expense: %+v %v", list[0], e)
	}
}

func TestDeletedBillKeepsPaidMonths(t *testing.T) {
	svc, _, bill := newService(t)
	ctx := context.Background()
	now := date(2027, time.January, 2)

	jan, e := svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	if e != nil || len(jan) != 1 {
		t.Fatalf("january: %v %v", jan, e)
	}
	if _, e := svc.SetPaid(ctx, userA, jan[0].OccurrenceId, true, 150000, now.Unix(), now, brt); e != nil {
		t.Fatal(e)
	}
	if e := svc.DeleteBill(ctx, userA, bill.BillId); e != nil {
		t.Fatal(e)
	}

	jan, e = svc.ListMonth(ctx, userA, 2027, 1, now, brt)
	if e != nil || len(jan) != 1 || !jan[0].Paid {
		t.Fatalf("paid month of the deleted bill: %v %v", jan, e)
	}
	if feb, e := svc.ListMonth(ctx, userA, 2027, 2, now, brt); e != nil || len(feb) != 0 {
		t.Fatalf("february: %v %v", feb, e)
	}
}

type hiddenRefs struct{}

func (hiddenRefs) CheckAccount(context.Context, int64, int64) *errs.Error {
	return errs.ErrCannotAddTransactionToHiddenAccount
}

func (hiddenRefs) CheckCategory(context.Context, int64, int64) *errs.Error {
	return errs.ErrTransactionCategoryNotFound
}

func TestUpdateBillKeepsAHiddenLinkButRejectsANewOne(t *testing.T) {
	svc, _, bill := newService(t)
	ctx := context.Background()
	svc.References = hiddenRefs{}

	in := rentInput()
	in.ExpectedAmount = 160000
	if _, e := svc.UpdateBill(ctx, userA, bill.BillId, in, brt); e != nil {
		t.Fatalf("unchanged links rejected: %v", e)
	}
	in.AccountId = 12
	if _, e := svc.UpdateBill(ctx, userA, bill.BillId, in, brt); e == nil {
		t.Fatal("a newly linked hidden account was accepted")
	}
}
