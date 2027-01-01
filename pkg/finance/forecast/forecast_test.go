package forecast

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

var brt = time.FixedZone("BRT", -3*3600)

func TestCompute(t *testing.T) {
	cases := []struct {
		name   string
		in     Input
		safe   int64
		perDay int64
	}{
		{"plain", Input{Available: 300000, UnpaidBills: 50000, CardDebt: 100000, DaysLeft: 10}, 150000, 15000},
		{"rounds down to the centavo", Input{Available: 1000, DaysLeft: 3}, 1000, 333},
		{"exactly zero", Input{Available: 5000, UnpaidBills: 5000, DaysLeft: 5}, 0, 0},
		{"negative has no per day", Input{Available: 1000, UnpaidBills: 5000, DaysLeft: 5}, -4000, 0},
		{"last day", Input{Available: 9999, DaysLeft: 1}, 9999, 9999},
		{"no days left guard", Input{Available: 100, DaysLeft: 0}, 100, 0},
		{"card debt alone can make it negative", Input{Available: 100, CardDebt: 101, DaysLeft: 2}, -1, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Compute(tc.in)
			if got.SafeToSpend != tc.safe || got.PerDay != tc.perDay {
				t.Errorf("Compute(%+v) = %+v, want safe %d perDay %d", tc.in, got, tc.safe, tc.perDay)
			}
		})
	}
}

func TestDaysLeft(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want int
	}{
		{"first of a 31-day month", time.Date(2026, time.December, 1, 0, 0, 0, 0, brt), 31},
		{"last day", time.Date(2026, time.December, 31, 23, 59, 0, 0, brt), 1},
		{"february leap year", time.Date(2028, time.February, 10, 12, 0, 0, 0, brt), 20},
		{"february common year", time.Date(2027, time.February, 28, 8, 0, 0, 0, brt), 1},
		// 2027-01-01 01:00 UTC is still 2026-12-31 22:00 in Brasília: one day left in December.
		{"time zone decides the month", time.Date(2027, time.January, 1, 1, 0, 0, 0, time.UTC), 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DaysLeft(tc.now, brt); got != tc.want {
				t.Errorf("DaysLeft = %d, want %d", got, tc.want)
			}
		})
	}
}

type fakeAccounts struct{ accounts []*models.Account }

func (f fakeAccounts) ListAccounts(context.Context, int64) ([]*models.Account, error) {
	return f.accounts, nil
}
func (fakeAccounts) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

type fakePayables struct{ items []Payable }

func (f fakePayables) MonthBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.items, nil
}
func (fakePayables) OverdueBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return nil, nil
}
func (f fakePayables) MonthStatements(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.items, nil
}

type failingBills struct{ fakePayables }

func (failingBills) MonthBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return nil, errors.New("boom")
}

var lastAccountId int64 = 100

// account gives every account its own id, like the database does.
func account(category models.AccountCategory, typ models.AccountType, currency string, balance int64, hidden bool) *models.Account {
	lastAccountId++
	return &models.Account{AccountId: lastAccountId, Category: category, Type: typ, Currency: currency, Balance: balance, Hidden: hidden}
}

