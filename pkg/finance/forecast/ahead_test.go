package forecast

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestToSave(t *testing.T) {
	tests := []struct {
		name                     string
		target, saved, scheduled int64
		want                     int64
	}{
		{"no target", 0, 0, 0, 0},
		{"nothing saved yet", 50000, 0, 0, 50000},
		{"partly saved", 50000, 20000, 0, 30000},
		{"saved more than the target", 50000, 80000, 0, 0},
		{"a bigger scheduled transfer", 50000, 0, 70000, 70000},
		{"scheduled transfer without target", 0, 0, 10000, 10000},
		{"scheduled transfer covers the rest", 50000, 40000, 10000, 10000},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, ToSave(test.target, test.saved, test.scheduled))
		})
	}
}

type fakeAhead struct {
	scheduled, transfers []Movement
	target               int64
}

func (f fakeAhead) PendingScheduled(context.Context, int64, time.Time, *time.Location) ([]Movement, error) {
	return f.scheduled, nil
}

func (f fakeAhead) MonthTransfers(context.Context, int64, int, int, *time.Location) ([]Movement, error) {
	return f.transfers, nil
}

func (f fakeAhead) SavingTarget(context.Context, int64) (int64, error) { return f.target, nil }

func (f fakeAhead) SetSavingTarget(context.Context, int64, int64) error { return nil }

func TestMonthAhead(t *testing.T) {
	account := func(id int64, category models.AccountCategory, currency string) *models.Account {
		return &models.Account{AccountId: id, Category: category, Currency: currency, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}
	}

	accounts := []*models.Account{
		account(1, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "BRL"),
		account(2, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, "BRL"),
		account(3, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "BRL"), // company
		account(4, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "BRL"), // savings box
		account(5, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "USD"),
		account(6, models.ACCOUNT_CATEGORY_RECEIVABLES, "BRL"),
	}

	income := func(to, amount int64) Movement {
		return Movement{Type: models.TRANSACTION_TYPE_INCOME, AccountId: to, Amount: amount}
	}
	transfer := func(from, to, amount int64) Movement {
		return Movement{Type: models.TRANSACTION_TYPE_TRANSFER, AccountId: from, ToId: to, Amount: amount}
	}

	tests := []struct {
		name  string
		input fakeAhead
		want  monthAhead
	}{
		{"salary still to come", fakeAhead{scheduled: []Movement{income(1, 300000)}},
			monthAhead{incoming: 300000, hasSchedule: true}},
		{"salary already received this month", fakeAhead{scheduled: []Movement{income(1, 0)}},
			monthAhead{hasSchedule: true}},
		{"company pays the user", fakeAhead{scheduled: []Movement{transfer(3, 1, 200000)}},
			monthAhead{incoming: 200000, hasSchedule: true}},
		{"company, savings, box, receivable and foreign income do not count",
			fakeAhead{scheduled: []Movement{income(3, 1), income(2, 2), income(4, 3), income(6, 4), income(5, 5)}},
			monthAhead{}},
		{"target minus what was saved", fakeAhead{target: 50000, transfers: []Movement{transfer(1, 2, 30000), transfer(1, 4, 5000), transfer(4, 1, 10000)}},
			monthAhead{target: 50000, saved: 25000, toSave: 25000}},
		{"taking savings out does not raise the target", fakeAhead{target: 50000, transfers: []Movement{transfer(2, 1, 90000)}},
			monthAhead{target: 50000, toSave: 50000}},
		{"company and lending are not saving", fakeAhead{target: 50000, transfers: []Movement{transfer(3, 2, 1000), transfer(1, 6, 1000)}},
			monthAhead{target: 50000, toSave: 50000}},
		{"scheduled transfer to savings", fakeAhead{scheduled: []Movement{transfer(1, 2, 70000)}},
			monthAhead{toSave: 70000}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := &Service{Boxes: fakeAheadBoxes{4}, Company: fakeAheadCompany{3}, Scheduled: test.input, Transfers: test.input, Targets: test.input}
			leftOut, err := s.leftOut(context.Background(), 1, accounts)
			assert.NoError(t, err)

			got, err := s.monthAhead(context.Background(), 1, accounts, leftOut, "BRL", map[string]bool{}, time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC), time.UTC)
			assert.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

type fakeAheadBoxes []int64

func (f fakeAheadBoxes) BoxAccountIds(context.Context, int64) ([]int64, error) { return f, nil }

type fakeAheadCompany []int64

func (f fakeAheadCompany) AccountIds(context.Context, int64) ([]int64, error) { return f, nil }
