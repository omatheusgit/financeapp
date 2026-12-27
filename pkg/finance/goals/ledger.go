package goals

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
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

// ListAccounts implements Ledger.
func (BaseLedger) ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error) {
	return services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
}

// DefaultCurrency implements Ledger.
func (BaseLedger) DefaultCurrency(ctx context.Context, uid int64) (string, error) {
	user, err := services.Users.GetUserById(coreContext(ctx), uid)
	if err != nil {
		return "", err
	}

	return user.DefaultCurrency, nil
}

// SavingsJars reads the savings boxes through the savings module.
type SavingsJars struct{ Savings *savings.Service }

// BoxAccountIds implements Jars.
func (j SavingsJars) BoxAccountIds(ctx context.Context, uid int64) ([]int64, error) {
	boxes, err := j.Savings.Store.ListBoxes(ctx, uid)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(boxes))
	for _, b := range boxes {
		ids = append(ids, b.AccountId)
	}

	return ids, nil
}

// JarValue implements Jars.
func (j SavingsJars) JarValue(ctx context.Context, uid, accountId int64, now time.Time) (JarValue, error) {
	box, err := j.Savings.GetBox(ctx, uid, accountId, now)
	if err != nil {
		return JarValue{}, err
	}

	return JarValue{Value: max(box.Expected, 0), Net: max(box.Redemption.Net, 0)}, nil
}

// BaseAccountWriter creates savings accounts through the base account service.
type BaseAccountWriter struct{}

// CreateSavingsAccount implements AccountWriter.
func (BaseAccountWriter) CreateSavingsAccount(ctx context.Context, uid int64, a NewAccount, now time.Time) (int64, error) {
	c := coreContext(ctx)
	order, err := services.Accounts.GetMaxDisplayOrder(c, uid, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT)
	if err != nil {
		return 0, err
	}

	color := a.Color
	if color == "" {
		color = "000000"
	}

	account := &models.Account{
		Uid: uid, Name: a.Name, DisplayOrder: order + 1, Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT,
		Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Icon: max(a.Icon, 1), Color: color, Currency: a.Currency,
		Extend: &models.AccountExtend{},
	}
	if err := services.Accounts.CreateAccounts(c, account, now.Unix(), nil, nil, now.Location()); err != nil {
		return 0, err
	}

	return account.AccountId, nil
}

// DeleteAccount implements AccountWriter.
func (BaseAccountWriter) DeleteAccount(ctx context.Context, uid, accountId int64) error {
	return services.Accounts.DeleteAccount(coreContext(ctx), uid, accountId)
}

// Default wires the service to the base database and ledger.
var Default = &Service{Store: XormStore{}, Ledger: BaseLedger{}, Jars: SavingsJars{savings.Default},
	Writer: savings.BaseWriter{}, Boxes: savings.Default, Accounts: BaseAccountWriter{}}

func init() {
	savings.Default.AfterDelete = Default.UnlinkJar
}
