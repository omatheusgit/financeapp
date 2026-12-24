package insights

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/finance/recurring"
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
	children := make(map[int64][]int64, len(categories))
	for _, c := range categories {
		names[c.CategoryId] = c.Name
		children[c.ParentCategoryId] = append(children[c.ParentCategoryId], c.CategoryId)
	}

	items := make([]LimitItem, 0, len(status.Items))
	for _, s := range status.Items {
		items = append(items, LimitItem{CategoryId: s.CategoryId, CategoryName: names[s.CategoryId], Spent: s.Spent, Limit: s.Limit,
			CategoryIds: append([]int64{s.CategoryId}, children[s.CategoryId]...)})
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

// BaseMembers reads the registration time through the base service.
type BaseMembers struct{}

// RegisteredAt implements Members.
func (BaseMembers) RegisteredAt(ctx context.Context, uid int64) (int64, error) {
	user, err := services.Users.GetUserById(coreContext(ctx), uid)
	if err != nil {
		return 0, err
	}

	return user.CreatedUnixTime, nil
}

// MoneyModule reads the month through the forecast and bills modules.
type MoneyModule struct{}

// Status implements Money.
func (MoneyModule) Status(ctx context.Context, uid int64, now time.Time) (bool, int, []string, error) {
	safe, err := forecast.Default.SafeToSpend(ctx, uid, now, now.Location())
	if err != nil {
		return false, 0, nil, err
	}

	upcoming, err := forecast.Default.Upcoming(ctx, uid, now, now.Location())
	if err != nil {
		return false, 0, nil, err
	}

	overdue := 0
	for _, item := range upcoming.Items {
		if item.DueUnixTime != 0 && item.DaysUntil < 0 {
			overdue++
		}
	}

	list, apiErr := bills.Default.ListBills(ctx, uid)
	if apiErr != nil {
		return false, 0, nil, apiErr
	}

	names := make([]string, 0, len(list))
	for _, b := range list {
		names = append(names, b.Name)
	}

	return safe.SafeToSpend < 0, overdue, names, nil
}

// RecurringModule reads the repeated expenses through the recurring module.
type RecurringModule struct{}

// Expected implements Repeated.
func (RecurringModule) Expected(ctx context.Context, uid int64, now time.Time) ([]Expected, error) {
	result, err := recurring.Default.Detect(ctx, uid, now, now.Location())
	if err != nil {
		return nil, err
	}

	expected := make([]Expected, 0, len(result.Items))
	for _, item := range result.Items {
		if item.Status == recurring.StatusActive && item.Name != "" {
			expected = append(expected, Expected{Name: item.Name, NextUnix: item.NextTime, CategoryId: item.CategoryId,
				Amount: item.Amount, PreviousAmount: item.PreviousAmount, LastUnix: item.LastTime, Fixed: item.Fixed,
				NewPrice: item.PriceChanged && item.SteadyBefore})
		}
	}

	return expected, nil
}

// LedgerModule reads the expenses the same way the recurring module does.
type LedgerModule struct{}

// Expenses implements Ledger.
func (LedgerModule) Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Expense, error) {
	entries, _, err := recurring.BaseSource{}.Expenses(ctx, uid, from, to)
	if err != nil {
		return nil, err
	}

	expenses := make([]Expense, 0, len(entries))
	for _, e := range entries {
		expenses = append(expenses, Expense{Unix: e.Time, Amount: e.Amount, CategoryId: e.CategoryId, Comment: e.Comment})
	}

	return expenses, nil
}

// Default wires the service to the finance modules and the base.
var Default = &Service{Goals: goals.Default, Limits: LimitsModule{}, Transactions: BaseTransactions{}, Savings: savings.Default,
	Money: MoneyModule{}, Repeated: RecurringModule{}, Ledger: LedgerModule{}, Members: BaseMembers{}}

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
