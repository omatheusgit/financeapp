package insights

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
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

// Transactions counts the user's transactions.
type Transactions interface {
	// Count returns the transactions between min and max (unix seconds, inclusive); 0 means unbounded.
	Count(ctx context.Context, uid int64, minUnix, maxUnix int64) (int64, error)
}

// Service gathers the rule inputs.
type Service struct {
	Goals        Goals
	Limits       Limits
	Transactions Transactions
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

	result := Compute(in)
	return &result, nil
}
