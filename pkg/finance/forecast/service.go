package forecast

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Accounts reads the user's base accounts and default currency.
type Accounts interface {
	ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error)
	DefaultCurrency(ctx context.Context, uid int64) (string, error)
}

// Boxes reads which accounts are used as savings boxes.
type Boxes interface {
	BoxAccountIds(ctx context.Context, uid int64) ([]int64, error)
}

// Company reads which accounts belong to the user's company.
type Company interface {
	AccountIds(ctx context.Context, uid int64) ([]int64, error)
}

// Bills reads the recurring bills.
type Bills interface {
	// MonthBills returns the amount of every bill occurrence of year/month and whether it is paid.
	MonthBills(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
	// OverdueBills returns the unpaid bill occurrences of the months before year/month.
	OverdueBills(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// Cards reads the card statements due in a month.
type Cards interface {
	// MonthStatements returns every configured card statement due in year/month.
	MonthStatements(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// UnscheduledCards is implemented by a Cards source that knows which cards have no closing and
// due day, so no statement of theirs exists.
type UnscheduledCards interface {
	UnscheduledCardIds(ctx context.Context, uid int64, now time.Time, loc *time.Location) ([]int64, error)
}

// Installments reads the installments that are still to be generated in a month.
type Installments interface {
	// MonthInstallments returns the not yet generated installments due in year/month, of plans
	// on accounts that are not credit cards.
	MonthInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
	// OverdueInstallments is MonthInstallments for every month before year/month.
	OverdueInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// Payable is a bill, an installment or a card statement still to be paid or already paid.
type Payable struct {
	// AccountId is the account that pays it; 0 means none.
	AccountId int64
	Amount    int64
	Currency  string // empty means the user's default currency
	Paid      bool

	// Others is the part of Amount spent for other people ("De terceiros"). It is still paid, but
	// the projection does not take it for the user's own commitment.
	Others int64

	// What the list of upcoming payments shows; the sums above ignore them.
	Name        string
	DueUnixTime int64
	CategoryId  int64
	// CardAccountId is the card of a statement, 0 for bills and installments.
	CardAccountId int64
}

// Service holds the forecast rules.
type Service struct {
	Accounts Accounts
	Bills    Bills
	Cards    Cards
	// Installments is optional; nil means no installment source.
	Installments Installments
	// Boxes is optional; nil means no savings boxes.
	Boxes Boxes
	// Company is optional; nil means no company accounts.
	Company Company
	// History is optional; nil means no past months, so the projection has no income or variable estimate.
	History History
	// Scheduled is optional; nil means no income still to arrive.
	Scheduled Scheduled
	// Transfers is optional; nil means nothing was saved yet this month.
	Transfers Transfers
	// Targets is optional; nil means no monthly saving target.
	Targets Targets
	// Reservations is optional; nil means no money noted for goals.
	Reservations Reservations
}

// SafeToSpend is the response of safe-to-spend.json. Amounts are in centavos.
type SafeToSpend struct {
	Currency           string   `json:"currency"`
	Available          int64    `json:"available"`
	CardDebt           int64    `json:"cardDebt"`
	UnpaidBills        int64    `json:"unpaidBills"`
	UnpaidInstallments int64    `json:"unpaidInstallments"`
	Incoming           int64    `json:"incoming"`
	ToSave             int64    `json:"toSave"`
	SavingTarget       int64    `json:"savingTarget"`
	Saved              int64    `json:"saved"`
	HasScheduledIncome bool     `json:"hasScheduledIncome"`
	ReservedForGoals   int64    `json:"reservedForGoals"`
	SafeToSpend        int64    `json:"safeToSpend"`
	DaysLeft           int      `json:"daysLeft"`
	PerDay             int64    `json:"perDay"`
	SkippedCurrencies  []string `json:"skippedCurrencies"`
}

// spendableCategories are the account categories that hold money to spend. Savings, investments,
// deposits and receivables are money put aside or not received yet.
var spendableCategories = map[models.AccountCategory]bool{
	models.ACCOUNT_CATEGORY_CASH:             true,
	models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT: true,
	models.ACCOUNT_CATEGORY_VIRTUAL:          true,
}

// LeftOutAccounts returns the accounts whose money is not there to spend: asset accounts that
// are hidden, used as a savings box or of a category that is not spendable. What they pay (a
// bill of the company account, say) is not deducted either.
func LeftOutAccounts(accounts []*models.Account, boxes []int64) map[int64]bool {
	isBox := make(map[int64]bool, len(boxes))
	for _, id := range boxes {
		isBox[id] = true
	}

	leftOut := make(map[int64]bool)
	for _, a := range accounts {
		if a.Deleted || !a.Category.IsAsset() || a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD {
			continue
		}

		if a.Hidden || isBox[a.AccountId] || !spendableCategories[a.Category] {
			leftOut[a.AccountId] = true
		}
	}

	return leftOut
}

// SumAvailable adds the money to spend in the default currency: the balances of the cash,
// checking and digital wallet accounts that are not left out and not parents of sub accounts.
// Other currencies are reported.
func SumAvailable(accounts []*models.Account, leftOut map[int64]bool, currency string, skipped map[string]bool) int64 {
	var total int64

	for _, a := range accounts {
		if a.Deleted || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || !spendableCategories[a.Category] || leftOut[a.AccountId] {
			continue
		}

		if a.Currency != currency {
			skipped[a.Currency] = true
			continue
		}

		total += a.Balance
	}

	return total
}

// SumCardDebt adds what the credit cards owe now, whatever the statement or due day, in the
// default currency. Hidden cards still owe; a card in credit and a left out (company) card add
// nothing.
func SumCardDebt(accounts []*models.Account, leftOut map[int64]bool, currency string, skipped map[string]bool) int64 {
	var total int64

	for _, a := range accounts {
		if a.Deleted || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || a.Category != models.ACCOUNT_CATEGORY_CREDIT_CARD || a.Balance >= 0 || leftOut[a.AccountId] {
			continue
		}

		if a.Currency != currency {
			skipped[a.Currency] = true
			continue
		}

		total -= a.Balance
	}

	return total
}

// SumUnpaid adds the unpaid, positive payables in the default currency, except those paid by a
// left out account; other currencies are reported.
func SumUnpaid(items []Payable, leftOut map[int64]bool, currency string, skipped map[string]bool) int64 {
	var total int64

	for _, p := range items {
		// A statement with net refunds is negative; it never adds money to the month.
		if p.Paid || p.Amount <= 0 || leftOut[p.AccountId] {
			continue
		}

		if p.Currency != "" && p.Currency != currency {
			skipped[p.Currency] = true
			continue
		}

		total += p.Amount
	}

	return total
}

// SumOthers is the part of what SumUnpaid counts that was spent for other people.
func SumOthers(items []Payable, leftOut map[int64]bool, currency string) int64 {
	var total int64

	for _, p := range items {
		if p.Paid || p.Amount <= 0 || leftOut[p.AccountId] || (p.Currency != "" && p.Currency != currency) {
			continue
		}

		total += min(p.Others, p.Amount)
	}

	return total
}

// leftOut reads the savings boxes and returns the accounts left out of the money to spend.
func (s *Service) leftOut(ctx context.Context, uid int64, accounts []*models.Account) (map[int64]bool, error) {
	var boxes []int64

	if s.Boxes != nil {
		var err error
		boxes, err = s.Boxes.BoxAccountIds(ctx, uid)
		if err != nil {
			return nil, err
		}
	}

	leftOut := LeftOutAccounts(accounts, boxes)

	if s.Company != nil {
		ids, err := s.Company.AccountIds(ctx, uid)
		if err != nil {
			return nil, err
		}

		// Company cards too: their debt and what they pay are the company's.
		for _, id := range ids {
			leftOut[id] = true
		}
	}

	return leftOut, nil
}

// SafeToSpend computes what uid can still spend in the month of now in loc.
func (s *Service) SafeToSpend(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*SafeToSpend, error) {
	currency, err := s.Accounts.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	leftOut, err := s.leftOut(ctx, uid, accounts)
	if err != nil {
		return nil, err
	}

	local := now.In(loc)
	year, month := local.Year(), int(local.Month())

	bills, err := s.Bills.MonthBills(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	overdueBills, err := s.Bills.OverdueBills(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	var installments []Payable
	if s.Installments != nil {
		installments, err = s.Installments.MonthInstallments(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}

		overdue, err := s.Installments.OverdueInstallments(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}

		installments = append(installments, overdue...)
	}

	skipped := map[string]bool{}
	in := Input{
		Available:          SumAvailable(accounts, leftOut, currency, skipped),
		CardDebt:           SumCardDebt(accounts, leftOut, currency, skipped),
		UnpaidBills:        SumUnpaid(append(bills, overdueBills...), leftOut, currency, skipped),
		UnpaidInstallments: SumUnpaid(installments, leftOut, currency, skipped),
		DaysLeft:           DaysLeft(now, loc),
	}

	var noted int64
	if s.Reservations != nil {
		monthStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc).Unix()
		total, thisMonth, err := s.Reservations.Reservations(ctx, uid, monthStart)
		if err != nil {
			return nil, err
		}

		in.Reserved, noted = reserve(accounts, leftOut, currency, total, thisMonth)
	}

	ahead, err := s.monthAhead(ctx, uid, accounts, leftOut, currency, skipped, noted, now, loc)
	if err != nil {
		return nil, err
	}

	in.Incoming, in.ToSave = ahead.incoming, ahead.toSave
	result := Compute(in)

	return &SafeToSpend{
		Currency:           currency,
		Available:          in.Available,
		CardDebt:           in.CardDebt,
		UnpaidBills:        in.UnpaidBills,
		UnpaidInstallments: in.UnpaidInstallments,
		Incoming:           in.Incoming,
		ToSave:             in.ToSave,
		SavingTarget:       ahead.target,
		Saved:              ahead.saved,
		HasScheduledIncome: ahead.hasSchedule,
		ReservedForGoals:   in.Reserved,
		SafeToSpend:        result.SafeToSpend,
		DaysLeft:           in.DaysLeft,
		PerDay:             result.PerDay,
		SkippedCurrencies:  SkippedCurrencies(skipped),
	}, nil
}

type monthAhead struct {
	incoming, toSave, target, saved int64
	hasSchedule                     bool
}

// monthAhead reads what is still to arrive and what still has to be saved this month.
func (s *Service) monthAhead(ctx context.Context, uid int64, accounts []*models.Account, leftOut map[int64]bool, currency string, skipped map[string]bool, noted int64, now time.Time, loc *time.Location) (monthAhead, error) {
	var result monthAhead
	var boxes, company []int64
	var err error

	if s.Boxes != nil {
		if boxes, err = s.Boxes.BoxAccountIds(ctx, uid); err != nil {
			return result, err
		}
	}

	if s.Company != nil {
		if company, err = s.Company.AccountIds(ctx, uid); err != nil {
			return result, err
		}
	}

	roles := rolesOf(accounts, leftOut, boxes, company)

	var scheduled []Movement
	if s.Scheduled != nil {
		if scheduled, err = s.Scheduled.PendingScheduled(ctx, uid, now, loc); err != nil {
			return result, err
		}
	}

	result.incoming, result.hasSchedule = roles.Incoming(scheduled, currency, skipped)

	if s.Transfers != nil {
		local := now.In(loc)
		transfers, err := s.Transfers.MonthTransfers(ctx, uid, local.Year(), int(local.Month()), loc)
		if err != nil {
			return result, err
		}

		// Money noted for a goal this month is saved too, or it would be taken out twice.
		result.saved = max(roles.netSaved(transfers, currency)+noted, 0)
	} else {
		result.saved = max(noted, 0)
	}

	if s.Targets != nil {
		if result.target, err = s.Targets.SavingTarget(ctx, uid); err != nil {
			return result, err
		}
	}

	result.toSave = ToSave(result.target, result.saved, roles.ScheduledSaving(scheduled, currency))

	return result, nil
}
