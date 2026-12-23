package limits

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/finance/trips"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// BaseCategories reads categories through the base category service.
type BaseCategories struct{}

// ExpenseCategories implements Categories. Hidden categories are kept, since a limit may
// still be set on them.
func (BaseCategories) ExpenseCategories(ctx context.Context, uid int64) ([]*models.TransactionCategory, error) {
	return services.TransactionCategories.GetAllCategoriesByUid(coreContext(ctx), uid, models.CATEGORY_TYPE_EXPENSE, -1)
}

// BaseSpending reads expenses through the base statistics service, the same one the
// statistics page uses.
type BaseSpending struct {
	// Excluded lists the tags whose expenses do not count in the month (trips). May be nil.
	Excluded ExcludedTags
}

// ExcludedTags lists transaction tags kept out of the monthly spending.
type ExcludedTags interface {
	TagIds(ctx context.Context, uid int64) ([]int64, error)
}

// MonthRange returns the first and the last second of year/month in loc.
func MonthRange(year, month int, loc *time.Location) (int64, int64) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0)
	return start.Unix(), end.Unix() - 1
}

// ExpenseByCategory implements Spending. Amounts are summed only for accounts in the user's
// default currency; there is no exchange rate conversion in the MVP.
func (s BaseSpending) ExpenseByCategory(ctx context.Context, uid int64, year, month int, loc *time.Location) (map[int64]int64, bool, error) {
	c := coreContext(ctx)
	start, end := MonthRange(year, month, loc)

	exclude, err := thirdparty.ExcludeFilter(ctx, uid)
	if err != nil {
		return nil, false, err
	}

	if s.Excluded != nil {
		tagIds, err := s.Excluded.TagIds(ctx, uid)
		if err != nil {
			return nil, false, err
		}

		if len(tagIds) > 0 {
			exclude = append(exclude, &models.TransactionTagFilter{TagIds: tagIds, Type: models.TRANSACTION_TAG_FILTER_NOT_HAS_ANY})
		}
	}

	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(c, uid, start, end, exclude, false, "", core.MATCH_MODE_DEFAULT, loc, false)
	if err != nil {
		return nil, false, err
	}

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, false, err
	}

	accountIds := make([]int64, 0)
	seen := make(map[int64]bool)
	for _, t := range totals {
		if t.Type == models.TRANSACTION_DB_TYPE_EXPENSE && !seen[t.AccountId] {
			seen[t.AccountId] = true
			accountIds = append(accountIds, t.AccountId)
		}
	}

	accounts := map[int64]*models.Account{}
	if len(accountIds) > 0 {
		if accounts, err = services.Accounts.GetAccountsByAccountIds(c, uid, accountIds); err != nil {
			return nil, false, err
		}
	}

	// What the company spends is not the user's spending.
	companyIds, err := company.Default.AccountIds(ctx, uid)
	if err != nil {
		return nil, false, err
	}
	isCompany := company.ToSet(companyIds)

	spent := make(map[int64]int64)
	excluded := false
	for _, t := range totals {
		if t.Type != models.TRANSACTION_DB_TYPE_EXPENSE || isCompany[t.AccountId] {
			continue
		}

		account, exists := accounts[t.AccountId]
		if !exists || account.Currency != user.DefaultCurrency {
			excluded = true
			continue
		}

		spent[t.CategoryId] += t.Amount.Int64()
	}

	return spent, excluded, nil
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Categories: BaseCategories{}, Spending: BaseSpending{Excluded: trips.Default}}
