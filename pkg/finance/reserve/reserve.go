// Package reserve says how long the emergency money lasts. It is the only place that calculates
// it: the "Guardar" screens and the achievements read the same numbers (ADR-0041).
package reserve

import (
	"context"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
)

// Reader is what other modules use.
type Reader interface {
	// Coverage returns the reserve at now, in the user's time zone.
	Coverage(ctx context.Context, uid int64, now time.Time) (*Coverage, error)
}

// Months is a number of months in tenths, rounded down: 29 is 2.9. In JSON it is 2.9.
type Months int64

// MarshalJSON implements json.Marshaler.
func (m Months) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(int64(m/10), 10) + "." + strconv.FormatInt(int64(m%10), 10)), nil
}

// Coverage is the reserve against the usual spending. Money is in centavos of the default currency.
type Coverage struct {
	Total       int64  `json:"total"`
	MonthlyCost int64  `json:"monthlyCost"`
	Months      Months `json:"months"`
	// Confirmed says the cost is not a guess: the owner confirmed it, or the last 3 closed months
	// all had expenses.
	Confirmed bool `json:"confirmed"`
	// Estimated says part of the total depends on estimated yield or taxes.
	Estimated bool `json:"estimated"`
	// SuggestedCost is the average of the projection; OwnerCost says MonthlyCost is the owner's.
	SuggestedCost int64 `json:"suggestedCost"`
	OwnerCost     bool  `json:"ownerCost"`
	GreenMonths   int   `json:"greenMonths"`
	FullMonths    int   `json:"fullMonths"`
}

// Boxes reads the savings boxes with their values (the savings module).
type Boxes interface {
	ListBoxes(ctx context.Context, uid int64, now time.Time) ([]savings.BoxView, error)
}

// Goals reads the goals (the goals module).
type Goals interface {
	ListGoals(ctx context.Context, uid int64, now time.Time) ([]goals.GoalWithProgress, error)
}

// Company tells which accounts belong to the company.
type Company interface {
	AccountIds(ctx context.Context, uid int64) ([]int64, error)
}

// Currencies reads the default currency of the user.
type Currencies interface {
	DefaultCurrency(ctx context.Context, uid int64) (string, error)
}

// Costs reads the usual monthly spending (the forecast module).
type Costs interface {
	ExpenseAverage(ctx context.Context, uid int64, now time.Time, loc *time.Location) (forecast.ExpenseAverage, error)
}

// Service calculates the coverage.
type Service struct {
	Boxes      Boxes
	Goals      Goals
	Company    Company
	Currencies Currencies
	Costs      Costs
	// Settings is optional; nil means the defaults and no confirmed cost.
	Settings SettingsStore
}

// Coverage implements Reader.
func (s *Service) Coverage(ctx context.Context, uid int64, now time.Time) (*Coverage, error) {
	cost, err := s.Costs.ExpenseAverage(ctx, uid, now, now.Location())
	if err != nil {
		return nil, err
	}

	settings := defaultSettings()
	if s.Settings != nil {
		if settings, err = s.Settings.Settings(ctx, uid); err != nil {
			return nil, err
		}
	}

	result := &Coverage{MonthlyCost: cost.Amount, Confirmed: cost.Confirmed, SuggestedCost: cost.Amount,
		GreenMonths: settings.GreenMonths, FullMonths: settings.FullMonths}

	if settings.MonthlyCost > 0 {
		result.MonthlyCost, result.OwnerCost, result.Confirmed = settings.MonthlyCost, true, true
	}

	boxes, err := s.Boxes.ListBoxes(ctx, uid, now)
	if err != nil || len(boxes) == 0 {
		return result, err
	}

	list, err := s.Goals.ListGoals(ctx, uid, now)
	if err != nil {
		return nil, err
	}

	companyIds, err := s.Company.AccountIds(ctx, uid)
	if err != nil {
		return nil, err
	}

	currency, err := s.Currencies.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	result.Total, result.Estimated = total(boxes, list, companyIds, currency)
	result.Months = months(result.Total, result.MonthlyCost)

	return result, nil
}

// total adds what the reserve boxes would pay today. Boxes of an existing goal (linked by the box
// or by the goal's account), of the company or in another currency are not emergency money.
func total(boxes []savings.BoxView, list []goals.GoalWithProgress, companyIds []int64, currency string) (sum int64, estimated bool) {
	goalIds, goalAccounts := map[int64]bool{}, map[int64]bool{}
	for _, g := range list {
		goalIds[g.GoalId] = true
		goalAccounts[g.AccountId] = true
	}

	isCompany := company.ToSet(companyIds)

	for _, box := range boxes {
		if box.AssetClass != savings.ClassReserve || box.Currency != currency || goalIds[box.GoalId] ||
			goalAccounts[box.AccountId] || isCompany[box.AccountId] {
			continue
		}

		value := withdrawable(box)
		sum += value

		if value != 0 && (box.PendingYield > 0 || box.Withdrawal.Iof > 0 || box.Withdrawal.Ir > 0) {
			estimated = true
		}
	}

	return max(sum, 0), estimated
}

// withdrawable is what can leave the box today, after IOF and income tax. A grace period or a
// maturity date only releases what the savings module reports as available. Without a
// withdrawal estimate the recorded balance stands for a box that nothing holds.
func withdrawable(box savings.BoxView) int64 {
	w := box.Withdrawal

	switch {
	case w.Rule == "":
		if box.RedeemRule == savings.RedeemGrace || box.RedeemRule == savings.RedeemMaturity {
			return 0
		}
		return box.Balance
	case w.Rule == savings.RedeemGrace || w.Rule == savings.RedeemMaturity:
		return w.Available
	default:
		// daily, unknown and poupança; its yield not credited yet would not be paid today
		return w.Net - w.Uncredited
	}
}

// months is total over cost, in tenths, rounded down; 0 without a cost.
func months(total, cost int64) Months {
	if total <= 0 || cost <= 0 {
		return 0
	}

	return Months(total * 10 / cost)
}
