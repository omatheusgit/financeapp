package forecast

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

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
		{"plain", Input{Available: 300000, UnpaidBills: 50000, UnpaidStatements: 100000, DaysLeft: 10}, 150000, 15000},
		{"rounds down to the centavo", Input{Available: 1000, DaysLeft: 3}, 1000, 333},
		{"exactly zero", Input{Available: 5000, UnpaidBills: 5000, DaysLeft: 5}, 0, 0},
		{"negative has no per day", Input{Available: 1000, UnpaidBills: 5000, DaysLeft: 5}, -4000, 0},
		{"last day", Input{Available: 9999, DaysLeft: 1}, 9999, 9999},
		{"no days left guard", Input{Available: 100, DaysLeft: 0}, 100, 0},
		{"statements alone can make it negative", Input{Available: 100, UnpaidStatements: 101, DaysLeft: 2}, -1, 0},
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
func (f fakePayables) MonthStatements(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.items, nil
}

type failingBills struct{}

func (failingBills) MonthBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return nil, errors.New("boom")
}

func account(category models.AccountCategory, typ models.AccountType, currency string, balance int64, hidden bool) *models.Account {
	return &models.Account{Category: category, Type: typ, Currency: currency, Balance: balance, Hidden: hidden}
}

func TestSafeToSpendService(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "BRL", 200000, false),
			account(models.ACCOUNT_CATEGORY_CASH, single, "BRL", 30000, false),
			account(models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, single, "BRL", 999999, true), // hidden
			account(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "BRL", -80000, false),    // card balance is not money
			account(models.ACCOUNT_CATEGORY_DEBT, single, "BRL", -5000, false),            // liability
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS, "BRL", 0, false),
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "USD", 7700, false), // skipped
			{Category: models.ACCOUNT_CATEGORY_CASH, Type: single, Currency: "BRL", Balance: 123456, Deleted: true},
		}},
		Bills: fakePayables{items: []Payable{
			{Amount: 40000},
			{Amount: 25000, Paid: true},
		}},
		Cards: fakePayables{items: []Payable{
			{Amount: 60000, Currency: "BRL"},
			{Amount: 10000, Currency: "BRL", Paid: true},
			{Amount: 900, Currency: "EUR"},
		}},
	}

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
		UnpaidStatements:  60000,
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
