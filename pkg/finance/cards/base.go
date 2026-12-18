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

// BaseLedger reads transactions through the base transaction service.
type BaseLedger struct{}

const ledgerPageSize = 250

// Transactions implements Ledger.
func (BaseLedger) Transactions(ctx context.Context, uid, accountId int64, start, end time.Time) ([]*models.Transaction, error) {
	minTime := utils.GetMinTransactionTimeFromUnixTime(start.Unix())
	maxTime := utils.GetMaxTransactionTimeFromUnixTime(end.Unix())

	return services.Transactions.GetAllSpecifiedTransactions(coreContext(ctx), uid, maxTime, minTime, 0, nil, []int64{accountId}, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, ledgerPageSize, false)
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

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Accounts: BaseAccounts{}, Ledger: BaseLedger{}}
