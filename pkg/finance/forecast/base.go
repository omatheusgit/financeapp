package forecast

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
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

// BaseAccounts reads accounts and the default currency through the base services.
type BaseAccounts struct{}

// ListAccounts implements Accounts.
func (BaseAccounts) ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error) {
	return services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
}

// DefaultCurrency implements Accounts.
func (BaseAccounts) DefaultCurrency(ctx context.Context, uid int64) (string, error) {
	user, err := services.Users.GetUserById(coreContext(ctx), uid)
	if err != nil {
		return "", err
	}

	return user.DefaultCurrency, nil
}

// BillsModule reads bills through the bills module.
type BillsModule struct{}

// MonthBills implements Bills.
func (BillsModule) MonthBills(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error) {
	occurrences, apiErr := bills.Default.ListMonth(ctx, uid, year, month, now, loc)
	if apiErr != nil {
		return nil, apiErr
	}

	result := make([]Payable, 0, len(occurrences))
	for _, o := range occurrences {
		result = append(result, Payable{Amount: o.ExpectedAmount, Paid: o.Paid})
	}

	return result, nil
}

// CardsModule reads statements through the cards module. Installments are already inside the
// statements, so they are never added again.
type CardsModule struct{}

// MonthStatements implements Cards.
func (CardsModule) MonthStatements(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error) {
	list, err := cards.Default.ListCards(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	result := make([]Payable, 0, len(list))
	for _, card := range list {
		if card.Statement == nil {
			continue
		}

		result = append(result, Payable{
			Amount:   card.Statement.Amount,
			Currency: card.Currency,
			Paid:     card.Statement.Status == cards.StatusPaid,
		})
	}

	return result, nil
}

// Default wires the service to the base and to the finance modules.
var Default = &Service{Accounts: BaseAccounts{}, Bills: BillsModule{}, Cards: CardsModule{}}

// SafeToSpendHandler returns the safe-to-spend numbers of the current month for the current user.
func SafeToSpendHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.SafeToSpend(c, c.GetCurrentUid(), time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[forecast.SafeToSpendHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
