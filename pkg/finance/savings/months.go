package savings

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// MonthLayout is the layout of MonthYield.Month ("2026-12").
const MonthLayout = "2006-01"

// MonthYield is the closed yield of one box in one month. Confirmed is what the owner confirmed
// in value checks dated in the month; Estimated is the CDI estimate of the business days after
// the last check. Total is the sum. A closed row is a record: it is never rewritten.
type MonthYield struct {
	AccountId      int64  `xorm:"PK" json:"accountId,string"`
	Month          string `xorm:"PK VARCHAR(7)" json:"month"`
	Uid            int64  `xorm:"NOT NULL" json:"-"`
	Confirmed      int64  `xorm:"NOT NULL" json:"confirmed"`
	Estimated      int64  `xorm:"NOT NULL" json:"estimated"`
	Zone           string `xorm:"VARCHAR(40) NOT NULL" json:"zone"`
	ClosedUnixTime int64  `json:"closedUnixTime"`
}

// TableName returns the database table name.
func (MonthYield) TableName() string { return "finance_savings_month" }

// Total is Confirmed + Estimated.
func (m MonthYield) Total() int64 { return m.Confirmed + m.Estimated }

// MonthStore keeps closed months.
type MonthStore interface {
	// ListMonths returns the closed months of the user, oldest first. accountId 0 means every box.
	ListMonths(ctx context.Context, uid, accountId int64) ([]*MonthYield, error)
	// AddMonth stores a closed month; an existing (box, month) is left as it is.
	AddMonth(ctx context.Context, m *MonthYield) (bool, error)
	// BoxOwners returns every user that has a box (uid 0 of the jobs).
	BoxOwners(ctx context.Context) ([]int64, error)
}

// MonthEstimator is the part of the estimator that can estimate a past month.
type MonthEstimator interface {
	EstimateMonth(ctx context.Context, box *Box, movements []Movement, anchor time.Time, loc *time.Location, year int, month time.Month) (Estimate, error)
}

// Rates may be fetched late: a month is closed only when the stored CDI reaches this
// many days before its end, so a month is never closed with a rate gap.
const rateSlackDays = 5

// monthJobEvery is the minimum time between two runs of the month job in one process.
const monthJobEvery = 6 * time.Hour

// CloseMonths closes every month that is over (before the month of now, in loc) and not closed
// yet, for every box of the user, starting at the month of its first movement. It is safe to run
// again: closed months are never rewritten. A month waits (and is tried again by the next run) while
// the stored CDI does not cover it. It returns how many rows were added.
func (s *Service) CloseMonths(ctx context.Context, uid int64, loc *time.Location, now time.Time) (int, error) {
	est, ok := s.Estimator.(MonthEstimator)
	if s.Months == nil || !ok || s.Rates == nil {
		return 0, nil
	}

	latest, err := s.Rates.LatestCdi(ctx)
	if err != nil {
		return 0, err
	}
	latestSavings, err := s.Rates.LatestSavings(ctx)
	if err != nil {
		return 0, err
	}

	boxes, err := s.Store.ListBoxes(ctx, uid)
	if err != nil {
		return 0, err
	}

	existing, err := s.Months.ListMonths(ctx, uid, 0)
	if err != nil {
		return 0, err
	}
	closed := make(map[string]bool, len(existing))
	for _, m := range existing {
		closed[monthKey(m.AccountId, m.Month)] = true
	}

	nowLocal := now.In(loc)
	thisMonth := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, loc)
	added := 0

	for _, box := range boxes {
		account, err := s.Accounts.GetAccount(ctx, uid, box.AccountId)
		if err != nil || account == nil || account.Deleted {
			continue
		}

		transactions, err := s.Ledger.AccountTransactions(ctx, uid, box.AccountId)
		if err != nil {
			return added, err
		}
		yieldIds, err := s.Store.YieldTransactionIds(ctx, uid, box.AccountId)
		if err != nil {
			return added, err
		}
		movements := Movements(transactions, box.AccountId, yieldIds)
		if len(movements) == 0 {
			continue
		}
		checks, err := s.Store.ListChecks(ctx, uid, box.AccountId, 1000)
		if err != nil {
			return added, err
		}

		first := time.Unix(movements[0].UnixTime, 0).In(loc)
		for month := time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, loc); month.Before(thisMonth); month = month.AddDate(0, 1, 0) {
			key := month.Format(MonthLayout)
			if closed[monthKey(box.AccountId, key)] {
				continue
			}

			next := month.AddDate(0, 1, 0)
			covered := latest
			if followsSavingsRule(box) {
				covered = latestSavings
			}
			if box.YieldKind != YieldNone && (covered == nil || covered.Date().Before(time.Date(month.Year(), month.Month()+1, 1-rateSlackDays, 0, 0, 0, 0, time.UTC))) {
				break // the rates do not cover this month (nor the next ones) yet
			}

			row := &MonthYield{
				AccountId:      box.AccountId,
				Month:          key,
				Uid:            uid,
				Confirmed:      confirmedBetween(movements, month, next),
				Zone:           loc.String(),
				ClosedUnixTime: now.Unix(),
			}
			if box.YieldKind != YieldNone {
				var anchor time.Time
				for _, c := range checks { // newest first
					if c.CheckedUnixTime < next.Unix() {
						anchor = time.Unix(c.CheckedUnixTime, 0)
						break
					}
				}
				estimate, err := est.EstimateMonth(ctx, box, movements, anchor, loc, month.Year(), month.Month())
				if err != nil {
					return added, err
				}
				row.Estimated = estimate.MonthPending
			}

			ok, err := s.Months.AddMonth(ctx, row)
			if err != nil {
				return added, err
			}
			if ok {
				added++
			}
		}
	}

	return added, nil
}

