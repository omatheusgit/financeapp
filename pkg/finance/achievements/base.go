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
	"github.com/mayswind/ezbookkeeping/pkg/finance/reserve"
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
var Default = &Service{Plans: installments.XormStore{}, Goals: goals.Default, Cards: cards.Default, Ledger: BaseLedger{}, Seen: XormStore{},
	History: &History{Results: XormStore{}, Money: BaseMoney{}, Limits: limits.Default, Dues: BaseDues{}, Reserve: reserve.Default}}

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

	if result.seeded > 0 {
		audit.Record(c, c.GetCurrentUid(), audit.EntityAchievement, startKey, audit.ActionCreate,
			map[string]any{"seen": result.seeded})
	}

	return result, nil
}

// SeenRequest is the body of mark_seen.json.
type SeenRequest struct {
	Keys []string `json:"keys" binding:"required"`
}

// SeenResponse holds the keys this request was the first to record.
type SeenResponse struct {
	Marked []string `json:"marked"`
}

// SeenHandler records achievements as announced.
func SeenHandler(c *core.WebContext) (any, *errs.Error) {
	var req SeenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warnf(c, "[achievements.SeenHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	marked, err := Default.MarkSeen(c, c.GetCurrentUid(), req.Keys, time.Now())
	if err != nil {
		log.Errorf(c, "[achievements.SeenHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	if len(marked) > 0 {
		audit.Record(c, c.GetCurrentUid(), audit.EntityAchievement, marked[0], audit.ActionCreate,
			map[string]any{"seen": len(marked)})
	}

	return &SeenResponse{Marked: marked}, nil
}
