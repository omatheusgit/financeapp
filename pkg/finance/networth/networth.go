// Package networth shows what the user owns minus what the user owes: today, by kind of
// account, and at the end of each of the last months. Money is int64 centavos.
package networth

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/investments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

const (
	// DefaultMonths and MaxMonths bound the history.
	DefaultMonths = 12
	MaxMonths     = 36
)

// Group is the total of one kind of account. Liabilities are negative.
type Group struct {
	Category int   `json:"category"`
	Total    int64 `json:"total"`
	Accounts int   `json:"accounts"`
}

// Point is the net worth at the end of a month (today for the current month).
type Point struct {
	Year     int   `json:"year"`
	Month    int   `json:"month"`
	NetWorth int64 `json:"netWorth"`
}

// Locked is the money of one account that cannot be withdrawn within a day, or that oscillates.
type Locked struct {
	AccountId int64  `json:"accountId,string"`
	Currency  string `json:"currency"`
	Amount    int64  `json:"amount"`
}

// Summary is the response of summary.json.
type Summary struct {
	Currency    string `json:"currency"`
	NetWorth    int64  `json:"netWorth"`
	Assets      int64  `json:"assets"`
	Liabilities int64  `json:"liabilities"` // negative or zero
	// Available + Locked = NetWorth. Debts are taken from Available, which can be negative.
	Available int64 `json:"available"`
	Locked    int64 `json:"locked"`
	// LockedAccounts details Locked by account, in every currency, for the screens that add the
	// balances themselves.
	LockedAccounts    []Locked `json:"lockedAccounts"`
	Groups            []Group  `json:"groups"`
	History           []Point  `json:"history"`
	SkippedCurrencies []string `json:"skippedCurrencies"`
}

// counts says the balance of an account is part of the net worth.
func counts(a *models.Account) bool {
	return !a.Deleted && !a.Hidden && a.Type != models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS && a.Category != models.ACCOUNT_CATEGORY_MEAL_VOUCHER
}

// Totals splits the balances of the visible accounts in currency into assets, liabilities
// (balances below zero in liability kinds) and groups by account category. Other currencies
// are reported, not converted.
func Totals(accounts []*models.Account, currency string, skipped map[string]bool) (assets, liabilities int64, groups []Group) {
	byCategory := map[int]*Group{}

	for _, a := range accounts {
		if !counts(a) {
			continue
		}

		if a.Currency != currency {
			skipped[a.Currency] = true
			continue
		}

		g := byCategory[int(a.Category)]
		if g == nil {
			g = &Group{Category: int(a.Category)}
			byCategory[int(a.Category)] = g
		}

		g.Total += a.Balance
		g.Accounts++

		if a.Balance >= 0 {
			assets += a.Balance
		} else {
			liabilities += a.Balance
		}
	}

	groups = make([]Group, 0, len(byCategory))
	for _, g := range byCategory {
		groups = append(groups, *g)
	}

	sort.Slice(groups, func(i, j int) bool { return groups[i].Total > groups[j].Total })

	return assets, liabilities, groups
}

// BuildHistory walks back from today's net worth. months[0] is the current month, months[1]
// the one before, and so on. A month changed the net worth by income - expenses + balance
// modifications (transfers between own accounts change nothing), so the net worth at the end
// of the month before is the one at the end of the month minus that change. The result has
// len(months)+1 points, oldest first, the last one being the current month (today).
func BuildHistory(current int64, first time.Time, months []forecast.MonthTotals) []Point {
	history := make([]Point, 0, len(months)+1)
	history = append(history, Point{Year: first.Year(), Month: int(first.Month()), NetWorth: current})

	value := current
	for i, totals := range months {
		value -= totals.Income - totals.Expense + totals.Adjustment
		prev := first.AddDate(0, -i-1, 0)
		history = append(history, Point{Year: prev.Year(), Month: int(prev.Month()), NetWorth: value})
	}

	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}

	return history
}

