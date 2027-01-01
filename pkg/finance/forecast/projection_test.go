package forecast

import (
	"context"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestBuildProjection(t *testing.T) {
	// Average income 5000,00 and expense 4000,00; commitments 1500,00 a month, so the variable
	// estimate is 2500,00. Current month: 10 of 30 days left, 3000,00 already received.
	months, variable := BuildProjection(ProjectionInput{
		Start: 100000, AvgIncome: 500000, AvgExpense: 400000, IncomeSoFar: 300000, DaysLeft: 10, DaysInMonth: 30,
		Dues: []Due{
			{Year: 2026, Month: 12, Bills: 100000, Installments: 50000},
			{Year: 2027, Month: 1, Bills: 100000, Statements: 50000},
		},
	})

	if variable != 250000 || len(months) != 2 {
		t.Fatalf("variable %d months %d", variable, len(months))
	}

	// Dec: income 2000,00 - 1500,00 - variable 2500,00*10/30 (833,33) = -333,33 -> 1000,00-333,33 = 666,67.
	dec := months[0]
	if dec.Income != 200000 || dec.Variable != 83333 || dec.Net != 200000-150000-83333 || dec.EndBalance != 100000+dec.Net {
		t.Fatalf("december: %+v", dec)
	}

	jan := months[1]
	if jan.Income != 500000 || jan.Variable != 250000 || jan.Net != 500000-150000-250000 || jan.EndBalance != dec.EndBalance+jan.Net {
		t.Fatalf("january: %+v", jan)
	}
}

func TestBuildProjectionNoHistoryAndFloors(t *testing.T) {
	months, variable := BuildProjection(ProjectionInput{
		Start: 10000, IncomeSoFar: 999, DaysLeft: 5, DaysInMonth: 31,
		Dues: []Due{{Year: 2026, Month: 12, Bills: 4000}, {Year: 2027, Month: 1, Bills: 4000}},
	})

	if variable != 0 || months[0].Income != 0 || months[1].EndBalance != 2000 {
		t.Fatalf("variable %d months %+v", variable, months)
	}

	if got, v := BuildProjection(ProjectionInput{}); len(got) != 0 || v != 0 {
		t.Fatalf("empty input: %+v", got)
	}
}

type fakeHistory struct{ byMonth map[int]MonthTotals }

func (f fakeHistory) MonthTotals(_ context.Context, _ int64, year, month int, _ string, _ *time.Location) (MonthTotals, error) {
	return f.byMonth[year*100+month], nil
}

func TestProjectionService(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 100000, false),
		}},
		Bills: fakePayables{items: []Payable{{Amount: 20000}, {Amount: 9000, Paid: true}}},
		Cards: fakePayables{},
		History: fakeHistory{byMonth: map[int]MonthTotals{
			202611: {Income: 400000, Expense: 300000},
			202610: {Income: 600000, Expense: 340000},
			// September has no entries and is not counted.
			202612: {Income: 400000},
		}},
	}

	got, err := svc.Projection(context.Background(), 7, 3, time.Date(2026, time.December, 21, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if !got.HasHistory || got.AverageIncome != 500000 || got.AverageExpense != 320000 || got.StartBalance != 100000 || len(got.Months) != 3 {
		t.Fatalf("unexpected projection %+v", got)
	}

	if got.Months[0].Bills != 20000 || got.Months[0].Income != 100000 || got.Months[2].Year != 2027 || got.Months[2].Month != 2 {
		t.Fatalf("months: %+v", got.Months)
	}
}

func TestProjectionFirstMonthUsesIncomeReceived(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{},
		Bills:    fakePayables{},
		Cards:    fakePayables{},
		History:  fakeHistory{byMonth: map[int]MonthTotals{202612: {Income: 520000}}},
	}

	got, err := svc.Projection(context.Background(), 7, 2, time.Date(2026, time.December, 21, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if got.AverageIncome != 520000 || got.Months[0].Income != 0 || got.Months[1].Income != 520000 {
		t.Fatalf("unexpected projection %+v", got)
	}
}

func TestProjectionStartsFromMoneyToSpendAndPaysOverdue(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			identified(1, account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 100000, false)),
			identified(2, account(models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 900000, false)),
		}},
		Bills: fakeBills{overdue: []Payable{{AccountId: 1, Amount: 7000}}},
		Cards: fakePayables{},
	}

	got, err := svc.Projection(context.Background(), 7, 2, time.Date(2026, time.December, 23, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if got.StartBalance != 100000 || got.Months[0].Bills != 7000 || got.Months[1].Bills != 0 || got.Months[1].EndBalance != 93000 {
		t.Fatalf("unexpected projection %+v", got)
	}
}

type fakeUnscheduledCards struct {
	fakePayables
	ids []int64
}

func (f fakeUnscheduledCards) UnscheduledCardIds(context.Context, int64, time.Time, *time.Location) ([]int64, error) {
	return f.ids, nil
}

func TestProjectionCountsCardsWithoutDueDay(t *testing.T) {
	card := account(models.ACCOUNT_CATEGORY_CREDIT_CARD, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", -50000, false)
	card.AccountId = 7
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{
			account(models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", 100000, false),
			card,
		}},
		Bills: fakePayables{},
		Cards: fakeUnscheduledCards{ids: []int64{7}},
	}

	result, err := svc.Projection(context.Background(), 1, 3, time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC), time.UTC)
	if err != nil {
		t.Fatal(err)
	}

	if result.UnscheduledCardDebt != 50000 || result.Months[0].Statements != 50000 || result.Months[0].EndBalance != 50000 {
		t.Fatalf("unexpected first month %+v", result)
	}

	if result.Months[1].Statements != 0 || result.Months[2].EndBalance != 50000 {
		t.Fatalf("the debt is paid once %+v", result.Months)
	}
}

