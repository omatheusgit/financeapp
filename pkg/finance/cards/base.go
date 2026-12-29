package cards

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// BaseAccounts reads accounts through the base account service.
type BaseAccounts struct{}

// GetAccount implements Accounts.
func (BaseAccounts) GetAccount(ctx context.Context, uid, accountId int64) (*models.Account, error) {
	return services.Accounts.GetAccountByAccountId(coreContext(ctx), uid, accountId)
}

// ListAccounts implements Accounts.
func (BaseAccounts) ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error) {
	return services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
}

// SetStatementDate implements Accounts.
func (BaseAccounts) SetStatementDate(ctx context.Context, account *models.Account, day int) error {
	if account.Extend == nil {
		account.Extend = &models.AccountExtend{}
	}
	account.Extend.CreditCardStatementDate = &day

	return services.Accounts.UpdateAccountExtend(coreContext(ctx), account.Uid, account)
}

// BaseLedger reads transactions through the base transaction service.
type BaseLedger struct{}

const ledgerPageSize = 250

// Transactions implements Ledger.
func (BaseLedger) Transactions(ctx context.Context, uid, accountId int64, start, end time.Time) ([]*models.Transaction, error) {
	minTime := utils.GetMinTransactionTimeFromUnixTime(start.Unix())
	maxTime := utils.GetMaxTransactionTimeFromUnixTime(end.Unix())

	return services.Transactions.GetAllSpecifiedTransactions(coreContext(ctx), uid, maxTime, minTime, 0, nil, []int64{accountId}, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, ledgerPageSize, false)
}

// OpeningBalance implements Ledger.
func (BaseLedger) OpeningBalance(ctx context.Context, uid, accountId int64) (*models.Transaction, error) {
	list, err := services.Transactions.GetAllSpecifiedTransactions(coreContext(ctx), uid, 0, 0, models.TRANSACTION_TYPE_MODIFY_BALANCE, nil, []int64{accountId}, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, ledgerPageSize, false)
	if err != nil || len(list) == 0 {
		return nil, err
	}

	return list[0], nil
}

// TransactionExists implements Ledger.
func (BaseLedger) TransactionExists(ctx context.Context, uid, transactionId int64) (bool, error) {
	t, err := services.Transactions.GetTransactionByTransactionId(coreContext(ctx), uid, transactionId)
	if errors.Is(err, errs.ErrTransactionNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return t != nil, nil
}

// BaseTransfers creates and deletes statement payment transfers through the base transaction
// service, so balances are updated exactly like a manual transfer.
type BaseTransfers struct{}

// DefaultCategoryId implements Transfers.
func (BaseTransfers) DefaultCategoryId(ctx context.Context, uid int64) (int64, error) {
	categories, err := services.TransactionCategories.GetAllCategoriesByUid(coreContext(ctx), uid, models.CATEGORY_TYPE_TRANSFER, -1)
	if err != nil {
		return 0, err
	}

	return PickTransferCategory(categories), nil
}

// CreateTransfer implements Transfers.
func (BaseTransfers) CreateTransfer(ctx context.Context, p PaymentTransfer) (int64, error) {
	c := coreContext(ctx)

	tx := &models.Transaction{
		Uid:                  p.Uid,
		Type:                 models.TRANSACTION_DB_TYPE_TRANSFER_OUT,
		CategoryId:           p.CategoryId,
		AccountId:            p.SourceAccountId,
		RelatedAccountId:     p.CardAccountId,
		TransactionTime:      utils.GetMinTransactionTimeFromUnixTime(p.UnixTime),
		TimezoneUtcOffset:    p.TimezoneUtcOffset,
		Amount:               p.Amount,
		RelatedAccountAmount: p.Amount,
		Comment:              p.Comment,
		CreatedIp:            c.ClientIP(),
	}

	if err := services.Transactions.CreateTransaction(c, tx, nil, nil); err != nil {
		return 0, err
	}

	return tx.TransactionId, nil
}

// DeleteTransfer implements Transfers.
func (BaseTransfers) DeleteTransfer(ctx context.Context, uid, transactionId int64) error {
	return services.Transactions.DeleteTransaction(coreContext(ctx), uid, transactionId)
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Accounts: BaseAccounts{}, Ledger: BaseLedger{}, Transfers: BaseTransfers{}, Declared: BaseDeclared{}}
