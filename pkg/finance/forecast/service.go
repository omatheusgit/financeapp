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

// Bills reads the recurring bills of a month.
type Bills interface {
	// MonthBills returns the amount of every bill occurrence of year/month and whether it is paid.
	MonthBills(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// Cards reads the card statements due in a month.
type Cards interface {
	// MonthStatements returns every configured card statement due in year/month.
	MonthStatements(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// Installments reads the installments that are still to be generated in a month.
type Installments interface {
	// MonthInstallments returns the not yet generated installments due after now and within
	// year/month, of plans on accounts that are not credit cards.
	MonthInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// Payable is a bill or a card statement still to be paid or already paid.
type Payable struct {
	Amount   int64
	Currency string // empty means the user's default currency
	Paid     bool
}

// Service holds the forecast rules.
type Service struct {
	Accounts Accounts
	Bills    Bills
	Cards    Cards
	// Installments is optional; nil means no installment source.
	Installments Installments
	// History is optional; nil means no past months, so the projection has no income or variable estimate.
	History History
}

// SafeToSpend is the response of safe-to-spend.json. Amounts are in centavos.
type SafeToSpend struct {
	Currency           string   `json:"currency"`
	Available          int64    `json:"available"`
	UnpaidBills        int64    `json:"unpaidBills"`
	UnpaidStatements   int64    `json:"unpaidStatements"`
	UnpaidInstallments int64    `json:"unpaidInstallments"`
	SafeToSpend        int64    `json:"safeToSpend"`
	DaysLeft           int      `json:"daysLeft"`
	PerDay             int64    `json:"perDay"`
	SkippedCurrencies  []string `json:"skippedCurrencies"`
}

// SumAvailable adds the balances of the asset accounts that are not credit cards, not hidden
// and not parents of sub accounts, in the default currency. Other currencies are reported.
func SumAvailable(accounts []*models.Account, currency string, skipped map[string]bool) int64 {
	var total int64

	for _, a := range accounts {
		if a.Deleted || a.Hidden || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
			continue
		}

		if a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD || !a.Category.IsAsset() {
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

// SumUnpaid adds the unpaid, positive payables in the default currency; other currencies are reported.
func SumUnpaid(items []Payable, currency string, skipped map[string]bool) int64 {
	var total int64

	for _, p := range items {
		// A statement with net refunds is negative; it never adds money to the month.
		if p.Paid || p.Amount <= 0 {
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

// SafeToSpend computes the month forecast of uid at now in loc.
func (s *Service) SafeToSpend(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*SafeToSpend, error) {
	currency, err := s.Accounts.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	local := now.In(loc)
	year, month := local.Year(), int(local.Month())

	bills, err := s.Bills.MonthBills(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	statements, err := s.Cards.MonthStatements(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	var installments []Payable
	if s.Installments != nil {
		installments, err = s.Installments.MonthInstallments(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}
	}

	skipped := map[string]bool{}
	in := Input{
		Available:          SumAvailable(accounts, currency, skipped),
		UnpaidBills:        SumUnpaid(bills, currency, skipped),
		UnpaidStatements:   SumUnpaid(statements, currency, skipped),
		UnpaidInstallments: SumUnpaid(installments, currency, skipped),
		DaysLeft:           DaysLeft(now, loc),
	}
	result := Compute(in)

	return &SafeToSpend{
		Currency:           currency,
		Available:          in.Available,
		UnpaidBills:        in.UnpaidBills,
		UnpaidStatements:   in.UnpaidStatements,
		UnpaidInstallments: in.UnpaidInstallments,
		SafeToSpend:        result.SafeToSpend,
		DaysLeft:           in.DaysLeft,
		PerDay:             result.PerDay,
		SkippedCurrencies:  SkippedCurrencies(skipped),
	}, nil
}
