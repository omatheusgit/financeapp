package forecast

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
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

	return billPayables(ctx, uid, occurrences)
}

// OverdueBills implements Bills.
func (BillsModule) OverdueBills(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error) {
	occurrences, apiErr := bills.Default.ListUnpaidBefore(ctx, uid, year, month, now, loc)
	if apiErr != nil {
		return nil, apiErr
	}

	return billPayables(ctx, uid, occurrences)
}

func billPayables(ctx context.Context, uid int64, occurrences []*bills.OccurrenceView) ([]Payable, error) {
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
		result = append(result, Payable{AccountId: o.AccountId, Amount: o.ExpectedAmount, Currency: currencies[o.AccountId], Paid: o.Paid,
			Name: o.Name, DueUnixTime: o.DueUnixTime, CategoryId: o.CategoryId})
	}

	return result, nil
}

// BoxesModule reads the savings boxes through the savings store.
type BoxesModule struct{ Store savings.Store }

// BoxAccountIds implements Boxes.
func (m BoxesModule) BoxAccountIds(ctx context.Context, uid int64) ([]int64, error) {
	boxes, err := m.Store.ListBoxes(ctx, uid)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(boxes))
	for _, b := range boxes {
		ids = append(ids, b.AccountId)
	}

	return ids, nil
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

			Name:          card.Name,
			DueUnixTime:   card.Statement.DueUnixTime,
			CardAccountId: card.AccountId,
		})
	}

	return result, nil
}

// UnscheduledCardIds implements UnscheduledCards.
func (CardsModule) UnscheduledCardIds(ctx context.Context, uid int64, now time.Time, loc *time.Location) ([]int64, error) {
	local := now.In(loc)
	list, err := cards.Default.ListCards(ctx, uid, local.Year(), int(local.Month()), now, loc)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(list))
	for _, card := range list {
		if card.Statement == nil {
			ids = append(ids, card.AccountId)
		}
	}

	return ids, nil
}

// InstallmentsModule reads the installment plans through the installments store and the
// account currencies through Accounts. It counts only installments that are not generated
// yet (no transaction), late ones included, of plans on accounts that are not credit cards. Due dates come from Plan.DueDate and amounts from installments.Split.
type InstallmentsModule struct {
	Store    installments.Store
	Accounts Accounts
}

// MonthInstallments implements Installments.
func (m InstallmentsModule) MonthInstallments(ctx context.Context, uid int64, year, month int, _ time.Time, loc *time.Location) ([]Payable, error) {
	return m.pending(ctx, uid, loc, func(due int) bool { return due == year*12+month }, year*12+month)
}

// OverdueInstallments implements Installments.
func (m InstallmentsModule) OverdueInstallments(ctx context.Context, uid int64, year, month int, _ time.Time, loc *time.Location) ([]Payable, error) {
	return m.pending(ctx, uid, loc, func(due int) bool { return due < year*12+month }, year*12+month)
}

// pending returns the not yet generated installments whose due month (year*12+month) is wanted
// and not after last.
func (m InstallmentsModule) pending(ctx context.Context, uid int64, loc *time.Location, wanted func(int) bool, last int) ([]Payable, error) {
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
			dueMonth := due.Year()*12 + int(due.Month())
			if dueMonth > last {
				break
			}

			if done[n] || !wanted(dueMonth) {
				continue
			}

			result = append(result, Payable{AccountId: plan.AccountId, Amount: parts[n-1], Currency: account.Currency,
				Name: plan.Description, DueUnixTime: due.Unix(), CategoryId: plan.CategoryId})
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
	Boxes:        BoxesModule{Store: savings.XormStore{}},
	Company:      company.Default,
	History:      BaseHistory{Company: company.Default},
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

// UpcomingHandler returns the late payments and the ones due in the next days.
func UpcomingHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Upcoming(c, c.GetCurrentUid(), time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[forecast.UpcomingHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