func TestCardInstallmentPayables(t *testing.T) {
	// closes on the 10th, due on the 17th: the statement of February holds 11/01 to 10/02
	card := func(statement *cards.StatementView) []*cards.CardView {
		return []*cards.CardView{{AccountId: 3, Currency: "BRL", Configured: true, ClosingDay: 10, DueDay: 17, Statement: statement}}
	}
	plans := []*installments.Plan{{PlanId: 1, AccountId: 3, TotalAmount: 400000, Count: 10, NextDueYear: 2027, NextDueMonth: 1, DueDay: 5, TimezoneUtcOffset: -180}}

	cases := []struct {
		name      string
		statement *cards.StatementView
		created   []int
		want      int64
	}{
		{"pending one enters its statement", &cards.StatementView{}, []int{1}, 40000},
		{"generated one is already in it", &cards.StatementView{}, []int{1, 2}, 0},
		{"paid statement takes nothing", &cards.StatementView{Status: cards.StatusPaid}, []int{1}, 0},
		{"informed total holds it", &cards.StatementView{DeclaredTotal: 90000, DeclaredAmount: 90000}, []int{1}, 0},
		{"informed total holds part of it", &cards.StatementView{DeclaredTotal: 90000, DeclaredAmount: 15000}, []int{1}, 25000},
	}

	for _, c := range cases {
		got, err := CardInstallmentPayables(card(c.statement), plans, map[int64][]int{1: c.created}, 2027, 2, brt, nil)
		if err != nil {
			t.Fatal(err)
		}

		var total int64
		for _, p := range got {
			total += p.Amount
		}

		if total != c.want {
			t.Fatalf("%s: got %d, want %d", c.name, total, c.want)
		}
	}
}

type monthCards map[int]Payable

func (m monthCards) MonthStatements(_ context.Context, _ int64, year, month int, _ time.Time, _ *time.Location) ([]Payable, error) {
	if p, ok := m[year*100+month]; ok {
		return []Payable{p}, nil
	}

	return nil, nil
}

