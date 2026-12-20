package savings

import "github.com/mayswind/ezbookkeeping/pkg/models"

// Preset income categories for yields: the financeapp pt-BR preset "Rendimentos" (icon 2101) and
// the upstream "Investment Income" (2100) and "Interest Income" (970).
var yieldIcons = []int64{2101, 2100, 970}

var yieldNames = map[string]bool{
	"Rendimentos":                  true,
	"Rendimentos de Investimentos": true,
	"Rendimento de Juros":          true,
	"Investment Income":            true,
	"Interest Income":              true,
}

// visibleSubcategories returns the visible sub-categories of type under visible parents, in the
// order given.
func visibleSubcategories(categories []*models.TransactionCategory, categoryType models.TransactionCategoryType) []*models.TransactionCategory {
	visibleParents := make(map[int64]bool)
	for _, c := range categories {
		if c.Type == categoryType && c.ParentCategoryId == models.LevelOneTransactionCategoryParentId && !c.Hidden && !c.Deleted {
			visibleParents[c.CategoryId] = true
		}
	}

	subs := make([]*models.TransactionCategory, 0)
	for _, c := range categories {
		if c.Type == categoryType && !c.Hidden && !c.Deleted && visibleParents[c.ParentCategoryId] {
			subs = append(subs, c)
		}
	}

	return subs
}

// PickYieldCategory returns the income category for a confirmed yield: by preset name first, then
// by preset icon. It returns 0 when none matches, so the owner picks one.
func PickYieldCategory(categories []*models.TransactionCategory) int64 {
	subs := visibleSubcategories(categories, models.CATEGORY_TYPE_INCOME)

	for _, c := range subs {
		if yieldNames[c.Name] {
			return c.CategoryId
		}
	}
	for _, icon := range yieldIcons {
		for _, c := range subs {
			if c.Icon == icon {
				return c.CategoryId
			}
		}
	}

	return 0
}

// PickTransferCategory returns the first visible transfer sub-category, or 0 when there is none.
func PickTransferCategory(categories []*models.TransactionCategory) int64 {
	subs := visibleSubcategories(categories, models.CATEGORY_TYPE_TRANSFER)
	if len(subs) == 0 {
		return 0
	}

	return subs[0].CategoryId
}
