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

// Summary is the response of summary.json.
type Summary struct {
	Currency          string   `json:"currency"`
	NetWorth          int64    `json:"netWorth"`
	Assets            int64    `json:"assets"`
	Liabilities       int64    `json:"liabilities"` // negative or zero
	Groups            []Group  `json:"groups"`
	History           []Point  `json:"history"`
	SkippedCurrencies []string `json:"skippedCurrencies"`
}

// Totals splits the balances of the visible accounts in currency into assets, liabilities
// (balances below zero in liability kinds) and groups by account category. Other currencies
// are reported, not converted.
func Totals(accounts []*models.Account, currency string, skipped map[string]bool) (assets, liabilities int64, groups []Group) {
	byCategory := map[int]*Group{}

	for _, a := range accounts {
		if a.Deleted || a.Hidden || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || a.Category == models.ACCOUNT_CATEGORY_MEAL_VOUCHER {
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

// Service builds the summary.
type Service struct {
	Accounts forecast.Accounts
	History  forecast.History
}

// Default wires the service to the base.
var Default = &Service{Accounts: forecast.BaseAccounts{}, History: forecast.BaseHistory{WithThirdParty: true}}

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
