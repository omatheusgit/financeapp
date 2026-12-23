package trips

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// BaseTags uses the base transaction tag service.
type BaseTags struct{}

// Find implements Tags.
func (BaseTags) Find(ctx context.Context, uid int64, name string) (int64, error) {
	tags, err := services.TransactionTags.GetAllTagsByUid(coreContext(ctx), uid)
	if err != nil {
		return 0, err
	}

	for _, tag := range tags {
		if tag.Name == name {
			return tag.TagId, nil
		}
	}

	return 0, nil
}

// Create implements Tags. The tag goes to the end of the list without a group.
func (BaseTags) Create(ctx context.Context, uid int64, name string) (int64, error) {
	c := coreContext(ctx)

	order, err := services.TransactionTags.GetMaxDisplayOrder(c, uid, 0)
	if err != nil {
		return 0, err
	}

	tag := &models.TransactionTag{Uid: uid, Name: name, DisplayOrder: order + 1}

	if err := services.TransactionTags.CreateTag(c, tag); err != nil {
		return 0, err
	}

	return tag.TagId, nil
}

// Rename implements Tags.
func (BaseTags) Rename(ctx context.Context, uid, tagId int64, name string) (bool, error) {
	c := coreContext(ctx)

	tags, err := services.TransactionTags.GetAllTagsByUid(c, uid)
	if err != nil {
		return false, err
	}

	for _, tag := range tags {
		if tag.TagId == tagId {
			tag.Name = name
			return true, services.TransactionTags.ModifyTag(c, tag, true)
		}
	}

	return false, nil
}

// BaseExpenses reads expenses through the base transaction service.
type BaseExpenses struct{}

const expensePageSize = 500

// ByTag implements Expenses. Entries dated in the future (a hotel paid ahead) count too.
func (BaseExpenses) ByTag(ctx context.Context, uid, tagId int64) ([]*Expense, string, error) {
	c := coreContext(ctx)

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, "", err
	}

	maxTime := utils.GetMaxTransactionTimeFromUnixTime(time.Date(2100, 12, 31, 0, 0, 0, 0, time.UTC).Unix())
	filters := []*models.TransactionTagFilter{{TagIds: []int64{tagId}, Type: models.TRANSACTION_TAG_FILTER_HAS_ANY}}

	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid, maxTime, 0, models.TRANSACTION_TYPE_EXPENSE, nil, nil, filters, false, "", "", core.MATCH_MODE_DEFAULT, false, expensePageSize, true)
	if err != nil {
		return nil, "", err
	}

	accountIds := make([]int64, 0)
	seen := make(map[int64]bool)

	for _, t := range transactions {
		if !seen[t.AccountId] {
			seen[t.AccountId] = true
			accountIds = append(accountIds, t.AccountId)
		}
	}

	accounts := map[int64]*models.Account{}

	if len(accountIds) > 0 {
		if accounts, err = services.Accounts.GetAccountsByAccountIds(c, uid, accountIds); err != nil {
			return nil, "", err
		}
	}

	expenses := make([]*Expense, 0, len(transactions))

	for _, t := range transactions {
		expense := &Expense{
			TransactionId: t.TransactionId,
			Time:          utils.GetUnixTimeFromTransactionTime(t.TransactionTime),
			CategoryId:    t.CategoryId,
			Amount:        t.Amount,
			Comment:       t.Comment,
		}

		if account, exists := accounts[t.AccountId]; exists {
			expense.Currency = account.Currency
		}

		expenses = append(expenses, expense)
	}

	return expenses, user.DefaultCurrency, nil
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Tags: BaseTags{}, Expenses: BaseExpenses{}}
