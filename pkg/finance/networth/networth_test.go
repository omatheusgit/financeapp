package networth

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

var brt = time.FixedZone("BRT", -3*3600)

func acc(cat models.AccountCategory, t models.AccountType, cur string, balance int64, hidden bool) *models.Account {
	return &models.Account{Category: cat, Type: t, Currency: cur, Balance: balance, Hidden: hidden}
}

func TestTotals(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	skipped := map[string]bool{}
	assets, liabilities, groups := Totals([]*models.Account{
		acc(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, single, "BRL", 200000, false),
		acc(models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, single, "BRL", 500000, false),
		acc(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "BRL", -80000, false),
		acc(models.ACCOUNT_CATEGORY_DEBT, single, "BRL", -120000, false),
		acc(models.ACCOUNT_CATEGORY_CASH, single, "BRL", 9999, true),                                           // hidden
		acc(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS, "BRL", 0, false), // parent
		acc(models.ACCOUNT_CATEGORY_CASH, single, "USD", 7700, false),                                          // other currency
	}, "BRL", skipped)

	if assets != 700000 || liabilities != -200000 || len(groups) != 4 || groups[0].Total != 500000 || !skipped["USD"] {
		t.Fatalf("assets %d liabilities %d groups %+v skipped %v", assets, liabilities, groups, skipped)
	}
}

func TestBuildHistory(t *testing.T) {
	first := time.Date(2026, time.December, 1, 0, 0, 0, 0, brt)
	got := BuildHistory(1000000, first, []forecast.MonthTotals{
		{Income: 500000, Expense: 300000},           // December: +2000,00, so end of November = 8000,00
		{Income: 500000, Expense: 450000},           // November: +500,00, so end of October = 7500,00
		{Income: 0, Expense: 0, Adjustment: 750000}, // October: opening balance, so end of September = 0
	})

	want := []Point{{2026, 9, 0}, {2026, 10, 750000}, {2026, 11, 800000}, {2026, 12, 1000000}}
	if len(got) != 4 {
		t.Fatalf("len %d", len(got))
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("point %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

type fakeAccounts struct{}

func (fakeAccounts) ListAccounts(context.Context, int64) ([]*models.Account, error) {
	return []*models.Account{acc(models.ACCOUNT_CATEGORY_CASH, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 100000, false)}, nil
}

func (fakeAccounts) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

type fakeHistory struct{}

func (fakeHistory) MonthTotals(context.Context, int64, int, int, string, *time.Location) (forecast.MonthTotals, error) {
	return forecast.MonthTotals{Income: 10000}, nil
}

func TestServiceSummary(t *testing.T) {
	svc := &Service{Accounts: fakeAccounts{}, History: fakeHistory{}}
	got, err := svc.Summary(context.Background(), 7, 2, time.Date(2026, time.December, 21, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if got.NetWorth != 100000 || len(got.History) != 3 || got.History[2].NetWorth != 100000 || got.History[1].NetWorth != 90000 || got.History[0].NetWorth != 80000 {
		t.Fatalf("summary %+v", got)
	}

	if got.History[0].Year != 2026 || got.History[0].Month != 10 {
		t.Fatalf("oldest point %+v", got.History[0])
	}
}

func TestTrimEmptyStart(t *testing.T) {
	first := time.Date(2026, time.December, 1, 0, 0, 0, 0, brt)
	months := []forecast.MonthTotals{
		{Income: 500000},     // December
		{Adjustment: 750000}, // November: opening balance
		{},                   // October: nothing yet
		{},                   // September: nothing yet
	}

	got := TrimEmptyStart(BuildHistory(1250000, first, months), months)
	want := []Point{{2026, 11, 750000}, {2026, 12, 1250000}}

	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestTotalsLeavesMealVouchersOut(t *testing.T) {
	assets, liabilities, groups := Totals([]*models.Account{
		{AccountId: 1, Category: models.ACCOUNT_CATEGORY_CASH, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Currency: "BRL", Balance: 100},
		{AccountId: 2, Category: models.ACCOUNT_CATEGORY_MEAL_VOUCHER, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Currency: "BRL", Balance: 600},
	}, "BRL", map[string]bool{})

	if assets != 100 || liabilities != 0 || len(groups) != 1 {
		t.Fatalf("assets %d, liabilities %d, groups %v", assets, liabilities, groups)
	}
}
