package company

import (
	"context"
	"reflect"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type fakeStore struct{ marked map[int64]bool }

func (f *fakeStore) ListMarked(context.Context, int64) ([]int64, error) {
	var ids []int64
	for id := range f.marked {
		ids = append(ids, id)
	}
	return ids, nil
}

func (f *fakeStore) Mark(_ context.Context, _, accountId int64) error {
	f.marked[accountId] = true
	return nil
}

func (f *fakeStore) Unmark(_ context.Context, _, accountId int64) error {
	delete(f.marked, accountId)
	return nil
}

type fakeAccounts []*models.Account

func (f fakeAccounts) ListAccounts(context.Context, int64) ([]*models.Account, error) { return f, nil }

func TestMarkAccounts(t *testing.T) {
	s := &Service{Store: &fakeStore{marked: map[int64]bool{}}, Accounts: fakeAccounts{
		{AccountId: 1},
		{AccountId: 2},
		{AccountId: 3, ParentAccountId: 2},
		{AccountId: 4, Deleted: true},
	}}
	ctx := context.Background()

	cases := []struct {
		name      string
		accountId int64
		isCompany bool
		wantError bool
		want      []int64
	}{
		{"a parent covers its sub accounts", 2, true, false, []int64{2, 3}},
		{"marking twice changes nothing", 2, true, false, []int64{2, 3}},
		{"a second account", 1, true, false, []int64{1, 2, 3}},
		{"a sub account alone cannot be marked", 3, true, true, []int64{1, 2, 3}},
		{"a deleted account cannot be marked", 4, true, true, []int64{1, 2, 3}},
		{"an account of someone else", 99, true, true, []int64{1, 2, 3}},
		{"unmark", 2, false, false, []int64{1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.Set(ctx, 7, tc.accountId, tc.isCompany); (err != nil) != tc.wantError {
				t.Fatalf("Set error = %v", err)
			}
			got, err := s.AccountIds(ctx, 7)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsPay(t *testing.T) {
	company := ToSet([]int64{1, 2})

	cases := []struct {
		name     string
		from, to int64
		want     bool
	}{
		{"company to personal is pay", 1, 3, true},
		{"between company accounts is not", 1, 2, false},
		{"personal to company is not", 3, 1, false},
		{"between personal accounts is not", 3, 4, false},
	}

	for _, tc := range cases {
		if got := IsPay(company, tc.from, tc.to); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}