func TestSafeToSpendService(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "BRL", 200000, false),
			account(models.ACCOUNT_CATEGORY_CASH, single, "BRL", 30000, false),
			account(models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, single, "BRL", 999999, true), // hidden
			account(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "BRL", -60000, false),    // card debt is deducted
			account(models.ACCOUNT_CATEGORY_DEBT, single, "BRL", -5000, false),            // liability
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS, "BRL", 0, false),
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "USD", 7700, false), // skipped
			{Category: models.ACCOUNT_CATEGORY_CASH, Type: single, Currency: "BRL", Balance: 123456, Deleted: true},
		}},
		Bills: fakePayables{items: []Payable{
			{Amount: 40000},
			{Amount: 25000, Paid: true},
		}},
		// The statement of a card never counts: what counts is what the card owes.
		Cards: fakePayables{items: []Payable{{Amount: 99999, Currency: "BRL"}}},
	}
	svc.Accounts = fakeAccounts{accounts: append(svc.Accounts.(fakeAccounts).accounts,
		account(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "EUR", -900, false))}

	// 2026-12-20 12:00 in Brasília: 12 days left including today.
	now := time.Date(2026, time.December, 20, 12, 0, 0, 0, brt)
	got, err := svc.SafeToSpend(context.Background(), 7, now, brt)
	if err != nil {
		t.Fatal(err)
	}

	want := &SafeToSpend{
		Currency:          "BRL",
		Available:         230000,
		UnpaidBills:       40000,
		CardDebt:          60000,
		SafeToSpend:       130000,
		DaysLeft:          12,
		PerDay:            10833,
		SkippedCurrencies: []string{"EUR", "USD"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSafeToSpendNegativeAndErrors(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CASH, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 1000, false),
		}},
		Bills: fakePayables{items: []Payable{{Amount: 5000}}},
		Cards: fakePayables{},
	}

	got, err := svc.SafeToSpend(context.Background(), 7, time.Date(2026, time.December, 31, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}
	if got.SafeToSpend != -4000 || got.PerDay != 0 || got.DaysLeft != 1 || len(got.SkippedCurrencies) != 0 {
		t.Errorf("got %+v", got)
	}

	svc.Bills = failingBills{}
	if _, err := svc.SafeToSpend(context.Background(), 7, time.Now(), brt); err == nil {
		t.Error("expected the bills error to be returned")
	}
}

func TestSumUnpaid(t *testing.T) {
	cases := []struct {
		name    string
		items   []Payable
		want    int64
		skipped []string
	}{
		{"paid and unpaid", []Payable{{Amount: 100}, {Amount: 50, Paid: true}}, 100, nil},
		{"negative statement (net refunds) counts as zero", []Payable{{Amount: -3000, Currency: "BRL"}, {Amount: 500, Currency: "BRL"}}, 500, nil},
		{"zero amount", []Payable{{Amount: 0}}, 0, nil},
		{"foreign currency bill is skipped and reported", []Payable{{Amount: 900, Currency: "USD"}, {Amount: 100, Currency: "BRL"}}, 100, []string{"USD"}},
		{"empty currency is the default one", []Payable{{Amount: 70}}, 70, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			skipped := map[string]bool{}
			if got := SumUnpaid(tc.items, nil, "BRL", skipped); got != tc.want {
				t.Errorf("SumUnpaid = %d, want %d", got, tc.want)
			}
			if got := SkippedCurrencies(skipped); !reflect.DeepEqual(got, append([]string{}, tc.skipped...)) && !(len(got) == 0 && len(tc.skipped) == 0) {
				t.Errorf("skipped = %v, want %v", got, tc.skipped)
			}
		})
	}
}

type fakeInstallments struct{ items []Payable }

func (fakeInstallments) OverdueInstallments(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return nil, nil
}

func (f fakeInstallments) MonthInstallments(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.items, nil
}

