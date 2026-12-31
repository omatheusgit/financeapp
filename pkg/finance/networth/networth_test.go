package networth

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/investments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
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

type listAccounts []*models.Account

func (l listAccounts) ListAccounts(context.Context, int64) ([]*models.Account, error) { return l, nil }

func (listAccounts) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

type fakeBoxes []savings.BoxView

func (f fakeBoxes) ListBoxes(context.Context, int64, time.Time) ([]savings.BoxView, error) {
	return f, nil
}

type fakeHoldings []*investments.Holding

func (f fakeHoldings) NotWithdrawable(ctx context.Context, uid int64, now time.Time) (map[int64]bool, error) {
	return (&investments.Service{Store: holdingStore{holdings: f}}).NotWithdrawable(ctx, uid, now)
}

type holdingStore struct {
	investments.Store
	holdings []*investments.Holding
}

func (s holdingStore) List(context.Context, int64) ([]*investments.Holding, error) {
	return s.holdings, nil
}

func holding(id int64, holdingType, liquidity, maturity string) *investments.Holding {
	return &investments.Holding{AccountId: id, Details: investments.Details{Type: holdingType, Liquidity: liquidity, MaturityDate: maturity}}
}

func box(id, balance int64, rule, maturity string, liquidityDays int, w savings.Withdrawal) savings.BoxView {
	return savings.BoxView{Box: &savings.Box{AccountId: id, RedeemRule: rule, MaturityDate: maturity, LiquidityDays: liquidityDays}, Balance: balance, Withdrawal: w}
}

func TestSummarySplitsAvailableAndLocked(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	account := func(id int64, category models.AccountCategory, currency string, balance int64, hidden bool) *models.Account {
		a := acc(category, single, currency, balance, hidden)
		a.AccountId = id
		return a
	}
	invest := func(id, balance int64) *models.Account {
		return account(id, models.ACCOUNT_CATEGORY_INVESTMENT, "BRL", balance, false)
	}
	jar := func(id, balance int64) *models.Account {
		return account(id, models.ACCOUNT_CATEGORY_SAVINGS_BOX, "BRL", balance, false)
	}

	accounts := listAccounts{
		account(1, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "BRL", 100000, false),
		account(2, models.ACCOUNT_CATEGORY_CREDIT_CARD, "BRL", -30000, false),
		invest(3, 1000),  // daily CDB: available
		invest(4, 2000),  // daily FII: oscillates
		invest(5, 4000),  // daily ETF: oscillates
		invest(6, 8000),  // at maturity, in the future
		invest(7, 16000), // unknown liquidity
		invest(8, 32000), // at maturity, reached today
		invest(9, 64000), // investment account without a holding: ordinary
		jar(10, 100),     // no rule informed
		jar(11, 200),     // daily
		jar(12, 400),     // maturity in the future
		jar(13, 800),     // grace, part released
		jar(14, 1600),    // grace over
		jar(15, 3200),    // two days to arrive
		jar(16, 6400),    // one day to arrive
		account(17, models.ACCOUNT_CATEGORY_INVESTMENT, "BRL", 999999, true), // hidden
		account(18, models.ACCOUNT_CATEGORY_INVESTMENT, "USD", 500, false),   // other currency
	}
	svc := &Service{Accounts: accounts, History: fakeHistory{},
		Holdings: fakeHoldings{
			holding(3, investments.TypeCdb, investments.LiquidityDaily, "2030-01-01"),
			holding(4, investments.TypeFii, investments.LiquidityDaily, ""),
			holding(5, investments.TypeEtf, investments.LiquidityDaily, ""),
			holding(6, investments.TypeLciLca, investments.LiquidityAtMaturity, "2027-01-01"),
			holding(7, investments.TypeOther, investments.LiquidityUnknown, ""),
			holding(8, investments.TypeTreasury, investments.LiquidityAtMaturity, "2026-12-21"),
			holding(17, investments.TypeFii, investments.LiquidityUnknown, ""),
			holding(18, investments.TypeEtf, investments.LiquidityUnknown, ""),
		},
		Boxes: fakeBoxes{
			box(10, 100, savings.RedeemUnknown, "", 0, savings.Withdrawal{Rule: savings.RedeemUnknown, Net: 100}),
			box(11, 200, savings.RedeemDaily, "", 0, savings.Withdrawal{Rule: savings.RedeemDaily, Net: 190, Iof: 10, Available: 190}),
			box(12, 400, savings.RedeemMaturity, "2027-01-01", 0, savings.Withdrawal{Rule: savings.RedeemMaturity, Net: 390, Locked: 390, LockedRecorded: 400}),
			box(13, 800, savings.RedeemGrace, "", 0, savings.Withdrawal{Rule: savings.RedeemGrace, Net: 800, Locked: 500, Available: 300, LockedRecorded: 500}),
			box(14, 1600, savings.RedeemGrace, "", 0, savings.Withdrawal{Rule: savings.RedeemGrace, Net: 1590, Available: 1590}),
			box(15, 3200, savings.RedeemDaily, "", 2, savings.Withdrawal{Rule: savings.RedeemDaily, Net: 3200, Available: 3200}),
			box(16, 6400, savings.RedeemDaily, "", 1, savings.Withdrawal{Rule: savings.RedeemDaily, Net: 6400, Available: 6400}),
		},
	}
	now := time.Date(2026, time.December, 21, 9, 0, 0, 0, brt)

	got, err := svc.Summary(context.Background(), 7, 1, now, brt)
	if err != nil {
		t.Fatal(err)
	}

	without, err := (&Service{Accounts: accounts, History: fakeHistory{}}).Summary(context.Background(), 7, 1, now, brt)
	if err != nil {
		t.Fatal(err)
	}

	const locked = 2000 + 4000 + 8000 + 16000 + 400 + 500 + 3200
	if got.NetWorth != without.NetWorth || got.Locked != locked || got.Available+got.Locked != got.NetWorth {
		t.Fatalf("net worth %d (was %d) locked %d, want %d, available %d", got.NetWorth, without.NetWorth, got.Locked, locked, got.Available)
	}
	if without.Locked != 0 || without.Available != without.NetWorth {
		t.Fatalf("without modules: %+v", without)
	}

	// The other currency is detailed but stays out of the sum, like its balance.
	last := got.LockedAccounts[len(got.LockedAccounts)-1]
	if len(got.LockedAccounts) != 8 || last != (Locked{AccountId: 18, Currency: "USD", Amount: 500}) {
		t.Fatalf("locked accounts %+v", got.LockedAccounts)
	}
}
