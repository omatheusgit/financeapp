package recurring

import (
	"context"
	"testing"
	"time"
)

var loc = time.FixedZone("BRT", -3*3600)

func day(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 12, 0, 0, 0, loc).Unix() }

func monthly(comment string, cat int64, amounts []int64, startMonth time.Month, d int) []Entry {
	out := make([]Entry, len(amounts))
	for i, a := range amounts {
		out[i] = Entry{Time: day(2026, startMonth+time.Month(i), d), Amount: a, CategoryId: cat, Comment: comment}
	}

	return out
}

func TestDetectFindsMonthlySubscription(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	entries := monthly("Streaming X", 1, []int64{3990, 3990, 3990, 3990}, 8, 5)
	items := Detect(entries, now, loc)
	if len(items) != 1 {
		t.Fatalf("want 1 item, got %d", len(items))
	}

	it := items[0]
	if it.Status != StatusActive || !it.Fixed || it.Count != 4 || it.MonthlyCost != 3990 || it.AnnualCost != 3990*12 || it.PriceChanged {
		t.Fatalf("unexpected item %+v", it)
	}
}

func TestDetectPriceChangeAndEnded(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	up := monthly("Plano Y", 2, []int64{2000, 2000, 2000, 2500}, 9, 10)
	items := Detect(up, now, loc)
	if len(items) != 1 || !items[0].PriceChanged || items[0].PreviousAmount != 2000 || items[0].Fixed {
		t.Fatalf("price change not detected: %+v", items)
	}

	old := monthly("Revista Z", 3, []int64{1500, 1500, 1500}, 3, 2)
	items = Detect(old, now, loc)
	if len(items) != 1 || items[0].Status != StatusEnded || items[0].MonthlyCost != 0 {
		t.Fatalf("ended not detected: %+v", items)
	}
}

func TestDetectIgnoresNoise(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	cases := map[string][]Entry{
		"two months only":     monthly("Curso", 1, []int64{5000, 5000}, 10, 3),
		"no comment":          monthly("", 1, []int64{5000, 5000, 5000, 5000}, 8, 3),
		"weekly":              {{Time: day(2026, 11, 1), Amount: 900, Comment: "Feira"}, {Time: day(2026, 11, 8), Amount: 900, Comment: "Feira"}, {Time: day(2026, 11, 15), Amount: 900, Comment: "Feira"}, {Time: day(2026, 11, 22), Amount: 900, Comment: "Feira"}},
		"amount varies a lot": monthly("Mercado", 1, []int64{3000, 9000, 4000, 12000}, 8, 3),
	}

	for name, entries := range cases {
		if items := Detect(entries, now, loc); len(items) != 0 {
			t.Errorf("%s: want none, got %+v", name, items)
		}
	}
}

func TestDetectGroupsByNormalizedName(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	entries := []Entry{
		{Time: day(2026, 9, 5), Amount: 3990, CategoryId: 1, Comment: "Streaming X 09/2026"},
		{Time: day(2026, 10, 5), Amount: 3990, CategoryId: 1, Comment: "streaming x - 10"},
		{Time: day(2026, 11, 5), Amount: 3990, CategoryId: 1, Comment: "STREAMING X"},
	}

	if items := Detect(entries, now, loc); len(items) != 1 || items[0].Count != 3 {
		t.Fatalf("names with digits and case must group: %+v", items)
	}
}

type fakeSource struct{ entries []Entry }

func (f fakeSource) Expenses(context.Context, int64, time.Time, time.Time) ([]Entry, string, error) {
	return f.entries, "BRL", nil
}

func TestServiceTotals(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	entries := append(monthly("Streaming X", 1, []int64{3990, 3990, 3990, 3990}, 8, 5), monthly("Revista Z", 3, []int64{1500, 1500, 1500}, 3, 2)...)
	res, err := (&Service{Source: fakeSource{entries}}).Detect(context.Background(), 7, now, loc)
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Items) != 2 || res.Items[0].Name != "Streaming X" || res.MonthlyTotal != 3990 || res.AnnualTotal != 3990*12 {
		t.Fatalf("unexpected result %+v", res)
	}
}

type fakeInstallments []int64

func (f fakeInstallments) TransactionIds(context.Context, int64) ([]int64, error) { return f, nil }

func TestServiceLeavesInstallmentsOut(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, loc)
	entries := monthly("Geladeira", 1, []int64{30000, 30000, 30000, 30000}, 8, 5)
	posted := make(fakeInstallments, 0, len(entries))
	for i := range entries {
		entries[i].TransactionId = int64(i + 1)
		posted = append(posted, int64(i+1))
	}

	res, err := (&Service{Source: fakeSource{entries}, Installments: posted}).Detect(context.Background(), 7, now, loc)
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Items) != 0 || res.AnnualTotal != 0 {
		t.Fatalf("unexpected result %+v", res)
	}
}