func monthKey(accountId int64, month string) string {
	return fmt.Sprintf("%d/%s", accountId, month)
}

// confirmedBetween sums the confirmed yields dated in [from, to).
func confirmedBetween(movements []Movement, from, to time.Time) int64 {
	var sum int64
	for _, m := range movements {
		if m.Kind == MovementYield && m.UnixTime >= from.Unix() && m.UnixTime < to.Unix() {
			sum += m.Amount
		}
	}
	return sum
}

// MonthHistory returns the closed months of the user (one box when accountId > 0), oldest first.
// It is the simple read for charts: one row per box and month.
func (s *Service) MonthHistory(ctx context.Context, uid, accountId int64) ([]*MonthYield, error) {
	if s.Months == nil {
		return []*MonthYield{}, nil
	}

	rows, err := s.Months.ListMonths(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Month != rows[j].Month {
			return rows[i].Month < rows[j].Month
		}
		return rows[i].AccountId < rows[j].AccountId
	})

	return rows, nil
}

// MonthZone is the zone months are closed in: America/Sao_Paulo (the base has no per-user zone
// the jobs can read), or UTC-3 where the zone database is missing.
func MonthZone() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("America/Sao_Paulo", -3*3600)
}

// RunMonthJob closes the finished months of every user's boxes. Safe to call every day.
func RunMonthJob(c core.Context) error {
	return Default.runMonthJob(c, time.Now())
}

func (s *Service) runMonthJob(ctx core.Context, now time.Time) error {
	if s.Months == nil {
		return nil
	}

	// The job is scheduled often (like the other finance jobs) but closing months changes
	// something only once a month: look every few hours (and at startup).
	s.monthJobMu.Lock()
	if !s.monthJobLast.IsZero() && now.Sub(s.monthJobLast) < monthJobEvery {
		s.monthJobMu.Unlock()
		return nil
	}
	s.monthJobLast = now
	s.monthJobMu.Unlock()

	uids, err := s.Months.BoxOwners(ctx)
	if err != nil {
		return err
	}

	for _, uid := range uids {
		added, err := s.CloseMonths(ctx, uid, MonthZone(), now)
		if err != nil {
			log.Warnf(ctx, "[savings.RunMonthJob] uid %d: %s", uid, err.Error())
			continue
		}
		if added > 0 {
			log.Infof(ctx, "[savings.RunMonthJob] uid %d: closed %d month(s)", uid, added)
		}
	}

	return nil
}
