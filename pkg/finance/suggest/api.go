package suggest

import (
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const (
	lookbackMonths = 12
	frequentMonths = 3
	pageCount      = 1000
)

// Result is the response of category.json. CategoryId is "0" when there is no suggestion.
type Result struct {
	CategoryId int64 `json:"categoryId,string"`
}

// Request is the query of category.json. Type is the base transaction type (2 income, 3 expense).
type Request struct {
	Comment string                 `form:"comment" binding:"required,max=255"`
	Type    models.TransactionType `form:"type" binding:"required,oneof=2 3"`
}

// pastEntries returns the visible subcategories of the type and the entries of the last months.
func pastEntries(c core.Context, uid int64, transactionType models.TransactionType, months int, now time.Time) ([]Entry, map[int64]bool, error) {
	kind := models.CATEGORY_TYPE_EXPENSE
	if transactionType == models.TRANSACTION_TYPE_INCOME {
		kind = models.CATEGORY_TYPE_INCOME
	}

	categories, err := services.TransactionCategories.GetAllCategoriesByUid(c, uid, kind, -1)
	if err != nil {
		return nil, nil, err
	}

	allowed := choosable(categories)

	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(now.Unix()), utils.GetMinTransactionTimeFromUnixTime(now.AddDate(0, -months, 0).Unix()),
		transactionType, nil, nil, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return nil, nil, err
	}

	entries := make([]Entry, 0, len(transactions))
	for _, t := range transactions {
		entries = append(entries, Entry{Comment: t.Comment, CategoryId: t.CategoryId, AccountId: t.AccountId, Amount: t.Amount, Time: utils.GetUnixTimeFromTransactionTime(t.TransactionTime)})
	}

	return entries, allowed, nil
}

// choosable returns the visible subcategories a person can be offered. The one of the statements
// informed by their total is written by the app alone, so offering it would repeat a statement.
func choosable(categories []*models.TransactionCategory) map[int64]bool {
	hidden := make(map[int64]bool, len(categories))
	for _, category := range categories {
		hidden[category.CategoryId] = category.Hidden
	}

	allowed := make(map[int64]bool, len(categories))
	for _, category := range categories {
		parent := category.ParentCategoryId
		if parent != models.LevelOneTransactionCategoryParentId && !category.Hidden && !hidden[parent] &&
			category.Name != cards.DeclaredCategoryName {
			allowed[category.CategoryId] = true
		}
	}

	return allowed
}

// Category suggests a visible subcategory for the description from the last 12 months.
func Category(c core.Context, uid int64, comment string, transactionType models.TransactionType, now time.Time) (int64, bool, error) {
	entries, allowed, err := pastEntries(c, uid, transactionType, lookbackMonths, now)
	if err != nil {
		return 0, false, err
	}

	id, ok := Match(comment, entries, allowed)

	return id, ok, nil
}

// CategoryHandler suggests a category for the current user.
func CategoryHandler(c *core.WebContext) (any, *errs.Error) {
	var req Request
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	id, _, err := Category(c, c.GetCurrentUid(), req.Comment, req.Type, time.Now())
	if err != nil {
		return nil, toApiError(c, "CategoryHandler", err)
	}

	return &Result{CategoryId: id}, nil
}

// FrequentRequest is the query of frequent.json.
type FrequentRequest struct {
	Type models.TransactionType `form:"type" binding:"required,oneof=2 3"`
}

// FrequentHandler returns what the current user enters most often.
func FrequentHandler(c *core.WebContext) (any, *errs.Error) {
	var req FrequentRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	entries, categories, err := pastEntries(c, uid, req.Type, frequentMonths, time.Now())
	if err != nil {
		return nil, toApiError(c, "FrequentHandler", err)
	}

	list, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, toApiError(c, "FrequentHandler", err)
	}

	accounts := make(map[int64]bool, len(list))
	for _, account := range list {
		accounts[account.AccountId] = !account.Hidden
	}

	return TopFrequent(entries, categories, accounts), nil
}

// toApiError keeps base errors and hides the rest behind "operation failed".
func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[suggest.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}
