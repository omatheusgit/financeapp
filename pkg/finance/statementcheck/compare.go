package statementcheck

import (
	"sort"
	"time"
)

// Entry is one ledger entry of the card account. Amount is in centavos: positive is an expense,
// negative is a refund (income on the card). Transfers are not entries.
type Entry struct {
	ID          string    `json:"id"`
	Date        time.Time `json:"-"`
	Day         string    `json:"date"`
	Description string    `json:"description"`
	Amount      int64     `json:"amount"`
}

// NewEntry builds an Entry; only the calendar day of t is kept.
func NewEntry(id string, t time.Time, amount int64, description string) Entry {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return Entry{ID: id, Date: d, Day: d.Format(dayLayout), Description: description, Amount: amount}
}

// Tolerance bounds a match. Days is how far apart the statement date and the entry date may be
// (purchase date versus posting date); Cents is the allowed amount difference.
type Tolerance struct {
	Days  int
	Cents int64
}

// DefaultTolerance is the rule of the check: same amount, up to 3 days apart.
var DefaultTolerance = Tolerance{Days: 3, Cents: 0}

// minSimilarity is the description similarity needed to call two lines with different amounts
// the same purchase.
const minSimilarity = 0.5

// Match pairs a statement line with the entry it was matched to.
type Match struct {
	Line  Line  `json:"line"`
	Entry Entry `json:"entry"`
}

// Mismatch is a pair in the same date window with similar descriptions but different amounts.
// Difference is line amount minus entry amount.
type Mismatch struct {
	Line       Line  `json:"line"`
	Entry      Entry `json:"entry"`
	Difference int64 `json:"difference"`
}

// Result is the outcome of Compare. Payments are not part of any list or total.
type Result struct {
	Matched        []Match    `json:"matched"`
	MissingInApp   []Line     `json:"missingInApp"`
	ExtraInApp     []Entry    `json:"extraInApp"`
	AmountMismatch []Mismatch `json:"amountMismatch"`
	// StatementTotal is the sum of the compared statement lines, AppTotal the sum of all entries.
	StatementTotal int64 `json:"statementTotal"`
	AppTotal       int64 `json:"appTotal"`
	// Difference is StatementTotal minus AppTotal.
	Difference int64 `json:"difference"`
}

type pair struct {
	li, ei int
	days   int
	sim    float64
}

// Compare matches statement lines to the entries of the same card and period. Each entry is
// matched at most once. Payment lines are ignored. The match first requires the same amount
// (within tol.Cents) and a date within tol.Days; the smaller date distance wins and the
// description similarity only breaks ties. Lines and entries left over with a similar
// description inside the date window but another amount are reported as AmountMismatch.
func Compare(lines []Line, entries []Entry, tol Tolerance) Result {
	var purchases []Line
	for _, l := range lines {
		if l.Kind != KindPayment {
			purchases = append(purchases, l)
		}
	}

	res := Result{
		Matched: []Match{}, MissingInApp: []Line{}, ExtraInApp: []Entry{}, AmountMismatch: []Mismatch{},
	}

	lineTokens := make([]map[string]bool, len(purchases))
	for i, l := range purchases {
		res.StatementTotal += l.Amount
		lineTokens[i] = tokens(l.Description)
	}

	entryTokens := make([]map[string]bool, len(entries))
	for i, e := range entries {
		res.AppTotal += e.Amount
		entryTokens[i] = tokens(e.Description)
	}

	res.Difference = res.StatementTotal - res.AppTotal

	lineUsed := make([]bool, len(purchases))
	entryUsed := make([]bool, len(entries))

	candidates := func(amountOK func(diff int64) bool, minSim float64) []pair {
		var ps []pair
		for li, l := range purchases {
			if lineUsed[li] {
				continue
			}
			for ei, e := range entries {
				if entryUsed[ei] {
					continue
				}
				d := dayDistance(l.Date, e.Date)
				if d > tol.Days || !amountOK(l.Amount-e.Amount) {
					continue
				}
				sim := similarity(lineTokens[li], entryTokens[ei])
				if sim < minSim {
					continue
				}
				// A refund is never a different amount of an expense, and the other way round.
				if minSim > 0 && (l.Amount < 0) != (e.Amount < 0) {
					continue
				}
				ps = append(ps, pair{li, ei, d, sim})
			}
		}
		return ps
	}

	// Pass 1: same amount. Closest date first, then most similar description, then input order.
	ps := candidates(func(diff int64) bool { return abs64(diff) <= tol.Cents }, 0)
	sort.SliceStable(ps, func(a, b int) bool {
		if ps[a].days != ps[b].days {
			return ps[a].days < ps[b].days
		}
		return ps[a].sim > ps[b].sim
	})
	for _, p := range ps {
		if lineUsed[p.li] || entryUsed[p.ei] {
			continue
		}
		lineUsed[p.li], entryUsed[p.ei] = true, true
		res.Matched = append(res.Matched, Match{Line: purchases[p.li], Entry: entries[p.ei]})
	}

	// Pass 2: different amount, similar description. Best similarity first, then closest date.
	ps = candidates(func(int64) bool { return true }, minSimilarity)
	sort.SliceStable(ps, func(a, b int) bool {
		if ps[a].sim != ps[b].sim {
			return ps[a].sim > ps[b].sim
		}
		return ps[a].days < ps[b].days
	})
	for _, p := range ps {
		if lineUsed[p.li] || entryUsed[p.ei] {
			continue
		}
		lineUsed[p.li], entryUsed[p.ei] = true, true
		res.AmountMismatch = append(res.AmountMismatch, Mismatch{
			Line: purchases[p.li], Entry: entries[p.ei], Difference: purchases[p.li].Amount - entries[p.ei].Amount,
		})
	}

	for i, l := range purchases {
		if !lineUsed[i] {
			res.MissingInApp = append(res.MissingInApp, l)
		}
	}
	for i, e := range entries {
		if !entryUsed[i] {
			res.ExtraInApp = append(res.ExtraInApp, e)
		}
	}

	sort.SliceStable(res.Matched, func(a, b int) bool { return res.Matched[a].Line.Date.Before(res.Matched[b].Line.Date) })

	return res
}

func dayDistance(a, b time.Time) int {
	d := int(a.Sub(b).Hours() / 24)
	if d < 0 {
		d = -d
	}
	return d
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// similarity is the share of words two descriptions have in common (Jaccard), 0 when either is empty.
func similarity(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	common := 0
	for k := range a {
		if b[k] {
			common++
		}
	}
	return float64(common) / float64(len(a)+len(b)-common)
}
