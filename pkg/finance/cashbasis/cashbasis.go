// Package cashbasis compares spending by purchase month (accrual, "competência") with spending
// by the month it is paid (cash, "caixa"). The two only differ for credit card purchases: on the
// cash view a card purchase counts in the month its statement is due. Money is int64 centavos.
package cashbasis

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const (
	// DefaultMonths and MaxMonths bound the history.
	DefaultMonths = 6
	MaxMonths     = 24
	pageCount     = 1000
	// A purchase can be due at most two months after it (long gap between closing and due day).
	maxDueShift = 2
)

// Entry is one expense. Card is true for a purchase on a credit card account.
type Entry struct {
	Time      int64 // unix seconds
	Amount    int64
	AccountId int64
	Card      bool
}

// Month holds the two views of one month.
type Month struct {
	Year    int   `json:"year"`
	Month   int   `json:"month"`
	Accrual int64 `json:"accrual"` // by purchase month
	Cash    int64 `json:"cash"`    // card purchases by the month their statement is due
}

// Result is the response of cash-vs-accrual.json. Months run from the first requested month
// to the month after the current one, so statements due soon show up.
type Result struct {
	Currency string  `json:"currency"`
	Months   []Month `json:"months"`
	// UnconfiguredCards counts card purchases whose card has no closing/due day yet; they are
	// counted in the purchase month on both views.
	UnconfiguredCards int `json:"unconfiguredCards"`
}

// dueMonth returns the year and month the statement holding a purchase is due. ok is false when
// the card has no settings or no statement period contains the purchase.
func dueMonth(t time.Time, s *cards.Settings, loc *time.Location) (year, month int, ok bool) {
	if s == nil {
		return 0, 0, false
	}

	for shift := 0; shift <= maxDueShift; shift++ {
		ref := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc).AddDate(0, shift, 0)
		p := cards.StatementPeriod(s.ClosingDay, s.DueDay, ref.Year(), ref.Month(), loc)

		if !t.Before(p.Start) && !t.After(p.End) {
			return ref.Year(), int(ref.Month()), true
		}
	}

	return 0, 0, false
}

// Build adds the entries into months from..to (inclusive, first-of-month dates in loc).
func Build(entries []Entry, settings map[int64]*cards.Settings, from, to time.Time, loc *time.Location) ([]Month, int) {
	index := map[int]int{}
	months := make([]Month, 0)
	for m := from; !m.After(to); m = m.AddDate(0, 1, 0) {
		index[m.Year()*12+int(m.Month())] = len(months)
		months = append(months, Month{Year: m.Year(), Month: int(m.Month())})
	}

	unconfigured := 0
	for _, e := range entries {
		t := time.Unix(e.Time, 0).In(loc)

		if i, ok := index[t.Year()*12+int(t.Month())]; ok {
			months[i].Accrual += e.Amount
		}

		cashYear, cashMonth := t.Year(), int(t.Month())
		if e.Card {
			if y, m, ok := dueMonth(t, settings[e.AccountId], loc); ok {
				cashYear, cashMonth = y, m
			} else if _, in := index[t.Year()*12+int(t.Month())]; in {
				unconfigured++
			}
		}

		if i, ok := index[cashYear*12+cashMonth]; ok {
			months[i].Cash += e.Amount
		}
	}

	return months, unconfigured
}

// Source reads the expenses and the card settings.
type Source interface {
	Expenses(ctx context.Context, uid int64, from, to time.Time) (entries []Entry, currency string, err error)
	CardSettings(ctx context.Context, uid int64) (map[int64]*cards.Settings, error)
}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// BaseSource reads through the base services and the cards module.
type BaseSource struct{}

// Expenses implements Source. Third-party entries are left out, like in the other totals.
func (BaseSource) Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Entry, string, error) {
	c := coreContext(ctx)

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, "", err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, "", err
	}

	inDefault := make(map[int64]bool, len(accounts))
	isCard := make(map[int64]bool, len(accounts))
	for _, a := range accounts {
		inDefault[a.AccountId] = a.Currency == user.DefaultCurrency
		isCard[a.AccountId] = a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD
	}

	exclude, err := thirdparty.ExcludeFilter(ctx, uid)
	if err != nil {
		return nil, "", err
	}

	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(to.Unix()), utils.GetMinTransactionTimeFromUnixTime(from.Unix()),
		models.TRANSACTION_TYPE_EXPENSE, nil, nil, exclude, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return nil, "", err
	}

	// What the company spends is not the user's spending.
	companyIds, err := company.Default.AccountIds(ctx, uid)
	if err != nil {
		return nil, "", err
	}

	return toEntries(transactions, inDefault, isCard, company.ToSet(companyIds)), user.DefaultCurrency, nil
}

// toEntries keeps the expenses in the default currency of accounts that are not the company's.
func toEntries(transactions []*models.Transaction, inDefault, isCard, isCompany map[int64]bool) []Entry {
	entries := make([]Entry, 0, len(transactions))
	for _, t := range transactions {
		if !inDefault[t.AccountId] || isCompany[t.AccountId] {
			continue
		}

		entries = append(entries, Entry{Time: utils.GetUnixTimeFromTransactionTime(t.TransactionTime), Amount: t.Amount, AccountId: t.AccountId, Card: isCard[t.AccountId]})
	}

	return entries
}

// CardSettings implements Source.
func (BaseSource) CardSettings(ctx context.Context, uid int64) (map[int64]*cards.Settings, error) {
	list, err := cards.Default.Store.ListSettings(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := make(map[int64]*cards.Settings, len(list))
	for _, s := range list {
		result[s.AccountId] = s
	}

	return result, nil
}

// Service builds the comparison.
type Service struct{ Source Source }

// Default wires the service to the base.
var Default = &Service{Source: BaseSource{}}

// Compare returns the last months (the current one included) and the next one.
func (s *Service) Compare(ctx context.Context, uid int64, months int, now time.Time, loc *time.Location) (*Result, error) {
	if months < 1 || months > MaxMonths {
		months = DefaultMonths
	}

	local := now.In(loc)
	current := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	from := current.AddDate(0, -(months - 1), 0)

	// Entries from a few months before the first month can be due inside it only on the cash
	// view of earlier months, which are not shown; entries up to now matter for the next month.
	entries, currency, err := s.Source.Expenses(ctx, uid, from.AddDate(0, -maxDueShift, 0), now)
	if err != nil {
		return nil, err
	}

	settings, err := s.Source.CardSettings(ctx, uid)
	if err != nil {
		return nil, err
	}

	built, unconfigured := Build(entries, settings, from, current.AddDate(0, 1, 0), loc)

	return &Result{Currency: currency, Months: built, UnconfiguredCards: unconfigured}, nil
}

// Request is the query of cash-vs-accrual.json.
type Request struct {
	Months int `form:"months"`
}

// CompareHandler returns the comparison of the current user.
func CompareHandler(c *core.WebContext) (any, *errs.Error) {
	var req Request
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Compare(c, c.GetCurrentUid(), req.Months, time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[cashbasis.CompareHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