// TrimEmptyStart drops the oldest points that come before the user had anything: net worth
// zero and no movement in the month. months is the input of BuildHistory.
func TrimEmptyStart(history []Point, months []forecast.MonthTotals) []Point {
	for len(history) > 1 && history[0].NetWorth == 0 {
		// history[0] is len(history)-1 months before the current one.
		if i := len(history) - 1; i < len(months) && months[i] != (forecast.MonthTotals{}) {
			break
		}

		history = history[1:]
	}

	return history
}

// Boxes reads the savings boxes (the savings module).
type Boxes interface {
	ListBoxes(ctx context.Context, uid int64, now time.Time) ([]savings.BoxView, error)
}

// Holdings reads which investments cannot be withdrawn within a day (the investments module).
type Holdings interface {
	NotWithdrawable(ctx context.Context, uid int64, now time.Time) (map[int64]bool, error)
}

// Service builds the summary.
type Service struct {
	Accounts forecast.Accounts
	History  forecast.History
	// Boxes and Holdings are optional: without them everything is available.
	Boxes    Boxes
	Holdings Holdings
}

// Default wires the service to the base.
var Default = &Service{Accounts: forecast.BaseAccounts{}, History: forecast.BaseHistory{WithThirdParty: true},
	Boxes: savings.Default, Holdings: investments.Default}

// locked returns, for each counted account with money that cannot be withdrawn within a day, how
// much. Only boxes and holdings lock money: other accounts, debts included, are available.
func (s *Service) locked(ctx context.Context, uid int64, accounts []*models.Account, now time.Time) ([]Locked, error) {
	amounts := map[int64]int64{}

	if s.Boxes != nil {
		boxes, err := s.Boxes.ListBoxes(ctx, uid, now)
		if err != nil {
			return nil, err
		}

		for _, box := range boxes {
			amounts[box.AccountId] = box.LockedBalance()
		}
	}

	var holdings map[int64]bool
	if s.Holdings != nil {
		var err error
		if holdings, err = s.Holdings.NotWithdrawable(ctx, uid, now); err != nil {
			return nil, err
		}
	}

	result := []Locked{}
	for _, a := range accounts {
		if !counts(a) {
			continue
		}

		amount := amounts[a.AccountId]
		if holdings[a.AccountId] {
			amount = a.Balance
		}
		// Never more than the account has.
		if amount = min(amount, a.Balance); amount > 0 {
			result = append(result, Locked{AccountId: a.AccountId, Currency: a.Currency, Amount: amount})
		}
	}

	return result, nil
}

// Summary computes the summary of uid at now in loc, with months of history.
func (s *Service) Summary(ctx context.Context, uid int64, months int, now time.Time, loc *time.Location) (*Summary, error) {
	if months < 1 || months > MaxMonths {
		months = DefaultMonths
	}

	currency, err := s.Accounts.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	skipped := map[string]bool{}
	assets, liabilities, groups := Totals(accounts, currency, skipped)
	current := assets + liabilities

	local := now.In(loc)

	lockedAccounts, err := s.locked(ctx, uid, accounts, local)
	if err != nil {
		return nil, err
	}

	var locked int64
	for _, l := range lockedAccounts {
		if l.Currency == currency {
			locked += l.Amount
		}
	}
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)

	totals := make([]forecast.MonthTotals, 0, months)
	for i := 0; i < months; i++ {
		target := first.AddDate(0, -i, 0)
		t, err := s.History.MonthTotals(ctx, uid, target.Year(), int(target.Month()), currency, loc)
		if err != nil {
			return nil, err
		}

		totals = append(totals, t)
	}

	history := TrimEmptyStart(BuildHistory(current, first, totals), totals)

	return &Summary{
		Currency:          currency,
		NetWorth:          current,
		Assets:            assets,
		Liabilities:       liabilities,
		Available:         current - locked,
		Locked:            locked,
		LockedAccounts:    lockedAccounts,
		Groups:            groups,
		History:           history,
		SkippedCurrencies: forecast.SkippedCurrencies(skipped),
	}, nil
}

// SummaryRequest is the query of summary.json.
type SummaryRequest struct {
	Months int `form:"months"`
}

// SummaryHandler returns the net worth summary of the current user.
func SummaryHandler(c *core.WebContext) (any, *errs.Error) {
	var req SummaryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Summary(c, c.GetCurrentUid(), req.Months, time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[networth.SummaryHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
