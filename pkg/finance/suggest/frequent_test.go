package suggest

import (
	"reflect"
	"testing"
)

func TestTopFrequent(t *testing.T) {
	categories := map[int64]bool{1: true, 2: true}
	accounts := map[int64]bool{10: true}
	entry := func(comment string, category, account, amount, at int64) Entry {
		return Entry{Comment: comment, CategoryId: category, AccountId: account, Amount: amount, Time: at}
	}

	got := TopFrequent([]Entry{
		entry("Padaria", 1, 10, 500, 1),
		entry("PADARIA", 2, 10, 700, 3),
		entry("padaria 02", 1, 10, 600, 2),
		entry("Uber", 1, 10, 2000, 4),
		entry("Uber", 1, 10, 2500, 5),
		entry("Cinema", 1, 10, 3000, 9),
		entry("Feira", 9, 10, 100, 1),
		entry("Feira", 9, 10, 100, 2),
		entry("Antiga", 1, 99, 100, 1),
		entry("Antiga", 1, 99, 100, 2),
	}, categories, accounts)

	want := []Frequent{{"PADARIA", 2, 10, 700}, {"Uber", 1, 10, 2500}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if len(TopFrequent(nil, categories, accounts)) != 0 {
		t.Error("no entries, no suggestion")
	}
}
