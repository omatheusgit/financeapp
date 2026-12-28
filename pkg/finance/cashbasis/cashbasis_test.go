package cashbasis

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

var brt = time.FixedZone("BRT", -3*3600)

func at(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 12, 0, 0, 0, brt).Unix() }

// Card 9 closes on the 25th and is due on the 5th, so a purchase on 10/12 is due 05/01 and a
// purchase on 28/12 (after closing) is due 05/02.
var settings = map[int64]*cards.Settings{9: {AccountId: 9, ClosingDay: 25, DueDay: 5}}

func TestDueMonth(t *testing.T) {
	cases := []struct {
		day         time.Time
		year, month int
		ok          bool
	}{
		{time.Date(2026, 12, 10, 12, 0, 0, 0, brt), 2027, 1, true},
		{time.Date(2026, 12, 25, 12, 0, 0, 0, brt), 2027, 1, true}, // closing day is still in
		{time.Date(2026, 12, 26, 12, 0, 0, 0, brt), 2027, 2, true},
		{time.Date(2026, 11, 28, 12, 0, 0, 0, brt), 2027, 1, true},
	}

	for _, c := range cases {
		y, m, ok := dueMonth(c.day, settings[9], brt)
		if y != c.year || m != c.month || ok != c.ok {
			t.Errorf("%v: got %d-%d %v, want %d-%d", c.day, y, m, ok, c.year, c.month)
		}
	}

	if _, _, ok := dueMonth(time.Now(), nil, brt); ok {
		t.Error("no settings must not be ok")
	}
}

func TestBuild(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, brt)
	to := time.Date(2027, 1, 1, 0, 0, 0, 0, brt)
	months, unconfigured := Build([]Entry{
		{Time: at(2026, 11, 10), Amount: 1000, AccountId: 1},             // cash account: same month
		{Time: at(2026, 12, 10), Amount: 5000, AccountId: 9, Card: true}, // due 05/01
		{Time: at(2026, 12, 28), Amount: 700, AccountId: 9, Card: true},  // due 05/02, outside the window
		{Time: at(2026, 12, 12), Amount: 300, AccountId: 8, Card: true},  // card without settings
	}, settings, from, to, brt)

	if len(months) != 3 || unconfigured != 1 {
		t.Fatalf("months %d unconfigured %d", len(months), unconfigured)
	}

	nov, dec, jan := months[0], months[1], months[2]
	if nov.Accrual != 1000 || nov.Cash != 1000 {
		t.Errorf("november %+v", nov)
	}

	if dec.Accrual != 6000 || dec.Cash != 300 {
		t.Errorf("december %+v", dec)
	}

	if jan.Accrual != 0 || jan.Cash != 5000 {
		t.Errorf("january %+v", jan)
	}
}

type fakeSource struct{ entries []Entry }

func (f fakeSource) Expenses(context.Context, int64, time.Time, time.Time) ([]Entry, string, error) {
	return f.entries, "BRL", nil
}

func (fakeSource) CardSettings(context.Context, int64) (map[int64]*cards.Settings, error) {
	return settings, nil
}

func TestCompare(t *testing.T) {
	svc := &Service{Source: fakeSource{entries: []Entry{{Time: at(2026, 12, 10), Amount: 5000, AccountId: 9, Card: true}}}}
	got, err := svc.Compare(context.Background(), 7, 3, time.Date(2026, 12, 21, 9, 0, 0, 0, brt), brt)
	if err != nil {
		t.Fatal(err)
	}

	// Months: October, November, December and the next one (January).
	if len(got.Months) != 4 || got.Months[3].Year != 2027 || got.Months[3].Cash != 5000 || got.Months[2].Accrual != 5000 {
		t.Fatalf("%+v", got.Months)
	}
}

func TestToEntriesLeavesTheCompanyOut(t *testing.T) {
	transactions := []*models.Transaction{{AccountId: 1, Amount: 100}, {AccountId: 2, Amount: 200}, {AccountId: 3, Amount: 300}}

	entries := toEntries(transactions, map[int64]bool{1: true, 2: true}, map[int64]bool{}, map[int64]bool{2: true})

	if len(entries) != 1 || entries[0].AccountId != 1 || entries[0].Amount != 100 {
		t.Fatalf("got %+v", entries)
	}
}
