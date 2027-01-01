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
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/schedules"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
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
// account are already inside its statements, so they are not added again. The ones not
// generated yet are not owed today: only the projection adds them (PendingCardInstallments).
type CardsModule struct {
	// Plans is optional; nil means card installments are not projected.
	Plans installments.Store
}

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

		var others int64
		if card.Configured && card.Statement.Status != cards.StatusPaid {
			period := cards.StatementPeriod(card.ClosingDay, card.DueDay, year, time.Month(month), loc)
			others, err = thirdparty.AccountTotal(ctx, uid, card.AccountId, period.Start, period.End)
			if err != nil {
				return nil, err
			}
		}

		result = append(result, Payable{
			Others: others,
			// the card itself, so that the statement of a company card is left out
			AccountId: card.AccountId,
			Amount:    card.Statement.Amount,
			Currency:  card.Currency,
			Paid:      card.Statement.Status == cards.StatusPaid,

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

// PendingCardInstallments implements CardInstallments.
func (m CardsModule) PendingCardInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error) {
	if m.Plans == nil {
		return nil, nil
	}

	list, err := cards.Default.ListCards(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	plans, err := m.Plans.ListActivePlans(ctx, uid)
	if err != nil {
		return nil, err
	}

	created := make(map[int64][]int, len(plans))
	for _, plan := range plans {
		if created[plan.PlanId], err = m.Plans.CreatedNumbers(ctx, plan); err != nil {
			return nil, err
		}
	}

	others := func(plan *installments.Plan, number int, amount int64) (int64, error) {
		return planOthers(ctx, plan, number, amount)
	}

	return CardInstallmentPayables(list, plans, created, year, month, loc, others)
}

// OthersShare is the part of an installment that someone else pays back.
type OthersShare func(plan *installments.Plan, number int, amount int64) (int64, error)

func planOthers(ctx context.Context, plan *installments.Plan, number int, amount int64) (int64, error) {
	if installments.PlanOthers == nil {
		return 0, nil
	}

	return installments.PlanOthers(ctx, plan, number, amount)
}

// CardInstallmentPayables is what the installments not generated yet will add to the statements
// due in year/month: the ones dated inside each statement period (the month itself for a card
// without closing and due days). A paid statement takes nothing more, and an informed total
// already holds them up to the part not detailed.
func CardInstallmentPayables(list []*cards.CardView, plans []*installments.Plan, created map[int64][]int, year, month int, loc *time.Location, share OthersShare) ([]Payable, error) {
	result := make([]Payable, 0)

	for _, card := range list {
		statement := card.Statement
		if statement != nil && statement.Status == cards.StatusPaid {
			continue
		}

		start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
		end := start.AddDate(0, 1, 0).Add(-time.Second)
		if card.Configured {
			period := cards.StatementPeriod(card.ClosingDay, card.DueDay, year, time.Month(month), loc)
			start, end = period.Start, period.End
		}

		var total, others int64
		for _, plan := range plans {
			if plan.AccountId != card.AccountId {
				continue
			}

			parts, err := installments.Split(plan.TotalAmount, plan.Count)
			if err != nil {
				return nil, err
			}

			done := make(map[int]bool, len(created[plan.PlanId]))
			for _, n := range created[plan.PlanId] {
				done[n] = true
			}

			for n := plan.AlreadyPaid + 1; n <= plan.Count; n++ {
				due := plan.DueDate(n)
				if due.After(end) {
					break
				}

				if !done[n] && !due.Before(start) {
					total += parts[n-1]

					if share != nil {
						part, err := share(plan, n, parts[n-1])
						if err != nil {
							return nil, err
						}
						others += part
					}
				}
			}
		}

		if statement != nil && statement.DeclaredTotal > 0 {
			total = max(total-statement.DeclaredAmount, 0)
		}

		if total > 0 {
			result = append(result, Payable{AccountId: card.AccountId, Amount: total, Currency: card.Currency, CardAccountId: card.AccountId, Others: min(others, total)})
		}
	}

	return result, nil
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

			others, err := planOthers(ctx, plan, n, parts[n-1])
			if err != nil {
				return nil, err
			}

			result = append(result, Payable{AccountId: plan.AccountId, Amount: parts[n-1], Currency: account.Currency, Others: others,
				Name: plan.Description, DueUnixTime: due.Unix(), CategoryId: plan.CategoryId})
		}
	}

	return result, nil
}

