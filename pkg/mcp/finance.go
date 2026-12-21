package mcp

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// The interfaces below are the only things the read-only finance MCP tools know about the
// finance modules. They are satisfied by the modules' services (never by their tables).

// FinanceForecast computes the safe-to-spend numbers of the month.
type FinanceForecast interface {
	SafeToSpend(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*forecast.SafeToSpend, error)
}

// FinanceLimits reads the category limit status of a month.
type FinanceLimits interface {
	Status(ctx context.Context, uid int64, year, month int, loc *time.Location) (*limits.MonthStatus, error)
}

// FinanceCards reads the credit cards with the statement due in a month.
type FinanceCards interface {
	ListCards(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*cards.CardView, error)
}

// FinanceGoals reads the goals with their progress.
type FinanceGoals interface {
	ListGoals(ctx context.Context, uid int64, now time.Time) ([]goals.GoalWithProgress, error)
}

// FinanceInstallmentPlans reads the active installment plans.
type FinanceInstallmentPlans interface {
	ListActivePlans(ctx context.Context, uid int64) ([]*installments.Plan, error)
}

// FinanceCategoryNames returns the names of the expense categories of a user by category id.
type FinanceCategoryNames interface {
	CategoryNames(c core.Context, uid int64) (map[int64]string, error)
}

// FinanceServices holds the finance services available for the read-only finance MCP tools.
type FinanceServices struct {
	Forecast         FinanceForecast
	Limits           FinanceLimits
	Cards            FinanceCards
	Goals            FinanceGoals
	InstallmentPlans FinanceInstallmentPlans
	Categories       FinanceCategoryNames
}

type baseCategoryNames struct{}

func (baseCategoryNames) CategoryNames(c core.Context, uid int64) (map[int64]string, error) {
	list, err := services.TransactionCategories.GetAllCategoriesByUid(c, uid, 0, -1)
	if err != nil {
		return nil, err
	}

	names := make(map[int64]string, len(list))
	for _, category := range list {
		names[category.CategoryId] = category.Name
	}

	return names, nil
}

// DefaultFinanceServices wires the finance modules' default services.
var DefaultFinanceServices = &FinanceServices{
	Forecast:         forecast.Default,
	Limits:           limits.Default,
	Cards:            cards.Default,
	Goals:            goals.Default,
	InstallmentPlans: installments.XormStore{},
	Categories:       baseCategoryNames{},
}

// financeNow returns the current time; tests replace it.
var financeNow = time.Now

// financeLocation returns the client time zone, or the server local one when the MCP client sends none.
func financeLocation(c *core.WebContext) *time.Location {
	if c != nil && c.Context != nil && c.Request != nil {
		if loc, err := c.GetClientTimezone(); err == nil && loc != nil {
			return loc
		}
	}

	return time.Local
}

// formatMoney formats centavos as a human string, such as "R$ 1.234,56" or "-R$ 0,50".
// An empty currency means BRL. Other currencies are shown with their code, such as "USD 10,00".
func formatMoney(cents int64, currency string) string {
	symbol := "R$"
	if currency != "" && currency != "BRL" {
		symbol = currency
	}

	negative := cents < 0
	// Work in unsigned arithmetic so math.MinInt64 does not overflow.
	abs := uint64(cents)
	if negative {
		abs = -abs
	}

	units := strconv.FormatUint(abs/100, 10)
	var grouped strings.Builder
	for i, digit := range units {
		if i > 0 && (len(units)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(digit)
	}

	sign := ""
	if negative {
		sign = "-"
	}

	return sign + symbol + " " + grouped.String() + "," + pad2(abs%100)
}

func pad2(n uint64) string {
	if n < 10 {
		return "0" + strconv.FormatUint(n, 10)
	}

	return strconv.FormatUint(n, 10)
}

// formatDate formats a unix time as YYYY-MM-DD in loc; zero means no date.
func formatDate(unixTime int64, loc *time.Location) string {
	if unixTime <= 0 {
		return ""
	}

	return time.Unix(unixTime, 0).In(loc).Format("2006-01-02")
}
