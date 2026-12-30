package forecast

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// expenseHistory holds the expense of each month, keyed by the month number of 2026.
type expenseHistory map[int]int64

func (h expenseHistory) MonthTotals(_ context.Context, _ int64, _, month int, _ string, _ *time.Location) (MonthTotals, error) {
	return MonthTotals{Expense: h[month]}, nil
}

type currencyOnly struct{}

func (currencyOnly) ListAccounts(context.Context, int64) ([]*models.Account, error) { return nil, nil }

func (currencyOnly) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

func TestExpenseAverage(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		history expenseHistory
		want    ExpenseAverage
	}{
		{name: "three closed months", history: expenseHistory{3: 100, 4: 200, 5: 301, 6: 900}, want: ExpenseAverage{Amount: 200, Confirmed: true}},
		{name: "two closed months", history: expenseHistory{4: 200, 5: 400}, want: ExpenseAverage{Amount: 300}},
		{name: "older months do not count", history: expenseHistory{2: 900, 5: 400}, want: ExpenseAverage{Amount: 400}},
		{name: "only the current month", history: expenseHistory{6: 700}, want: ExpenseAverage{Amount: 700}},
		{name: "nothing", history: expenseHistory{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &Service{Accounts: currencyOnly{}, History: tt.history}
			got, err := service.ExpenseAverage(context.Background(), 1, now, time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
