package suggest

import (
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const (
	lookbackMonths = 12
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

// Category suggests a visible subcategory for the description from the last 12 months.
func Category(c core.Context, uid int64, comment string, transactionType models.TransactionType, now time.Time) (int64, bool, error) {
	kind := models.CATEGORY_TYPE_EXPENSE
	if transactionType == models.TRANSACTION_TYPE_INCOME {
		kind = models.CATEGORY_TYPE_INCOME
	}

	categories, err := services.TransactionCategories.GetAllCategoriesByUid(c, uid, kind, -1)
	if err != nil {
		return 0, false, err
	}

	hidden := make(map[int64]bool, len(categories))
	for _, category := range categories {
		hidden[category.CategoryId] = category.Hidden
	}

	allowed := make(map[int64]bool, len(categories))
	for _, category := range categories {
		parent := category.ParentCategoryId
		if parent != models.LevelOneTransactionCategoryParentId && !category.Hidden && !hidden[parent] {
			allowed[category.CategoryId] = true
		}
	}

	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(now.Unix()), utils.GetMinTransactionTimeFromUnixTime(now.AddDate(0, -lookbackMonths, 0).Unix()),
		transactionType, nil, nil, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return 0, false, err
	}

	entries := make([]Entry, 0, len(transactions))
	for _, t := range transactions {
		entries = append(entries, Entry{Comment: t.Comment, CategoryId: t.CategoryId, Time: utils.GetUnixTimeFromTransactionTime(t.TransactionTime)})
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
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[suggest.CategoryHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return &Result{CategoryId: id}, nil
}