// ScheduledModule reads the base scheduled transactions and their month overrides.
type ScheduledModule struct{ Overrides schedules.Store }

// PendingScheduled implements Scheduled.
func (m ScheduledModule) PendingScheduled(ctx context.Context, uid int64, now time.Time, loc *time.Location) ([]Movement, error) {
	templates, err := services.TransactionTemplates.GetAllScheduledTemplatesByUid(coreContext(ctx), uid, models.SCHEDULED_TRANSACTION_STATUS_ACTIVE, now.Unix())
	if err != nil {
		return nil, err
	}

	local := now.In(loc)
	nextMonth := time.Date(local.Year(), local.Month()+1, 1, 0, 0, 0, 0, loc)

	overrides, err := m.Overrides.ListOverrides(ctx, uid, local.Year(), int(local.Month()))
	if err != nil {
		return nil, err
	}

	thisMonth := make(map[int64]*schedules.Override, len(overrides))
	for _, o := range overrides {
		if o.ReferenceYear == local.Year() && o.ReferenceMonth == int(local.Month()) {
			thisMonth[o.TemplateId] = o
		}
	}

	result := make([]Movement, 0, len(templates))
	for _, t := range templates {
		movement := Movement{Type: t.Type, AccountId: t.AccountId, Amount: t.Amount}
		if t.Type == models.TRANSACTION_TYPE_TRANSFER {
			movement.ToId, movement.Amount = t.RelatedAccountId, t.RelatedAccountAmount
		}

		// Like the job, an override only changes a monthly income or expense.
		var override *schedules.Override
		if t.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY && t.Type != models.TRANSACTION_TYPE_TRANSFER {
			override = thisMonth[t.TemplateId]
		}

		decision := schedules.Decide(movement.Amount, override)
		movement.Amount = 0

		if decision.Create {
			movement.Amount = decision.Amount * int64(len(t.GetScheduledTimes(now.Unix()+1, nextMonth.Unix(), false)))
		}

		result = append(result, movement)
	}

	return result, nil
}

// TransfersModule reads the transfers of a month through the base statistics service.
type TransfersModule struct{}

// MonthTransfers implements Transfers.
func (TransfersModule) MonthTransfers(ctx context.Context, uid int64, year, month int, loc *time.Location) ([]Movement, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0).Unix() - 1

	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(coreContext(ctx), uid, start.Unix(), end, nil, false, "", core.MATCH_MODE_DEFAULT, loc, false)
	if err != nil {
		return nil, err
	}

	result := make([]Movement, 0)
	for _, t := range totals {
		// The inflow side of each transfer: AccountId receives, RelatedAccountId sends.
		if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN && t.Amount != nil {
			result = append(result, Movement{Type: models.TRANSACTION_TYPE_TRANSFER, AccountId: t.RelatedAccountId, ToId: t.AccountId, Amount: t.Amount.Int64()})
		}
	}

	return result, nil
}

// Default wires the service to the base and to the finance modules.
var Default = &Service{
	Accounts:     BaseAccounts{},
	Bills:        BillsModule{},
	Cards:        CardsModule{Plans: installments.XormStore{}},
	Installments: InstallmentsModule{Store: installments.XormStore{}, Accounts: BaseAccounts{}},
	Boxes:        BoxesModule{Store: savings.XormStore{}},
	Company:      company.Default,
	History:      BaseHistory{Company: company.Default},
	Scheduled:    ScheduledModule{Overrides: schedules.XormStore{}},
	Transfers:    TransfersModule{},
	Targets:      XormTargets{},
	Reservations: goals.Default,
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
