package insights

import (
	"context"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
)

// Goals reads the user's goals through the goals module.
type Goals interface {
	ListGoals(ctx context.Context, uid int64, now time.Time) ([]goals.GoalWithProgress, error)
	LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error)
}

// Limits reads the month status of the user's limits through the limits module.
type Limits interface {
	MonthItems(ctx context.Context, uid int64, year, month int, loc *time.Location) ([]LimitItem, error)
}

// Savings reads the user's savings boxes (optional: without it the savings tips are skipped).
type Savings interface {
	ListBoxes(ctx context.Context, uid int64, now time.Time) ([]savings.BoxView, error)
}

// Transactions counts the user's transactions.
type Transactions interface {
	// Count returns the transactions between min and max (unix seconds, inclusive); 0 means unbounded.
	Count(ctx context.Context, uid int64, minUnix, maxUnix int64) (int64, error)
}

// Members tells when the user registered.
type Members interface {
	RegisteredAt(ctx context.Context, uid int64) (int64, error)
}

// Money reads how the month stands.
type Money interface {
	// Status says whether the money does not cover the month, how many payments are late and the
	// names of the registered bills.
	Status(ctx context.Context, uid int64, now time.Time) (safeNegative bool, overdue int, billNames []string, err error)
}

// Repeated reads the expenses that repeat every month.
type Repeated interface {
	Expected(ctx context.Context, uid int64, now time.Time) ([]Expected, error)
}

// Ledger reads the expense entries.
type Ledger interface {
	Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Expense, error)
}

// Service gathers the rule inputs.
type Service struct {
	Goals        Goals
	Limits       Limits
	Transactions Transactions
	Savings      Savings  // optional
	Money        Money    // optional
	Repeated     Repeated // optional
	Ledger       Ledger   // optional
	Members      Members  // optional
}

// Daily returns the insights and the mood for now (in the client's time zone).
func (s *Service) Daily(ctx context.Context, uid int64, now time.Time) (*Daily, error) {
	in := Input{Now: now}

	var err error
	if in.Goals, err = s.Goals.ListGoals(ctx, uid, now); err != nil {
		return nil, err
	}

	if in.LastContribution, err = s.Goals.LastContributionTimes(ctx, uid); err != nil {
		return nil, err
	}

	if in.Limits, err = s.Limits.MonthItems(ctx, uid, now.Year(), int(now.Month()), now.Location()); err != nil {
		return nil, err
	}

	if s.Savings != nil {
		boxes, err := s.Savings.ListBoxes(ctx, uid, now)
		if err != nil {
			return nil, err
		}
		for _, b := range boxes {
			item := SavingsItem{
				AccountId: b.AccountId, Name: b.Name,
				Yields: b.YieldKind != savings.YieldNone, HasMoney: b.Balance > 0 || b.Principal > 0,
				CreatedUnix: b.CreatedUnixTime, UnderIof: b.UnderIof, IofFreeDate: b.IofFreeDate,
			}
			if b.LastCheck != nil {
				item.LastCheckUnix = b.LastCheck.CheckedUnixTime
			}
			in.Savings = append(in.Savings, item)
		}
	}

	since := now.Add(-NoEntriesDays * day).Unix()
	if in.RecentTransactions, err = s.Transactions.Count(ctx, uid, since, now.Unix()); err != nil {
		return nil, err
	}

	// The total only matters to tell "no entries lately" from "never used".
	if in.RecentTransactions == 0 {
		if in.TotalTransactions, err = s.Transactions.Count(ctx, uid, 0, 0); err != nil {
			return nil, err
		}
	}

	// Someone who registered days ago has not forgotten anything yet.
	if s.Members != nil && in.RecentTransactions == 0 && in.TotalTransactions > 0 {
		registered, err := s.Members.RegisteredAt(ctx, uid)
		if err != nil {
			return nil, err
		}
		in.NewUser = registered > since
	}

	var billNames []string
	if s.Money != nil {
		if in.SafeNegative, in.OverdueBills, billNames, err = s.Money.Status(ctx, uid, now); err != nil {
			return nil, err
		}
	}

	if s.Repeated != nil {
		expected, err := s.Repeated.Expected(ctx, uid, now)
		if err != nil {
			return nil, err
		}

		// What is also a bill is asked about in the bills block, not twice.
		isBill := make(map[string]bool, len(billNames))
		for _, name := range billNames {
			isBill[strings.ToLower(strings.TrimSpace(name))] = true
		}

		in.Recurring = expected

		for _, e := range expected {
			if !isBill[strings.ToLower(strings.TrimSpace(e.Name))] {
				in.Expected = append(in.Expected, e)
			}
		}
	}

	if s.Ledger != nil {
		if in.Expenses, err = s.Ledger.Expenses(ctx, uid, now.Add(-WeekdayWindowDays*day), now); err != nil {
			return nil, err
		}
	}

	result := Compute(in)
	return &result, nil
}
