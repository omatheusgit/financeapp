package suggest

import "sort"

const (
	frequentLimit   = 5
	frequentMinimum = 2
)

// Frequent is something the user enters again and again, with the values of the last time.
type Frequent struct {
	Comment    string `json:"comment"`
	CategoryId int64  `json:"categoryId,string"`
	AccountId  int64  `json:"accountId,string"`
	Amount     int64  `json:"amount"` // centavos
}

// TopFrequent groups entries by description and returns the most repeated ones, each with the
// category, account and amount of its latest use. Only entries whose category and account can
// still be chosen count.
func TopFrequent(entries []Entry, categories, accounts map[int64]bool) []Frequent {
	type group struct {
		count int
		last  Entry
	}

	groups := map[string]*group{}

	for _, e := range entries {
		name := normalize(e.Comment)
		if len([]rune(name)) < minLetters || !categories[e.CategoryId] || !accounts[e.AccountId] {
			continue
		}

		g := groups[name]
		if g == nil {
			g = &group{}
			groups[name] = g
		}

		g.count++

		if g.count == 1 || e.Time > g.last.Time {
			g.last = e
		}
	}

	names := make([]string, 0, len(groups))
	for name, g := range groups {
		if g.count >= frequentMinimum {
			names = append(names, name)
		}
	}

	sort.Slice(names, func(i, j int) bool {
		a, b := groups[names[i]], groups[names[j]]
		if a.count != b.count {
			return a.count > b.count
		}

		if a.last.Time != b.last.Time {
			return a.last.Time > b.last.Time
		}

		return names[i] < names[j]
	})

	result := make([]Frequent, 0, frequentLimit)
	for _, name := range names[:min(len(names), frequentLimit)] {
		last := groups[name].last
		result = append(result, Frequent{Comment: last.Comment, CategoryId: last.CategoryId, AccountId: last.AccountId, Amount: last.Amount})
	}

	return result
}
