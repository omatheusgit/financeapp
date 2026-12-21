package savings

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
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

// BaseLedger reads transactions through the base transaction service.
type BaseLedger struct{}

const ledgerPageSize = 250

// AccountTransactions implements Ledger.
func (BaseLedger) AccountTransactions(ctx context.Context, uid, accountId int64) ([]*models.Transaction, error) {
	return services.Transactions.GetAllSpecifiedTransactions(coreContext(ctx), uid, 0, 0, 0, nil, []int64{accountId}, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, ledgerPageSize, true)
}

// BaseWriter creates transactions through the base transaction service, so balances change
// exactly like a manual entry.
type BaseWriter struct{}

// DefaultCategoryId implements Writer.
func (BaseWriter) DefaultCategoryId(ctx context.Context, uid int64, kind string) (int64, error) {
	categoryType := models.CATEGORY_TYPE_TRANSFER
	if kind == CheckYield {
		categoryType = models.CATEGORY_TYPE_INCOME
	}

	categories, err := services.TransactionCategories.GetAllCategoriesByUid(coreContext(ctx), uid, categoryType, -1)
	if err != nil {
		return 0, err
	}

	if kind == CheckYield {
		return PickYieldCategory(categories), nil
	}

	return PickTransferCategory(categories), nil
}

// Create implements Writer.
func (BaseWriter) Create(ctx context.Context, t NewTransaction) (int64, error) {
	c := coreContext(ctx)

	if t.Kind == CheckOpening {
		return createOpening(c, t)
	}

	tx := &models.Transaction{
		Uid:               t.Uid,
		CategoryId:        t.CategoryId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(t.UnixTime),
		TimezoneUtcOffset: t.TimezoneUtcOffset,
		Amount:            t.Amount,
		Comment:           t.Comment,
		CreatedIp:         c.ClientIP(),
	}

	switch t.Kind {
	case CheckYield:
		tx.Type = models.TRANSACTION_DB_TYPE_INCOME
		tx.AccountId = t.BoxAccountId
	case CheckDeposit:
		tx.Type = models.TRANSACTION_DB_TYPE_TRANSFER_OUT
		tx.AccountId = t.OtherAccountId
		tx.RelatedAccountId = t.BoxAccountId
		tx.RelatedAccountAmount = t.Amount
	case CheckWithdrawal:
		tx.Type = models.TRANSACTION_DB_TYPE_TRANSFER_OUT
		tx.AccountId = t.BoxAccountId
		tx.RelatedAccountId = t.OtherAccountId
		tx.RelatedAccountAmount = t.Amount
	default:
		return 0, errInvalid("unknown transaction kind")
	}

	if err := services.Transactions.CreateTransaction(c, tx, nil, nil); err != nil {
		return 0, err
	}

	if t.Kind == CheckDeposit {
		// The box side of a deposit is the transfer-in row.
		return tx.RelatedId, nil
	}

	return tx.TransactionId, nil
}

// createOpening creates a balance modification transaction. In the base, Amount of such a row is
// the new balance of the account and RelatedAccountAmount the change (new balance - old balance),
// which is what the account balance, the ledger and Movements read. So the new balance is the
// current balance plus the initial value ("amount to add"). The base only accepts it on an account
// without transactions, has no category and ignores it in income and expense statistics.
func createOpening(c core.Context, t NewTransaction) (int64, error) {
	account, err := services.Accounts.GetAccountByAccountId(c, t.Uid, t.BoxAccountId)
	if err != nil {
		return 0, err
	}

	tx := &models.Transaction{
		Uid:               t.Uid,
		Type:              models.TRANSACTION_DB_TYPE_MODIFY_BALANCE,
		AccountId:         t.BoxAccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(t.UnixTime),
		TimezoneUtcOffset: t.TimezoneUtcOffset,
		Amount:            account.Balance + t.Amount,
		Comment:           t.Comment,
		CreatedIp:         c.ClientIP(),
	}

	if err := services.Transactions.CreateTransaction(c, tx, nil, nil); err != nil {
		return 0, err
	}

	return tx.TransactionId, nil
}

// Delete implements Writer. The base deletes a transfer only through its transfer-out row, so
// the box side of a deposit (transfer in) is deleted through its related row.
func (BaseWriter) Delete(ctx context.Context, uid, transactionId int64) error {
	c := coreContext(ctx)

	tx, err := services.Transactions.GetTransactionByTransactionId(c, uid, transactionId)
	if err != nil {
		return err
	}
	if tx.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN {
		transactionId = tx.RelatedId
	}

	return services.Transactions.DeleteTransaction(c, uid, transactionId)
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Accounts: BaseAccounts{}, Ledger: BaseLedger{}, Writer: BaseWriter{}, Estimator: RateEstimator{Rates: rates.Default}, Months: XormStore{}, Rates: rates.Default, Ipca: rates.Default}
