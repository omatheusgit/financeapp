package investments

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/currentbalance"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

const (
	holdingIcon  = 100
	holdingColor = "2d93a8"
)

// BaseOpener creates and changes accounts through the base account service.
type BaseOpener struct{}

// CreateAccount implements AccountWriter.
func (BaseOpener) CreateAccount(ctx context.Context, uid int64, name, currency string, now time.Time) (int64, error) {
	c := coreContext(ctx)
	order, err := services.Accounts.GetMaxDisplayOrder(c, uid, models.ACCOUNT_CATEGORY_INVESTMENT)
	if err != nil {
		return 0, err
	}

	account := &models.Account{
		Uid: uid, Name: name, DisplayOrder: order + 1, Category: models.ACCOUNT_CATEGORY_INVESTMENT,
		Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Icon: holdingIcon, Color: holdingColor, Currency: currency,
		Extend: &models.AccountExtend{},
	}
	if err := services.Accounts.CreateAccounts(c, account, now.Unix(), nil, nil, now.Location()); err != nil {
		return 0, err
	}

	return account.AccountId, nil
}

// Rename implements AccountWriter.
func (BaseOpener) Rename(ctx context.Context, uid, accountId int64, name string, loc *time.Location) error {
	c := coreContext(ctx)
	account, err := services.Accounts.GetAccountByAccountId(c, uid, accountId)
	if err != nil {
		return err
	}

	account.Name = name
	return services.Accounts.ModifyAccounts(c, account, []*models.Account{account}, nil, nil, nil, false, loc)
}

// DeleteAccount implements AccountWriter.
func (BaseOpener) DeleteAccount(ctx context.Context, uid, accountId int64) error {
	return services.Accounts.DeleteAccount(coreContext(ctx), uid, accountId)
}

// HideAccount implements AccountWriter.
func (BaseOpener) HideAccount(ctx context.Context, uid, accountId int64) error {
	return services.Accounts.HideAccount(coreContext(ctx), uid, []int64{accountId}, true)
}

// BaseAdjuster sets balances the way "balance of today" does (pkg/finance/currentbalance): the
// opening balance of the account absorbs the difference.
type BaseAdjuster struct{}

// SetBalance implements Adjuster.
func (BaseAdjuster) SetBalance(ctx context.Context, uid, accountId, target int64, now time.Time) (int64, error) {
	return services.Transactions.SetBalanceAt(coreContext(ctx), uid, accountId, target, currentbalance.EndOfToday(now), now.Location())
}

// Default wires the service to the base database and services.
var Default = &Service{Store: XormStore{}, Accounts: savings.BaseAccounts{}, Opener: BaseOpener{}, Ledger: savings.BaseLedger{},
	Writer: savings.BaseWriter{}, Balances: BaseAdjuster{}}

// A holding cannot be turned into a savings box.
func init() {
	savings.Default.Reserved = Default.IsHolding
}
