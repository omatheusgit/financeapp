package cards

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// declaredIcon and declaredColor are the look of the category of the expense not detailed.
const (
	declaredIcon  = repaymentIcon
	declaredColor = "8e8e93"
)

// reconciling marks the writes of Reconcile itself, so they do not start it again.
type reconciling struct{ core.Context }

// BaseDeclared writes the expense not detailed through the base transaction service.
type BaseDeclared struct{}

// Get implements DeclaredLedger.
func (BaseDeclared) Get(ctx context.Context, uid, transactionId int64) (*models.Transaction, error) {
	t, err := services.Transactions.GetTransactionByTransactionId(coreContext(ctx), uid, transactionId)
	if errors.Is(err, errs.ErrTransactionNotFound) {
		return nil, nil
	}

	return t, err
}

// Create implements DeclaredLedger.
func (BaseDeclared) Create(ctx context.Context, e DeclaredExpense) (int64, error) {
	c := reconciling{coreContext(ctx)}

	categoryId, err := declaredCategory(c, e.Uid)
	if err != nil {
		return 0, err
	}

	t := &models.Transaction{
		Uid:               e.Uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        categoryId,
		AccountId:         e.CardAccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(e.UnixTime),
		TimezoneUtcOffset: e.TimezoneUtcOffset,
		Amount:            e.Amount,
		Comment:           e.Comment,
		CreatedIp:         c.ClientIP(),
	}

	if err := services.Transactions.CreateTransaction(c, t, nil, nil); err != nil {
		return 0, err
	}

	return t.TransactionId, nil
}

// Update implements DeclaredLedger.
func (BaseDeclared) Update(ctx context.Context, t *models.Transaction) error {
	return services.Transactions.ModifyTransaction(reconciling{coreContext(ctx)}, t, false, 0, nil, nil, nil, nil)
}

// Delete implements DeclaredLedger.
func (BaseDeclared) Delete(ctx context.Context, uid, transactionId int64) error {
	return services.Transactions.DeleteTransaction(reconciling{coreContext(ctx)}, uid, transactionId)
}

// declaredCategory returns the sub category of the expense not detailed, creating it when the
// user has none that can be used.
func declaredCategory(c core.Context, uid int64) (int64, error) {
	categories, err := services.TransactionCategories.GetAllCategoriesByUid(c, uid, models.CATEGORY_TYPE_EXPENSE, -1)
	if err != nil {
		return 0, err
	}

	parents := make(map[int64]bool)
	for _, category := range categories {
		if category.Name == DeclaredCategoryName && category.ParentCategoryId == models.LevelOneTransactionCategoryParentId && !category.Hidden {
			parents[category.CategoryId] = true
		}
	}
	for _, category := range categories {
		if category.Name == DeclaredCategoryName && parents[category.ParentCategoryId] && !category.Hidden {
			return category.CategoryId, nil
		}
	}

	order, err := services.TransactionCategories.GetMaxDisplayOrder(c, uid, models.CATEGORY_TYPE_EXPENSE)
	if err != nil {
		return 0, err
	}

	newCategory := func(displayOrder int32) *models.TransactionCategory {
		return &models.TransactionCategory{Uid: uid, Type: models.CATEGORY_TYPE_EXPENSE, Name: DeclaredCategoryName,
			DisplayOrder: displayOrder, Icon: declaredIcon, Color: declaredColor}
	}
	parent, child := newCategory(order+1), newCategory(1)

	if _, err := services.TransactionCategories.CreateCategories(c, uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}}); err != nil {
		return 0, err
	}

	return child.CategoryId, nil
}

// reconcileAfterChange follows the changes of the base transactions (see services.Transactions.OnAccountsChanged).
func reconcileAfterChange(c core.Context, uid int64, accountIds []int64) {
	if _, own := c.(reconciling); own {
		return
	}

	if err := Default.Reconcile(c, uid, accountIds, time.Now()); err != nil {
		log.Errorf(c, "[cards.reconcileAfterChange] failed to update the informed statements of user \"uid:%d\", because %s", uid, err.Error())
	}
}

func init() {
	services.Transactions.OnAccountsChanged = reconcileAfterChange
}
