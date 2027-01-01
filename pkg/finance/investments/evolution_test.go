package investments

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// weekdays is a CDI of rateE8 on every Monday to Friday of the period.
func weekdays(from, to string, rateE8 int64) []rates.Rate {
	start, _ := time.Parse(rates.DateLayout, from)
	var out []rates.Rate
	for d := start; d.Format(rates.DateLayout) <= to; d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			out = append(out, rates.Rate{RateDate: d.Format(rates.DateLayout), ValueE8: rateE8})
		}
	}
	return out
}

func show(v *int64) int64 {
	if v == nil {
		return -1
	}
	return *v
}

func TestCdiAt(t *testing.T) {
	onePercent := weekdays("2027-03-01", "2027-03-31", rates.Scale) // 1% a business day
	cases := []struct {
		name  string
		flows []dated
		cdi   []rates.Rate
		day   string
		want  int64 // -1 is null
	}{
		{"no money", nil, nil, "2027-03-10", 0},
		{"put in today, no rate needed", []dated{{"2027-03-10", 10000}}, nil, "2027-03-10", 10000},
		// Monday and Tuesday earn: 100.00 x 1.01 x 1.01.
		{"two business days", []dated{{"2027-03-01", 10000}}, onePercent, "2027-03-03", 10201},
		{"weekend earns nothing", []dated{{"2027-03-06", 10000}}, onePercent, "2027-03-08", 10000},
		// 102.01 - 50.00 = 52.01, then one more day: 52.5301.
		{"redemption", []dated{{"2027-03-01", 10000}, {"2027-03-03", -5000}}, onePercent, "2027-03-04", 5253},
		{"never below zero", []dated{{"2027-03-01", 10000}, {"2027-03-02", -20000}, {"2027-03-03", 10000}}, onePercent, "2027-03-04", 10100},
		{"before the stored history", []dated{{"2027-02-01", 10000}}, onePercent, "2027-03-04", -1},
		{"history stops too early", []dated{{"2027-03-01", 10000}}, onePercent, "2027-04-15", -1},
		{"hole in the history", []dated{{"2027-03-01", 10000}}, append(weekdays("2027-03-01", "2027-03-05", 0), weekdays("2027-03-22", "2027-03-31", 0)...), "2027-03-31", -1},
		{"no rates at all", []dated{{"2027-03-01", 10000}}, nil, "2027-03-31", -1},
	}
	for _, tc := range cases {
		if got := show(cdiAt(tc.flows, tc.cdi, tc.day)); got != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestIpcaAt(t *testing.T) {
	ipca := map[string]int64{"2027-01": 50_000_000, "2027-02": rates.Scale, "2027-03": 2 * rates.Scale, "2027-04": -rates.Scale}
	flows := []dated{{"2027-01-15", 10000}}
	cases := []struct {
		name           string
		flows          []dated
		day, current   string
		want           int64
		partial        bool
		missingPending string
	}{
		{"month of the money is not corrected", flows, "2027-01-31", "2027-06", 10000, false, "2027-05"},
		// 100.00 x 1.01 x 1.02
		{"two whole months", flows, "2027-03-31", "2027-06", 10302, false, "2027-05"},
		{"current month does not count", flows, "2027-03-20", "2027-03", 10100, false, "2027-02"},
		// 103.02 x 0.99 = 101.9898
		{"deflation", flows, "2027-04-30", "2027-06", 10199, false, "2027-05"},
		{"pending month", flows, "2027-05-31", "2027-06", 10199, true, "2027-05"},
		{"older month missing", flows, "2027-06-30", "2027-08", -1, false, "2027-07"},
		// 101.00 - 101.00, then new money that no whole month has passed over.
		{"never below zero", []dated{{"2027-01-15", 10000}, {"2027-02-10", -30000}, {"2027-03-05", 500}}, "2027-03-31", "2027-06", 500, false, "2027-05"},
		{"before the money", flows, "2026-12-31", "2027-06", 0, false, "2027-05"},
	}
	for _, tc := range cases {
		got, partial := ipcaAt(tc.flows, ipca, tc.day, tc.current, tc.missingPending)
		if show(got) != tc.want || partial != tc.partial {
			t.Errorf("%s: %d %v, want %d %v", tc.name, show(got), partial, tc.want, tc.partial)
		}
	}
}

func unix(day string) int64 {
	t, _ := time.ParseInLocation(rates.DateLayout, day, brt)
	return t.Add(12 * time.Hour).Unix()
}

func row(kind models.TransactionDbType, day string, amount int64) *models.Transaction {
	return &models.Transaction{AccountId: 1, Type: kind, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(unix(day)),
		Amount: amount, RelatedAccountAmount: amount}
}

func TestHoldingHistory(t *testing.T) {
	revalued := int64(2000)
	modify, in, out := models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, models.TRANSACTION_DB_TYPE_TRANSFER_IN, models.TRANSACTION_DB_TYPE_TRANSFER_OUT
	cases := []struct {
		name         string
		transactions []*models.Transaction
		events       []*Event
		day          string
		value        int64 // -1 is unknown
		invested     int64
	}{
		// The balance modification is dated before the transfer and holds the June yield.
		{"a later yield stays out (#638)", []*models.Transaction{row(modify, "2027-01-01", 5000), row(in, "2027-03-10", 100000)},
			[]*Event{{Kind: EventValue, Amount: 5000, UnixTime: unix("2027-06-10")}}, "2027-03-31", 100000, 100000},
		{"the yield counts from its day", []*models.Transaction{row(modify, "2027-01-01", 5000), row(in, "2027-03-10", 100000)},
			[]*Event{{Kind: EventValue, Amount: 5000, UnixTime: unix("2027-06-10")}}, "2027-06-30", 105000, 100000},
		{"outside money redeemed", []*models.Transaction{row(modify, "2027-01-10", 0)},
			[]*Event{{Kind: EventOpening, Amount: 100000, External: true, UnixTime: unix("2027-01-10")},
				{Kind: EventRedeem, Amount: 100000, External: true, UnixTime: unix("2027-02-10")}}, "2027-01-31", 100000, 100000},
		{"redemption of more than invested", []*models.Transaction{row(in, "2027-01-10", 1000), row(out, "2027-02-10", 1500), row(modify, "2027-01-01", 500)},
			[]*Event{{Kind: EventValue, Amount: 500, UnixTime: unix("2027-03-01")}}, "2027-02-28", 0, 0},
		{"value only noted", []*models.Transaction{row(modify, "2027-05-05", 7000)},
			[]*Event{{Kind: EventOpening, Amount: 7000, External: true, UnixTime: unix("2027-05-05")}}, "2027-04-30", 0, 0},
		{"priced trade with its revaluation", []*models.Transaction{row(modify, "2027-01-10", 7000)},
			[]*Event{{Kind: EventOpening, Amount: 10000, External: true, UnixTime: unix("2027-01-10")},
				{Kind: EventRedeem, Amount: 5000, External: true, Priced: true, CostAmount: 5000, RevaluedAmount: &revalued, UnixTime: unix("2027-03-10")}}, "2027-02-28", 10000, 10000},
		{"priced trade without it is unknown before", []*models.Transaction{row(modify, "2027-01-10", 7000)},
			[]*Event{{Kind: EventOpening, Amount: 10000, External: true, UnixTime: unix("2027-01-10")},
				{Kind: EventRedeem, Amount: 5000, External: true, Priced: true, CostAmount: 5000, UnixTime: unix("2027-03-10")}}, "2027-02-28", -1, 10000},
	}
	for _, tc := range cases {
		h := holdingHistory(tc.transactions, 1, tc.events, brt)
		value := max(0, sum(h.value, tc.day))
		if tc.day < h.unknownBefore {
			value = -1
		}
		if value != tc.value || h.invested(tc.day) != tc.invested {
			t.Errorf("%s: value %d invested %d, want %d %d", tc.name, value, h.invested(tc.day), tc.value, tc.invested)
		}
	}
}

func TestBoxHistory(t *testing.T) {
	h := boxHistory([]savings.Movement{
		{UnixTime: unix("2027-01-10"), Kind: savings.MovementDeposit, Amount: 10000},
		{UnixTime: unix("2027-02-10"), Kind: savings.MovementYield, Amount: 100},
		{UnixTime: unix("2027-03-10"), Kind: savings.MovementWithdrawal, Amount: -10100},
	}, brt)
	if sum(h.value, "2027-02-28") != 10100 || h.invested("2027-02-28") != 10000 || sum(h.value, "2027-03-31") != 0 || h.invested("2027-03-31") != 0 {
		t.Fatalf("value or invested: %+v", h.value)
	}
	if len(h.money) != 2 {
		t.Fatalf("a yield is not money put in: %+v", h.money)
	}
}

type fakeEvolution struct {
	boxes     []savings.BoxView
	movements map[int64][]savings.Movement
	company   []int64
	cdi, ipca []rates.Rate
}

func (f fakeEvolution) ListBoxes(context.Context, int64, time.Time) ([]savings.BoxView, error) {
	return f.boxes, nil
}
func (f fakeEvolution) BoxMovements(_ context.Context, _, accountId int64) ([]savings.Movement, error) {
	return f.movements[accountId], nil
}
func (f fakeEvolution) AccountIds(context.Context, int64) ([]int64, error)     { return f.company, nil }
func (f fakeEvolution) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }
func (f fakeEvolution) DailyCdi(context.Context, time.Time, time.Time) ([]rates.Rate, error) {
	return f.cdi, nil
}
func (f fakeEvolution) MonthlyIpca(context.Context, time.Time, time.Time) ([]rates.Rate, error) {
	return f.ipca, nil
}

type noHoldings struct{ Store }

func (noHoldings) List(context.Context, int64) ([]*Holding, error) { return nil, nil }

func (f fakeEvolution) sources() EvolutionSources {
	return EvolutionSources{Boxes: f, Company: f, Currencies: f, Rates: f}
}

func box(id int64, class, currency string) savings.BoxView {
	return savings.BoxView{Box: &savings.Box{AccountId: id, AssetClass: class}, Currency: currency}
}

func TestEvolutionOfBoxes(t *testing.T) {
	service := &Service{Store: noHoldings{}}
	now := time.Date(2027, 3, 15, 10, 0, 0, 0, brt)

	empty, err := service.Evolution(context.Background(), fakeEvolution{}.sources(), 1, now)
	if err != nil || len(empty.Points) != 0 || len(empty.Accounts) != 0 {
		t.Fatalf("no data: %+v %v", empty, err)
	}

	deposit := []savings.Movement{{UnixTime: unix("2027-01-10"), Kind: savings.MovementDeposit, Amount: 10000}}
	fake := fakeEvolution{
		boxes: []savings.BoxView{box(1, savings.ClassReserve, "BRL"), box(1, savings.ClassReserve, "BRL"), box(2, savings.ClassVariableIncome, "BRL"),
			box(3, savings.ClassFixedIncome, "BRL"), box(4, savings.ClassReserve, "USD")},
		movements: map[int64][]savings.Movement{1: deposit, 2: deposit, 3: deposit, 4: deposit},
		company:   []int64{3},
	}
	view, err := service.Evolution(context.Background(), fake.sources(), 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Accounts) != 1 || view.Accounts[0].AccountId != 1 || view.Accounts[0].Since != "2027-01-10" ||
		len(view.SkippedCurrencies) != 1 || view.SkippedCurrencies[0] != "USD" {
		t.Fatalf("accounts: %+v %v", view.Accounts, view.SkippedCurrencies)
	}
	if len(view.Points) != 12 || view.Points[0].Date != "2026-04-30" || view.Points[10].Date != "2027-02-28" || view.Points[11].Date != "2027-03-15" {
		t.Fatalf("points: %+v", view.Points)
	}
	// Without stored rates the CDI is null, never a number. The IPCA has only the entry month, the
	// unpublished February and the current month: nothing to correct yet, flagged as partial.
	// Before the money all is zero.
	before, last := view.Points[0], view.Points[11]
	if show(before.Value) != 0 || show(before.CdiValue) != 0 || show(before.IpcaValue) != 0 {
		t.Errorf("before the money: %+v", before)
	}
	if show(last.Value) != 10000 || last.Invested != 10000 || last.CdiValue != nil || show(last.IpcaValue) != 10000 || !last.IpcaPartial ||
		len(last.Missing) != 1 || last.Missing[0] != missingCdi {
		t.Errorf("today: %+v", last)
	}

	// Money of November needs January and December, and only the last one may be unpublished.
	old := fake
	old.movements = map[int64][]savings.Movement{1: {{UnixTime: unix("2026-11-10"), Kind: savings.MovementDeposit, Amount: 10000}}}
	view, err = service.Evolution(context.Background(), old.sources(), 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if last = view.Points[11]; last.IpcaValue != nil || len(last.Missing) != 2 {
		t.Errorf("missing IPCA: %+v", last)
	}
}

func TestEvolutionOnTheBase(t *testing.T) {
	b := startBase(t)
	ctx := context.Background()
	opened := b.now.AddDate(0, -3, 0)
	view, _, err := Default.Create(b.c, b.uid, NewInput{Details: Details{Type: TypeCdb}, Name: "CDB", Currency: "BRL",
		Amount: 100000, UnixTime: opened.Unix(), FromAccountId: b.checking.AccountId}, "", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.confirm(view.AccountId, 105000, 5000)
	noted, _, err := Default.Create(b.c, b.uid, NewInput{Details: Details{Type: TypeFund}, Name: "Fundo", Currency: "BRL",
		CurrentValue: 2000}, "", b.now)
	if err != nil {
		t.Fatal(err)
	}

	result, err := Default.Evolution(ctx, fakeEvolution{}.sources(), b.uid, b.now)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Accounts) != 2 || result.Accounts[1].AccountId != noted.AccountId || result.Accounts[1].InvestedKnown {
		t.Fatalf("accounts: %+v", result.Accounts)
	}
	past, today := result.Points[10], result.Points[11]
	if show(past.Value) != 100000 || past.Invested != 100000 {
		t.Errorf("last month: value %d invested %d", show(past.Value), past.Invested)
	}
	if show(today.Value) != 107000 || today.Invested != 102000 {
		t.Errorf("today: value %d invested %d", show(today.Value), today.Invested)
	}
}

func TestPricedTradeKeepsItsRevaluation(t *testing.T) {
	b := startBase(t)
	id := b.quotas(TypeFii, 0, 10000, 10*QuantityScale)
	if _, _, err := Default.Redeem(b.c, b.uid, MoveInput{AccountId: id, Amount: 6000, QuantityMicro: 5 * QuantityScale}, "", b.now); err != nil {
		t.Fatal(err)
	}
	events, err := Default.Store.ListEvents(context.Background(), b.uid, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		// 10 quotas at the new price of 12.00 are worth 120.00: 20.00 more than before.
		if e.Kind == EventRedeem && (e.RevaluedAmount == nil || *e.RevaluedAmount != 2000) {
			t.Fatalf("revalued: %v", e.RevaluedAmount)
		}
		if e.Kind == EventOpening && e.RevaluedAmount != nil {
			t.Fatalf("an opening is not a trade: %v", *e.RevaluedAmount)
		}
	}
}
