package achievements

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// BaseLedger reads through the base services.
type BaseLedger struct{}

// Transactions implements Ledger.
func (BaseLedger) Transactions(ctx context.Context, uid int64, ids []int64) ([]*models.Transaction, error) {
	return services.Transactions.GetTransactionsByTransactionIds(coreContext(ctx), uid, ids)
}

// Account implements Ledger.
func (BaseLedger) Account(ctx context.Context, uid, accountId int64) (*models.Account, error) {
	return services.Accounts.GetAccountByAccountId(coreContext(ctx), uid, accountId)
}

// DefaultCurrency implements Ledger.
func (BaseLedger) DefaultCurrency(ctx context.Context, uid int64) (string, error) {
	user, err := services.Users.GetUserById(coreContext(ctx), uid)
	if err != nil {
		return "", err
	}

	return user.DefaultCurrency, nil
}

// Default wires the service to the finance modules and the base.
var Default = &Service{Plans: installments.XormStore{}, Goals: goals.Default, Cards: cards.Default, Ledger: BaseLedger{},
	History: &History{Results: XormStore{}, Money: BaseMoney{}, Limits: limits.Default, Dues: BaseDues{}, Reserve: BaseReserve{}}}

// ListHandler returns the achievements of the current user.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		loc = time.UTC
	}

	result, err := Default.List(c, c.GetCurrentUid(), time.Now().In(loc))
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[achievements.ListHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	if result.stored > 0 {
		now := time.Now().In(loc)
		audit.Record(c, c.GetCurrentUid(), audit.EntityAchievement, monthOf(now).add(-1).String(), audit.ActionCreate,
			map[string]any{"results": result.stored})
	}

	return result, nil
}