func TestSafeToSpendSubtractsInstallments(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 100000, false),
		}},
		Bills:        fakePayables{},
		Cards:        fakePayables{items: []Payable{{Amount: -2000, Currency: "BRL"}}},
		Installments: fakeInstallments{items: []Payable{{Amount: 30000, Currency: "BRL"}, {Amount: 500, Currency: "USD"}}},
	}

	got, err := svc.SafeToSpend(context.Background(), 7, time.Date(2026, time.December, 20, 12, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if got.UnpaidInstallments != 30000 || got.CardDebt != 0 || got.SafeToSpend != 70000 {
		t.Errorf("got %+v", got)
	}
	if !reflect.DeepEqual(got.SkippedCurrencies, []string{"USD"}) {
		t.Errorf("skipped = %v", got.SkippedCurrencies)
	}
}

type fakeInstallmentStore struct {
	installments.Store
	plans   []*installments.Plan
	created map[int64][]int
}

func (f fakeInstallmentStore) ListActivePlans(context.Context, int64) ([]*installments.Plan, error) {
	return f.plans, nil
}
func (f fakeInstallmentStore) CreatedNumbers(_ context.Context, p *installments.Plan) ([]int, error) {
	return f.created[p.PlanId], nil
}

func TestInstallmentsModule(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	checking := account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "BRL", 0, false)
	checking.AccountId = 1
	card := account(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "BRL", 0, false)
	card.AccountId = 2
	usd := account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "USD", 0, false)
	usd.AccountId = 3

	// Installment 3 of 4 is due 2026-12-25 (BRT); the plan starts at number 3.
	plan := func(id, accountId int64, alreadyPaid int) *installments.Plan {
		return &installments.Plan{
			PlanId: id, AccountId: accountId, TotalAmount: 40000, Count: 4, AlreadyPaid: alreadyPaid,
			NextDueYear: 2026, NextDueMonth: 12, DueDay: 25, TimezoneUtcOffset: -180,
		}
	}

	now := time.Date(2026, time.December, 20, 12, 0, 0, 0, brt)
	december25 := time.Date(2026, time.December, 25, 12, 0, 0, 0, brt).Unix()

	cases := []struct {
		name    string
		plans   []*installments.Plan
		created map[int64][]int
		now     time.Time
		want    []Payable
	}{
		{"pending installment of the month", []*installments.Plan{plan(1, 1, 2)}, nil, now, []Payable{{AccountId: 1, Amount: 10000, Currency: "BRL", DueUnixTime: december25}}},
		{"card plan stays inside statements", []*installments.Plan{plan(1, 2, 2)}, nil, now, []Payable{}},
		{"already generated is not counted", []*installments.Plan{plan(1, 1, 2)}, map[int64][]int{1: {3}}, now, []Payable{}},
		{"late and not generated still has to be paid", []*installments.Plan{plan(1, 1, 2)}, nil, time.Date(2026, time.December, 26, 9, 0, 0, 0, brt), []Payable{{AccountId: 1, Amount: 10000, Currency: "BRL", DueUnixTime: december25}}},
		{"next installments fall in next months", []*installments.Plan{plan(1, 1, 2)}, map[int64][]int{1: {3}}, now, []Payable{}},
		{"foreign currency keeps its currency", []*installments.Plan{plan(1, 3, 2)}, nil, now, []Payable{{AccountId: 3, Amount: 10000, Currency: "USD", DueUnixTime: december25}}},
		{"unknown account is ignored", []*installments.Plan{plan(1, 99, 2)}, nil, now, []Payable{}},
		{"plan not due this month", []*installments.Plan{{PlanId: 5, AccountId: 1, TotalAmount: 40000, Count: 4, NextDueYear: 2027, NextDueMonth: 1, DueDay: 5, TimezoneUtcOffset: -180}}, nil, now, []Payable{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := InstallmentsModule{
				Store:    fakeInstallmentStore{plans: tc.plans, created: tc.created},
				Accounts: fakeAccounts{accounts: []*models.Account{checking, card, usd}},
			}

			got, err := m.MonthInstallments(context.Background(), 7, 2026, 12, tc.now, brt)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

type fakeBoxes []int64

func (f fakeBoxes) BoxAccountIds(context.Context, int64) ([]int64, error) { return f, nil }

type fakeBills struct{ month, overdue []Payable }

func (f fakeBills) MonthBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.month, nil
}
func (f fakeBills) OverdueBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.overdue, nil
}

func identified(id int64, a *models.Account) *models.Account {
	a.AccountId = id
	return a
}

func TestSafeToSpendRule(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	checking := identified(1, account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "BRL", 100000, false))
	of := func(id int64, category models.AccountCategory, balance int64) *models.Account {
		return identified(id, account(category, single, "BRL", balance, false))
	}

	cases := []struct {
		name     string
		accounts []*models.Account
		boxes    fakeBoxes
		bills    fakeBills
		safe     int64
	}{
		{"savings, investment and deposit are put aside", []*models.Account{checking,
			of(2, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, 500000), of(3, models.ACCOUNT_CATEGORY_INVESTMENT, 500000),
			of(4, models.ACCOUNT_CATEGORY_CERTIFICATE_OF_DEPOSIT, 500000)}, nil, fakeBills{}, 100000},
		{"money to receive has not arrived", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_RECEIVABLES, 500000)}, nil, fakeBills{}, 100000},
		{"a savings box on a checking account is left out", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, 500000)}, fakeBoxes{2}, fakeBills{}, 100000},
		{"digital wallet counts", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_VIRTUAL, 5000)}, nil, fakeBills{}, 105000},
		{"a card without due day still owes", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_CREDIT_CARD, -30000)}, nil, fakeBills{}, 70000},
		{"a card in credit adds nothing", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_CREDIT_CARD, 30000)}, nil, fakeBills{}, 100000},
		{"a late bill of last month is deducted", []*models.Account{checking}, nil, fakeBills{overdue: []Payable{{AccountId: 1, Amount: 7000}}}, 93000},
		{"a bill paid by a left out account is not deducted", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, 500000)}, nil,
			fakeBills{month: []Payable{{AccountId: 2, Amount: 8000}, {AccountId: 0, Amount: 1000}}}, 99000},
		{"a bill charged on a card is deducted while unpaid", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_CREDIT_CARD, 0)}, nil,
			fakeBills{month: []Payable{{AccountId: 2, Amount: 4000}}}, 96000},
		{"negative", []*models.Account{checking, of(2, models.ACCOUNT_CATEGORY_CREDIT_CARD, -130000)}, nil, fakeBills{}, -30000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &Service{Accounts: fakeAccounts{accounts: tc.accounts}, Boxes: tc.boxes, Bills: tc.bills, Cards: fakePayables{}}

			got, err := svc.SafeToSpend(context.Background(), 7, time.Date(2026, time.December, 23, 12, 0, 0, 0, brt), brt)
			if err != nil {
				t.Fatal(err)
			}
			if got.SafeToSpend != tc.safe {
				t.Errorf("safe = %d, want %d (%+v)", got.SafeToSpend, tc.safe, got)
			}
		})
	}
}

