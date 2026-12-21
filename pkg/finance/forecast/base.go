package forecast

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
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

	accounts, err := services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
	if err != nil {
		return nil, err
	}

	currencies := make(map[int64]string, len(accounts))
	for _, a := range accounts {
		currencies[a.AccountId] = a.Currency
	}

	result := make([]Payable, 0, len(occurrences))
	for _, o := range occurrences {
		// A bill without account (0) is in the default currency (empty currency).
		result = append(result, Payable{Amount: o.ExpectedAmount, Currency: currencies[o.AccountId], Paid: o.Paid})
	}

	return result, nil
}

// CardsModule reads statements through the cards module. Installments generated on a card
// account are already inside its statements, so they are not added again. Installments that
// are not generated yet are added by InstallmentsModule only for plans on non-card accounts;
// not yet generated installments of card plans are NOT counted anywhere (their statement
// amount only includes generated transactions).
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

// InstallmentsModule reads the installment plans through the installments store and the
// account currencies through Accounts. It counts only installments that are not generated
// yet (no transaction), due after now and within the month, of plans on accounts that are
// not credit cards. Due dates come from Plan.DueDate and amounts from installments.Split.
type InstallmentsModule struct {
	Store    installments.Store
	Accounts Accounts
}

// MonthInstallments implements Installments.
func (m InstallmentsModule) MonthInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error) {
	plans, err := m.Store.ListActivePlans(ctx, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := m.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	byId := make(map[int64]*models.Account, len(accounts))
	for _, a := range accounts {
		byId[a.AccountId] = a
	}

	result := make([]Payable, 0)
	for _, plan := range plans {
		account := byId[plan.AccountId]
		if account == nil || account.Deleted || account.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD {
			continue
		}

		parts, err := installments.Split(plan.TotalAmount, plan.Count)
		if err != nil {
			return nil, err
		}

		created, err := m.Store.CreatedNumbers(ctx, plan)
		if err != nil {
			return nil, err
		}

		done := make(map[int]bool, len(created))
		for _, n := range created {
			done[n] = true
		}

		for n := plan.AlreadyPaid + 1; n <= plan.Count; n++ {
			due := plan.DueDate(n).In(loc)
			if due.Year() > year || (due.Year() == year && int(due.Month()) > month) {
				break
			}

			if done[n] || !due.After(now) || due.Year() != year || int(due.Month()) != month {
				continue
			}

			result = append(result, Payable{Amount: parts[n-1], Currency: account.Currency})
		}
	}

	return result, nil
}

// Default wires the service to the base and to the finance modules.
var Default = &Service{
	Accounts:     BaseAccounts{},
	Bills:        BillsModule{},
	Cards:        CardsModule{},
	Installments: InstallmentsModule{Store: installments.XormStore{}, Accounts: BaseAccounts{}},
	History:      BaseHistory{},
}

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
