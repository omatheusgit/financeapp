package limits

import (
	"math"
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Level says how close spending is to the limit.
type Level string

// Levels: ok under 80%, warning from 80% up to 100% inclusive, over above 100%.
const (
	LevelOk      Level = "ok"
	LevelWarning Level = "warning"
	LevelOver    Level = "over"
)

// warningPercent is where the warning level starts.
const warningPercent = 80

// ApplicableLimits returns, for each category, the limit in force in year/month:
// the active row with the latest valid_from that is not after that month.
func ApplicableLimits(limits []*Limit, year, month int) map[int64]*Limit {
	key := MonthKey(year, month)
	result := make(map[int64]*Limit)

	for _, l := range limits {
		if l.Deleted || l.ValidFromKey() > key {
			continue
		}

		current, exists := result[l.CategoryId]
		if !exists || l.ValidFromKey() > current.ValidFromKey() {
			result[l.CategoryId] = l
		}
	}

	return result
}

// ComputeLevel compares spent with the limit using integers only.
func ComputeLevel(spent, limit int64) Level {
	if spent > limit {
		return LevelOver
	}

	if spent*100 >= limit*warningPercent {
		return LevelWarning
	}

	return LevelOk
}

// ComputePercent returns spent/limit in percent, rounded down to one decimal so 79.99% never shows as 80%.
func ComputePercent(spent, limit int64) float64 {
	if limit <= 0 {
		return 0
	}

	return math.Floor(float64(spent)*1000/float64(limit)) / 10
}

// CategorySpent returns the expense of a category in the month. A primary category
// includes the expenses of its subcategories.
func CategorySpent(category *models.TransactionCategory, categories []*models.TransactionCategory, spentByCategory map[int64]int64) int64 {
	total := spentByCategory[category.CategoryId]

	if category.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
		return total
	}

	for _, sub := range categories {
		if sub.ParentCategoryId == category.CategoryId {
			total += spentByCategory[sub.CategoryId]
		}
	}

	return total
}

// LimitStatus is one line of the month status.
type LimitStatus struct {
	LimitId          int64   `json:"limitId,string"`
	CategoryId       int64   `json:"categoryId,string"`
	ParentCategoryId int64   `json:"parentCategoryId,string"`
	ValidFromYear    int     `json:"validFromYear"`
	ValidFromMonth   int     `json:"validFromMonth"`
	Limit            int64   `json:"limit"`
	Spent            int64   `json:"spent"`
	Remaining        int64   `json:"remaining"`
	Percent          float64 `json:"percent"`
	Level            Level   `json:"level"`
	// Reference fields (issue #94), set only for primary categories that match a reference group.
	ReferenceGroup    string     `json:"referenceGroup,omitempty"`
	ReferencePercent  float64    `json:"referencePercent"`
	SharePercent      float64    `json:"sharePercent"`
	LimitSharePercent float64    `json:"limitSharePercent"`
	Comparison        Comparison `json:"comparison,omitempty"`
}

// MonthStatus is the response of status.json.
type MonthStatus struct {
	Year  int           `json:"year"`
	Month int           `json:"month"`
	Items []LimitStatus `json:"items"`
	// OtherCurrencyExcluded is true when expenses in accounts whose currency differs
	// from the user's default currency were left out of Spent.
	OtherCurrencyExcluded bool `json:"otherCurrencyExcluded"`
	// TotalSpent is the month's expense over every category, in centavos (base of the shares).
	TotalSpent      int64  `json:"totalSpent"`
	ReferenceSource string `json:"referenceSource"`
	ReferenceDate   string `json:"referenceDate"`
}

// BuildStatus builds the status of every limit in force in year/month. Limits whose category
// no longer exists (deleted in the base) are left out.
func BuildStatus(limits []*Limit, categories []*models.TransactionCategory, spentByCategory map[int64]int64, year, month int) []LimitStatus {
	byId := make(map[int64]*models.TransactionCategory, len(categories))
	position := make(map[int64]int, len(categories))
	for i, c := range categories {
		byId[c.CategoryId] = c
		position[c.CategoryId] = i
	}

	items := make([]LimitStatus, 0)
	for categoryId, l := range ApplicableLimits(limits, year, month) {
		category, exists := byId[categoryId]
		if !exists {
			continue
		}

		spent := CategorySpent(category, categories, spentByCategory)
		items = append(items, LimitStatus{
			LimitId:          l.LimitId,
			CategoryId:       categoryId,
			ParentCategoryId: category.ParentCategoryId,
			ValidFromYear:    l.ValidFromYear,
			ValidFromMonth:   l.ValidFromMonth,
			Limit:            l.Amount,
			Spent:            spent,
			Remaining:        l.Amount - spent,
			Percent:          ComputePercent(spent, l.Amount),
			Level:            ComputeLevel(spent, l.Amount),
		})
	}

	// Keep the order of the category list the user already knows: each primary category
	// followed by its subcategories.
	groupOf := func(s LimitStatus) int64 {
		if s.ParentCategoryId == models.LevelOneTransactionCategoryParentId {
			return s.CategoryId
		}
		return s.ParentCategoryId
	}
	sort.Slice(items, func(i, j int) bool {
		gi, gj := groupOf(items[i]), groupOf(items[j])
		if gi != gj {
			return position[gi] < position[gj]
		}
		ri, rj := items[i].ParentCategoryId != 0, items[j].ParentCategoryId != 0
		if ri != rj {
			return !ri
		}
		return position[items[i].CategoryId] < position[items[j].CategoryId]
	})

	return items
}

// AddReferences fills the reference fields of the primary-category items: the category's share of
// the month's total expense, the reference share of its group, and the limit as a share of all
// primary limits. Items that match no group, or any item when nothing was spent in the month, are left as they were.
func AddReferences(items []LimitStatus, categories []*models.TransactionCategory, totalSpent int64) {
	names := make(map[int64]string, len(categories))
	for _, c := range categories {
		names[c.CategoryId] = c.Name
	}

	var limitsTotal int64
	for _, it := range items {
		if it.ParentCategoryId == models.LevelOneTransactionCategoryParentId {
			limitsTotal += it.Limit
		}
	}

	for i := range items {
		it := &items[i]
		if it.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
			continue
		}
		group := MatchReference(names[it.CategoryId])
		if group == nil {
			continue
		}
		if totalSpent <= 0 {
			continue // no spending in the month: there is no share to compare
		}
		share := ComputeShareTenths(it.Spent, totalSpent)
		it.ReferenceGroup = group.Key
		it.ReferencePercent = float64(group.PercentTenths) / 10
		it.SharePercent = float64(share) / 10
		it.Comparison = Compare(share, group.PercentTenths)
		if limitsTotal > 0 {
			it.LimitSharePercent = float64(ComputeShareTenths(it.Limit, limitsTotal)) / 10
		}
	}
}
