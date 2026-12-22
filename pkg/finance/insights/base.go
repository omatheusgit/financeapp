package insights

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// LimitsModule reads the month status through the limits module.
type LimitsModule struct{}

// MonthItems implements Limits.
func (LimitsModule) MonthItems(ctx context.Context, uid int64, year, month int, loc *time.Location) ([]LimitItem, error) {
	status, err := limits.Default.Status(ctx, uid, year, month, loc)
	if err != nil {
		return nil, err
	}

	if len(status.Items) == 0 {
		return nil, nil
	}

	categories, err := limits.Default.Categories.ExpenseCategories(ctx, uid)
	if err != nil {
		return nil, err
	}

	names := make(map[int64]string, len(categories))
	for _, c := range categories {
		names[c.CategoryId] = c.Name
	}

	items := make([]LimitItem, 0, len(status.Items))
	for _, s := range status.Items {
		items = append(items, LimitItem{CategoryId: s.CategoryId, CategoryName: names[s.CategoryId], Spent: s.Spent, Limit: s.Limit})
	}

	return items, nil
}

// BaseTransactions counts transactions through the base service.
type BaseTransactions struct{}

// Count implements Transactions.
func (BaseTransactions) Count(ctx context.Context, uid int64, minUnix, maxUnix int64) (int64, error) {
	var minTime, maxTime int64
	if minUnix > 0 {
		minTime = utils.GetMinTransactionTimeFromUnixTime(minUnix)
	}
	if maxUnix > 0 {
		maxTime = utils.GetMaxTransactionTimeFromUnixTime(maxUnix)
	}

	return services.Transactions.GetTransactionCount(coreContext(ctx), uid, maxTime, minTime, 0, nil, nil, nil, false, "", "", core.MATCH_MODE_DEFAULT, false)
}

// Default wires the service to the finance modules and the base.
var Default = &Service{Goals: goals.Default, Limits: LimitsModule{}, Transactions: BaseTransactions{}, Savings: savings.Default}

// clientNow returns the current time in the client's time zone, or UTC when the client sent none.
func clientNow(c *core.WebContext) time.Time {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		loc = time.UTC
	}

	return time.Now().In(loc)
}

// DailyHandler returns the daily insights and mood of the current user.
func DailyHandler(c *core.WebContext) (any, *errs.Error) {
	result, err := Default.Daily(c, c.GetCurrentUid(), clientNow(c))
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[insights.DailyHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
