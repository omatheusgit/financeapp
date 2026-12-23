package forecast

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type monthlyPayables struct {
	bills      map[int][]Payable
	overdue    []Payable
	statements map[int][]Payable
}

func (f monthlyPayables) MonthBills(_ context.Context, _ int64, _, month int, _ time.Time, _ *time.Location) ([]Payable, error) {
	return f.bills[month], nil
}

func (f monthlyPayables) OverdueBills(context.Context, int64, int, int, time.Time, *time.Location) ([]Payable, error) {
	return f.overdue, nil
}

func (f monthlyPayables) MonthStatements(_ context.Context, _ int64, _, month int, _ time.Time, _ *time.Location) ([]Payable, error) {
	return f.statements[month], nil
}

func TestUpcoming(t *testing.T) {
	single := models.ACCOUNT_TYPE_SINGLE_ACCOUNT
	due := func(year int, month time.Month, day int) int64 {
		return time.Date(year, month, day, 12, 0, 0, 0, brt).Unix()
	}
	card := func(id, balance int64, name string) *models.Account {
		a := identified(id, account(models.ACCOUNT_CATEGORY_CREDIT_CARD, single, "BRL", balance, false))
		a.Name = name
		return a
	}

	payables := monthlyPayables{
		overdue: []Payable{{Name: "Aluguel", Amount: 1000, DueUnixTime: due(2026, time.November, 5)}},
		bills: map[int][]Payable{
			12: {
				{Name: "Paga", Amount: 1, Paid: true, DueUnixTime: due(2026, time.December, 24)},
				{Name: "Internet", Amount: 2000, DueUnixTime: due(2026, time.December, 26)},
			},
			1: {
				{Name: "Academia", Amount: 3000, DueUnixTime: due(2027, time.January, 7)},
				{Name: "Longe", Amount: 1, DueUnixTime: due(2027, time.January, 8)},
			},
		},
		statements: map[int][]Payable{
			12: {{Name: "Quitado", Amount: 500, DueUnixTime: due(2026, time.December, 10), CardAccountId: 3}},
			1:  {{Name: "Cartão A", Amount: 4000, DueUnixTime: due(2027, time.January, 5), CardAccountId: 2}},
		},
	}
	svc := &Service{
		Accounts: fakeAccounts{accounts: []*models.Account{card(2, -4000, "Cartão A"), card(3, 0, "Quitado"), card(4, -900, "Cartão B")}},
		Bills:    payables,
		Cards:    payables,
	}

	got, err := svc.Upcoming(context.Background(), 7, time.Date(2026, time.December, 23, 22, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	want := []struct {
		name string
		days int
	}{{"Aluguel", -48}, {"Internet", 3}, {"Cartão A", 13}, {"Academia", 15}, {"Cartão B", 0}}

	if len(got.Items) != len(want) {
		t.Fatalf("got %d items, want %d: %+v", len(got.Items), len(want), got.Items)
	}

	for i, w := range want {
		item := got.Items[i]
		if item.Name != w.name || item.DaysUntil != w.days {
			t.Errorf("item %d = %s %d, want %s %d", i, item.Name, item.DaysUntil, w.name, w.days)
		}
	}

	last := got.Items[len(got.Items)-1]
	if last.DueUnixTime != 0 || last.Amount != 900 || last.AccountId != 4 || last.Kind != UpcomingCard {
		t.Errorf("card without due day = %+v", last)
	}
}
