package bills

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// BaseReferences checks accounts and categories through the base services.
type BaseReferences struct{}

// CheckAccount implements References.
func (BaseReferences) CheckAccount(ctx context.Context, uid, accountId int64) *errs.Error {
	account, err := services.Accounts.GetAccountByAccountId(coreContext(ctx), uid, accountId)
	if err != nil {
		account = nil
	}

	return CheckAccount(account, uid)
}

// CheckCategory implements References.
func (BaseReferences) CheckCategory(ctx context.Context, uid, categoryId int64) *errs.Error {
	category, err := services.TransactionCategories.GetCategoryByCategoryId(coreContext(ctx), uid, categoryId)
	if err != nil {
		category = nil
	}

	return CheckCategory(category, uid)
}

// CheckAccount returns an error when a bill cannot use the account: not found or not owned (nil),
// deleted, a parent account or hidden.
func CheckAccount(account *models.Account, uid int64) *errs.Error {
	if account == nil || account.Uid != uid || account.Deleted {
		return errs.ErrAccountNotFound
	}
	if account.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return errs.ErrCannotAddTransactionToParentAccount
	}
	if account.Hidden {
		return errs.ErrCannotAddTransactionToHiddenAccount
	}

	return nil
}

// CheckCategory returns an error when a bill cannot use the category: not found or not owned (nil),
// deleted, not an expense category or a primary category.
func CheckCategory(category *models.TransactionCategory, uid int64) *errs.Error {
	if category == nil || category.Uid != uid || category.Deleted {
		return errs.ErrTransactionCategoryNotFound
	}
	if category.Type != models.CATEGORY_TYPE_EXPENSE {
		return errs.ErrTransactionCategoryTypeInvalid
	}
	if category.ParentCategoryId == models.LevelOneTransactionCategoryParentId {
		return errs.ErrCannotUsePrimaryCategoryForTransaction
	}

	return nil
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, References: BaseReferences{}, Expenses: BaseExpenses{}}
