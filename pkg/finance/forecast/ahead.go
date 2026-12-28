package forecast

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// MaxSavingTarget bounds the monthly saving target (100 billion reais in centavos).
const MaxSavingTarget int64 = 10_000_000_000_000

// Movement is money between accounts: a scheduled transaction or a transfer already recorded.
type Movement struct {
	Type      models.TransactionType
	AccountId int64 // the account of an income, the source of a transfer
	ToId      int64 // the destination of a transfer
	Amount    int64 // what reaches AccountId (income) or ToId (transfer)
}

// Scheduled reads the scheduled transactions of the user.
type Scheduled interface {
	// PendingScheduled returns every active schedule with the amount still to happen after now
	// until the month ends (0 when nothing is left this month), month overrides applied.
	PendingScheduled(ctx context.Context, uid int64, now time.Time, loc *time.Location) ([]Movement, error)
}

// Transfers reads the transfers already recorded.
type Transfers interface {
	// MonthTransfers returns the transfers of year/month.
	MonthTransfers(ctx context.Context, uid int64, year, month int, loc *time.Location) ([]Movement, error)
}

// Reservations reads what the savings goals noted in each account (goals.Service implements it).
type Reservations interface {
	// Reservations returns, per account, everything noted by active goals and the part of it
	// noted since monthStart.
	Reservations(ctx context.Context, uid, monthStart int64) (total, month map[int64]int64, err error)
}

// reserve is the money noted for goals in the accounts that count as money to spend, never more
// than each account holds, and the part of it put aside since the month started.
func reserve(accounts []*models.Account, leftOut map[int64]bool, currency string, total, month map[int64]int64) (reserved, saved int64) {
	for _, a := range accounts {
		if a.Deleted || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || !spendableCategories[a.Category] || leftOut[a.AccountId] || a.Currency != currency {
			continue
		}

		amount := max(min(total[a.AccountId], a.Balance), 0)
		reserved += amount
		saved += min(month[a.AccountId], amount)
	}

	return reserved, saved
}

// Targets keeps what the user wants to save every month.
type Targets interface {
	SavingTarget(ctx context.Context, uid int64) (int64, error)
	SetSavingTarget(ctx context.Context, uid, amount int64) error
}

// accountRoles tells apart the accounts the month rule looks at.
type accountRoles struct {
	spendable map[int64]bool // money to spend, any currency
	saving    map[int64]bool // savings boxes, savings and investment accounts, not the company's
	company   map[int64]bool
	currency  map[int64]string
}

func rolesOf(accounts []*models.Account, leftOut map[int64]bool, boxes, company []int64) accountRoles {
	r := accountRoles{spendable: map[int64]bool{}, saving: map[int64]bool{}, company: map[int64]bool{}, currency: map[int64]string{}}

	for _, id := range company {
		r.company[id] = true
	}

	isBox := make(map[int64]bool, len(boxes))
	for _, id := range boxes {
		isBox[id] = true
	}

	for _, a := range accounts {
		if a.Deleted {
			continue
		}

		r.currency[a.AccountId] = a.Currency

		switch {
		case r.company[a.AccountId]:
		case isBox[a.AccountId] || a.Category == models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT ||
			a.Category == models.ACCOUNT_CATEGORY_INVESTMENT || a.Category == models.ACCOUNT_CATEGORY_SAVINGS_BOX || a.Category == models.ACCOUNT_CATEGORY_CERTIFICATE_OF_DEPOSIT:
			r.saving[a.AccountId] = true
		case spendableCategories[a.Category] && !leftOut[a.AccountId]:
			r.spendable[a.AccountId] = true
		}
	}

	return r
}

// Incoming adds the scheduled money still to arrive in an account to spend: income (a salary) and
// the company paying the user. hasSchedule tells whether there is any such schedule, even when
// this month's one already happened. Other currencies are reported.
func (r accountRoles) Incoming(scheduled []Movement, currency string, skipped map[string]bool) (total int64, hasSchedule bool) {
	for _, m := range scheduled {
		to := int64(0)
		switch {
		case m.Type == models.TRANSACTION_TYPE_INCOME:
			to = m.AccountId
		case m.Type == models.TRANSACTION_TYPE_TRANSFER && r.company[m.AccountId]:
			to = m.ToId
		}

		if !r.spendable[to] {
			continue
		}

		if r.currency[to] != currency {
			skipped[r.currency[to]] = true
			continue
		}

		hasSchedule = true
		total += max(m.Amount, 0)
	}

	return total, hasSchedule
}

// Saved is what went from the money to spend into savings, minus what came back, never negative.
func (r accountRoles) Saved(transfers []Movement, currency string) int64 {
	return max(r.netSaved(transfers, currency), 0)
}

// netSaved is Saved without the floor.
func (r accountRoles) netSaved(transfers []Movement, currency string) int64 {
	var total int64

	for _, m := range transfers {
		switch {
		case r.spendable[m.AccountId] && r.saving[m.ToId] && r.currency[m.ToId] == currency:
			total += m.Amount
		case r.saving[m.AccountId] && r.spendable[m.ToId] && r.currency[m.ToId] == currency:
			total -= m.Amount
		}
	}

	return total
}

// SavedByTransfers is Saved for callers outside the forecast: what the transfers of a month moved
// from the money to spend into savings boxes, savings, investment and deposit accounts.
func SavedByTransfers(accounts []*models.Account, boxes, company []int64, transfers []Movement, currency string) int64 {
	leftOut := LeftOutAccounts(accounts, boxes)
	for _, id := range company {
		leftOut[id] = true
	}

	return rolesOf(accounts, leftOut, boxes, company).Saved(transfers, currency)
}

// ScheduledSaving is what the scheduled transfers will still move into savings this month.
func (r accountRoles) ScheduledSaving(scheduled []Movement, currency string) int64 {
	var total int64

	for _, m := range scheduled {
		if m.Type == models.TRANSACTION_TYPE_TRANSFER && r.spendable[m.AccountId] && r.saving[m.ToId] && r.currency[m.ToId] == currency {
			total += max(m.Amount, 0)
		}
	}

	return total
}

// ToSave is what still has to be kept aside this month: what is missing for the target, or the
// scheduled transfers to savings when they are bigger.
func ToSave(target, saved, scheduled int64) int64 {
	return max(target-saved, scheduled, 0)
}
