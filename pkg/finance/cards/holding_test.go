package cards

import (
	"context"
	"testing"
	"time"
)

func TestStatementHolding(t *testing.T) {
	tests := []struct {
		name                string
		closingDay, dueDay  int
		at                  time.Time
		wantYear, wantMonth int
		wantWithoutSettings bool
	}{
		{name: "closes and is due in the same month", closingDay: 5, dueDay: 15, at: date(2026, 3, 5), wantYear: 2026, wantMonth: 3},
		{name: "after closing goes to the next month", closingDay: 5, dueDay: 15, at: date(2026, 3, 6), wantYear: 2026, wantMonth: 4},
		{name: "due in the month after closing", closingDay: 25, dueDay: 5, at: date(2026, 3, 10), wantYear: 2026, wantMonth: 4},
		{name: "two months ahead across the year", closingDay: 25, dueDay: 5, at: date(2026, 12, 26), wantYear: 2027, wantMonth: 2},
		{name: "no settings", at: date(2026, 3, 10), wantWithoutSettings: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, store := newService()
			store.settings = map[int64]*Settings{}
			if !tt.wantWithoutSettings {
				store.settings[10] = &Settings{AccountId: 10, Uid: 1, ClosingDay: tt.closingDay, DueDay: tt.dueDay}
			}

			view, err := service.StatementHolding(context.Background(), 1, 10, tt.at, tt.at)
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantWithoutSettings {
				if view != nil {
					t.Fatalf("got %+v, want nil", view)
				}
				return
			}
			if view == nil || view.Year != tt.wantYear || view.Month != tt.wantMonth {
				t.Fatalf("got %+v, want %d-%02d", view, tt.wantYear, tt.wantMonth)
			}
		})
	}
}
