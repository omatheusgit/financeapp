package recurring

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Entry is one expense entry read from the ledger. Amount is in centavos.
type Entry struct {
	Time       int64 // unix seconds
	Amount     int64
	CategoryId int64
	AccountId  int64
	Comment    string
	// TransactionId tells the entries posted by installment plans apart.
	TransactionId int64
}

// Status of a detected recurring expense.
const (
	StatusActive = "active"
	StatusEnded  = "ended"
)

// Item is a detected recurring expense. Amounts are in centavos, dates are unix seconds.
type Item struct {
	Name           string `json:"name"`
	CategoryId     int64  `json:"categoryId"`
	AccountId      int64  `json:"accountId"`
	Amount         int64  `json:"amount"`
	Fixed          bool   `json:"fixed"`
	Count          int    `json:"count"`
	FirstTime      int64  `json:"firstTime"`
	LastTime       int64  `json:"lastTime"`
	NextTime       int64  `json:"nextTime"`
	MonthlyCost    int64  `json:"monthlyCost"`
	AnnualCost     int64  `json:"annualCost"`
	PriceChanged   bool   `json:"priceChanged"`
	PreviousAmount int64  `json:"previousAmount"`
	Status         string `json:"status"`
	// SteadyBefore: every charge before the last one had about the same amount, as in a
	// subscription (a price change then means a new price, not a bill that varies).
	SteadyBefore bool `json:"-"`
}

const (
	minMonths         = 3
	minGapDays        = 20.0
	maxGapDays        = 40.0
	minMedianGapDays  = 25.0
	maxMedianGapDays  = 35.0
	regularShare      = 0.7
	amountTolerance   = 0.25
	fixedTolerance    = 0.02
	priceChangeShare  = 0.05
	endedAfterDays    = 45
	secondsPerDay     = 86400.0
	maxDisplayedNameN = 40
)

// normalizeName turns a free comment into a grouping key: lower case letters only, with single spaces.
func normalizeName(comment string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(comment) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}

	return strings.TrimSpace(b.String())
}

func displayName(comment string) string {
	name := strings.TrimSpace(comment)
	if r := []rune(name); len(r) > maxDisplayedNameN {
		name = string(r[:maxDisplayedNameN])
	}

	return name
}

func median(values []int64) int64 {
	sorted := append([]int64(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}

	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func medianFloat(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}

	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// Detect finds expenses that repeat about once a month: the same comment and category in at
// least three different months, with gaps near a month and amounts near each other. Entries
// without a comment are ignored, since there is nothing to tell two different expenses apart.
func Detect(entries []Entry, now time.Time, loc *time.Location) []Item {
	groups := make(map[string][]Entry)
	for _, e := range entries {
		name := normalizeName(e.Comment)
		if name == "" || e.Amount <= 0 {
			continue
		}

		key := name + "|" + strconv.FormatInt(e.CategoryId, 10)
		groups[key] = append(groups[key], e)
	}

	items := make([]Item, 0)
	for _, group := range groups {
		if item, ok := detectGroup(group, now, loc); ok {
			items = append(items, item)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Status != items[j].Status {
			return items[i].Status == StatusActive
		}

		if items[i].MonthlyCost != items[j].MonthlyCost {
			return items[i].MonthlyCost > items[j].MonthlyCost
		}

		return items[i].Name < items[j].Name
	})

	return items
}

func detectGroup(group []Entry, now time.Time, loc *time.Location) (Item, bool) {
	sort.Slice(group, func(i, j int) bool { return group[i].Time < group[j].Time })

	months := make(map[int]bool)
	for _, e := range group {
		t := time.Unix(e.Time, 0).In(loc)
		months[t.Year()*12+int(t.Month())] = true
	}

	if len(months) < minMonths {
		return Item{}, false
	}

	gaps := make([]float64, 0, len(group)-1)
	regular := 0
	for i := 1; i < len(group); i++ {
		gap := float64(group[i].Time-group[i-1].Time) / secondsPerDay
		gaps = append(gaps, gap)
		if gap >= minGapDays && gap <= maxGapDays {
			regular++
		}
	}

	medianGap := medianFloat(gaps)
	if medianGap < minMedianGapDays || medianGap > maxMedianGapDays || float64(regular)/float64(len(gaps)) < regularShare {
		return Item{}, false
	}

	amounts := make([]int64, len(group))
	for i, e := range group {
		amounts[i] = e.Amount
	}

	mid := median(amounts)
	minAmount, maxAmount := amounts[0], amounts[0]
	for _, a := range amounts {
		diff := a - mid
		if diff < 0 {
			diff = -diff
		}

		if float64(diff) > float64(mid)*amountTolerance {
			return Item{}, false
		}

		if a < minAmount {
			minAmount = a
		}
		if a > maxAmount {
			maxAmount = a
		}
	}

	first, last := group[0], group[len(group)-1]
	item := Item{
		Name:        displayName(last.Comment),
		CategoryId:  last.CategoryId,
		AccountId:   last.AccountId,
		Amount:      last.Amount,
		Fixed:       float64(maxAmount-minAmount) <= float64(mid)*fixedTolerance,
		Count:       len(group),
		FirstTime:   first.Time,
		LastTime:    last.Time,
		NextTime:    last.Time + int64(medianGap*secondsPerDay),
		MonthlyCost: last.Amount,
		AnnualCost:  last.Amount * 12,
		Status:      StatusActive,
	}

	previous := group[len(group)-2].Amount
	item.SteadyBefore = true
	for _, a := range amounts[:len(amounts)-1] {
		if math.Abs(float64(a-previous)) > float64(previous)*fixedTolerance {
			item.SteadyBefore = false
		}
	}

	if previous > 0 {
		diff := last.Amount - previous
		if diff < 0 {
			diff = -diff
		}

		if float64(diff) >= float64(previous)*priceChangeShare {
			item.PriceChanged = true
			item.PreviousAmount = previous
		}
	}

	if now.Unix()-last.Time > endedAfterDays*86400 {
		item.Status = StatusEnded
		item.MonthlyCost = 0
		item.AnnualCost = 0
	}

	return item, true
}
