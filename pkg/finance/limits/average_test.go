package limits

import (
	"context"
	"testing"
	"time"
)

type monthSpending map[int]map[int64]int64

func (m monthSpending) ExpenseByCategory(_ context.Context, _ int64, year, month int, _ *time.Location) (map[int64]int64, bool, error) {
	return m[MonthKey(year, month)], false, nil
}

func TestAverage(t *testing.T) {
	cases := []struct {
		name     string
		spending monthSpending
		category int64
		amount   int64
		months   int
	}{
		{"no history", monthSpending{}, 10, 0, 0},
		{"primary adds subcategories over three months, across the year", monthSpending{
			MonthKey(2025, 11): {10: 10000},
			MonthKey(2025, 12): {11: 20000},
			MonthKey(2026, 1):  {12: 30001},
		}, 10, 20000, 3},
		{"empty months are left out", monthSpending{MonthKey(2026, 1): {11: 40000}}, 11, 40000, 1},
		{"a month with other expenses counts as zero", monthSpending{
			MonthKey(2025, 12): {21: 5000},
			MonthKey(2026, 1):  {11: 40000},
		}, 11, 20000, 2},
		{"current month is ignored", monthSpending{MonthKey(2026, 2): {10: 99999}}, 10, 0, 0},
	}

	for _, c := range cases {
		s := &Service{Categories: fakeCategories{}, Spending: c.spending}
		got, err := s.Average(context.Background(), 7, c.category, 2026, 2, time.UTC)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.Amount != c.amount || got.Months != c.months {
			t.Errorf("%s: got %+v, want amount %d months %d", c.name, *got, c.amount, c.months)
		}
	}
}

func TestAverageRejectsOtherUsersCategory(t *testing.T) {
	s := &Service{Categories: fakeCategories{}, Spending: monthSpending{}}
	if _, err := s.Average(context.Background(), 7, 30, 2026, 2, time.UTC); err == nil {
		t.Fatal("category of another user must be rejected")
	}
}