func TestProjectionPaysLateStatements(t *testing.T) {
	// 640 late from October, 900 due in February, 1540 owed in all
	for _, c := range []struct{ balance, want int64 }{{-154000, 64000}, {-90000, 0}} {
		svc := &Service{
			Accounts: fakeAccounts{accounts: []*models.Account{
				identified(3, account(models.ACCOUNT_CATEGORY_CREDIT_CARD, models.ACCOUNT_TYPE_SINGLE_ACCOUNT, "BRL", c.balance, false)),
			}},
			Bills: fakePayables{},
			Cards: monthCards{
				202610: {AccountId: 3, CardAccountId: 3, Amount: 64000},
				202702: {AccountId: 3, CardAccountId: 3, Amount: 90000},
			},
		}

		got, err := svc.Projection(context.Background(), 7, 3, time.Date(2027, time.January, 20, 9, 0, 0, 0, brt), brt)
		if err != nil {
			t.Fatal(err)
		}

		if got.Months[0].Bills != c.want || got.Months[1].Statements != 90000 {
			t.Fatalf("balance %d: %+v", c.balance, got.Months)
		}
	}
}

func TestProjectionFirstMonthAlsoRepeatsSpending(t *testing.T) {
	svc := &Service{
		Accounts: fakeAccounts{},
		Bills:    fakePayables{},
		Cards:    fakePayables{},
		History:  fakeHistory{byMonth: map[int]MonthTotals{202612: {Income: 520000, Expense: 300000}}},
	}

	got, err := svc.Projection(context.Background(), 7, 2, time.Date(2026, time.December, 21, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	if got.AverageExpense != 300000 || got.Months[1].Variable != 300000 {
		t.Fatalf("unexpected projection %+v", got)
	}
}

// What is paid for other people is left out of the average expense, so it must not count as the
// user's own commitment either.
func TestBuildProjectionOthersShare(t *testing.T) {
	in := ProjectionInput{AvgExpense: 300000, DaysInMonth: 31, DaysLeft: 31,
		Dues: []Due{{Year: 2027, Month: 1, Statements: 150000, Others: 50000}}}

	months, variable := BuildProjection(in)

	if variable != 200000 {
		t.Fatalf("variable %d", variable)
	}

	// the whole statement still leaves the accounts
	if months[0].Statements != 150000 || months[0].Net != -350000 {
		t.Fatalf("month %+v", months[0])
	}
}

func TestSumOthers(t *testing.T) {
	items := []Payable{
		{AccountId: 1, Amount: 1000, Others: 400},
		{AccountId: 2, Amount: 1000, Others: 400},
		{AccountId: 3, Amount: 100, Others: 400},
		{AccountId: 4, Amount: 1000, Others: 400, Paid: true},
		{AccountId: 5, Amount: 1000, Others: 400, Currency: "USD"},
	}

	if got := SumOthers(items, map[int64]bool{2: true}, "BRL"); got != 500 {
		t.Fatalf("got %d", got)
	}
}

func TestCardInstallmentPayablesOthersShare(t *testing.T) {
	list := []*cards.CardView{{AccountId: 3, Currency: "BRL", Configured: true, ClosingDay: 10, DueDay: 17}}
	plans := []*installments.Plan{{PlanId: 1, AccountId: 3, TotalAmount: 400000, Count: 10, NextDueYear: 2027, NextDueMonth: 1, DueDay: 5, TimezoneUtcOffset: -180}}

	got, err := CardInstallmentPayables(list, plans, map[int64][]int{1: {1}}, 2027, 2, brt,
		func(*installments.Plan, int, int64) (int64, error) { return 15000, nil })

	if err != nil || len(got) != 1 || got[0].Amount != 40000 || got[0].Others != 15000 {
		t.Fatalf("got %+v %v", got, err)
	}
}
