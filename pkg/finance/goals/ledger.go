package goals

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// BaseLedger reads transactions and accounts through the base services.
type BaseLedger struct{}

// GetTransaction implements Ledger.
func (BaseLedger) GetTransaction(ctx context.Context, uid int64, transactionId int64) (*models.Transaction, error) {
	return services.Transactions.GetTransactionByTransactionId(coreContext(ctx), uid, transactionId)
}

// GetTransactions implements Ledger.
func (BaseLedger) GetTransactions(ctx context.Context, uid int64, transactionIds []int64) ([]*models.Transaction, error) {
	if len(transactionIds) == 0 {
		return nil, nil
	}

	return services.Transactions.GetTransactionsByTransactionIds(coreContext(ctx), uid, transactionIds)
}

// CheckAccount implements Ledger.
func (BaseLedger) CheckAccount(ctx context.Context, uid int64, accountId int64) error {
	account, err := services.Accounts.GetAccountByAccountId(coreContext(ctx), uid, accountId)
	if err != nil || account == nil {
		return errs.ErrAccountNotFound
	}

	return nil
}

// Default wires the service to the base database and ledger.
var Default = &Service{Store: XormStore{}, Ledger: BaseLedger{}}