func TestOverdueInstallments(t *testing.T) {
	checking := identified(1, account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 0, false))
	m := InstallmentsModule{
		Store: fakeInstallmentStore{plans: []*installments.Plan{{
			PlanId: 1, AccountId: 1, TotalAmount: 40000, Count: 4, AlreadyPaid: 1,
			NextDueYear: 2026, NextDueMonth: 10, DueDay: 25, TimezoneUtcOffset: -180,
		}}, created: map[int64][]int{1: {2}}},
		Accounts: fakeAccounts{accounts: []*models.Account{checking}},
	}

	// Number 2 (October) was generated, 3 (November) is late, 4 is due in December.
	got, err := m.OverdueInstallments(context.Background(), 7, 2026, 12, time.Date(2026, time.December, 23, 0, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Payable{{AccountId: 1, Amount: 10000, Currency: "BRL", DueUnixTime: time.Date(2026, time.November, 25, 12, 0, 0, 0, brt).Unix()}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestPendingInstallmentsCarryTheLentPart(t *testing.T) {
	installments.PlanOthers = func(context.Context, *installments.Plan, int, int64) (int64, error) { return 4000, nil }
	defer func() { installments.PlanOthers = nil }()

	checking := identified(1, account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 0, false))
	m := InstallmentsModule{
		Store: fakeInstallmentStore{plans: []*installments.Plan{{
			PlanId: 1, AccountId: 1, TotalAmount: 40000, Count: 4,
			NextDueYear: 2027, NextDueMonth: 1, DueDay: 25, TimezoneUtcOffset: -180,
		}}},
		Accounts: fakeAccounts{accounts: []*models.Account{checking}},
	}

	got, err := m.MonthInstallments(context.Background(), 7, 2027, 1, time.Date(2027, time.January, 1, 0, 0, 0, 0, brt), brt)
	if err != nil || len(got) != 1 || got[0].Amount != 10000 || got[0].Others != 4000 {
		t.Fatalf("got %+v %v", got, err)
	}
}
