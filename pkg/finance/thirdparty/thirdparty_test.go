package thirdparty

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestFindTagId(t *testing.T) {
	tags := []*models.TransactionTag{
		{TagId: 1, Name: "Viagem"},
		{TagId: 2, Name: "  de TERCEIROS ", Deleted: true},
		{TagId: 3, Name: "  de TERCEIROS "},
	}

	if id, ok := FindTagId(tags); !ok || id != 3 {
		t.Fatalf("want 3, got %d %v", id, ok)
	}

	if _, ok := FindTagId(tags[:1]); ok {
		t.Fatal("no third-party tag expected")
	}
}

type fakeSource struct {
	entries []Entry
	found   bool
}

func (f fakeSource) Expenses(context.Context, int64, time.Time, time.Time) ([]Entry, string, bool, error) {
	return f.entries, "BRL", f.found, nil
}

func TestPendingSumsAndSortsNewestFirst(t *testing.T) {
	svc := &Service{Source: fakeSource{found: true, entries: []Entry{{Time: 100, Amount: 2500}, {Time: 300, Amount: 4000}, {Time: 200, Amount: 1000}}}}
	got, err := svc.Pending(context.Background(), 7, time.Unix(1000, 0), time.UTC)
	if err != nil {
		t.Fatal(err)
	}

	if got.Total != 7500 || !got.TagFound || got.TagName != TagName || got.Entries[0].Time != 300 || got.Entries[2].Time != 100 {
		t.Fatalf("unexpected %+v", got)
	}
}

func TestPendingWithoutTag(t *testing.T) {
	got, err := (&Service{Source: fakeSource{entries: []Entry{}}}).Pending(context.Background(), 7, time.Unix(1000, 0), time.UTC)
	if err != nil || got.TagFound || got.Total != 0 || len(got.Entries) != 0 {
		t.Fatalf("unexpected %+v %v", got, err)
	}
}
