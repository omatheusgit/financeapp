package achievements

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
)

// Record is one stored result: a closed month of a kind that depends on data that can be edited
// later (Mark 0), or a reserve mark reached (Mark 1, 3 or 6).
type Record struct {
	Uid             int64  `xorm:"PK"`
	Kind            string `xorm:"VARCHAR(16) PK"`
	ReferenceYear   int    `xorm:"PK"`
	ReferenceMonth  int    `xorm:"PK"`
	Mark            int    `xorm:"PK"`
	Met             bool   `xorm:"NOT NULL"`
	CreatedUnixTime int64
}

// TableName returns the database table name.
func (Record) TableName() string { return "finance_achievement_result" }

func (r *Record) month() Month { return Month(r.ReferenceYear*12 + r.ReferenceMonth - 1) }

// Results stores what was evaluated.
type Results interface {
	ListRecords(ctx context.Context, uid int64) ([]*Record, error)
	// AddRecord stores a result unless its key already exists; it reports whether it did.
	AddRecord(ctx context.Context, record *Record) (bool, error)
}

// Money reads what came in, went out and was saved.
type Money interface {
	// FirstMonth returns the month of the user's first transaction, moved up to from when it is
	// older, and false when there is none before the month after to.
	FirstMonth(ctx context.Context, uid int64, from, to Month, loc *time.Location) (Month, bool, error)
	// Totals returns the income and expense of the month, company and third-party left out.
	Totals(ctx context.Context, uid int64, month Month, loc *time.Location) (income, expense int64, err error)
	// Saved returns what went from the money to spend into savings, minus what came back.
	Saved(ctx context.Context, uid int64, month Month, loc *time.Location) (int64, error)
}

// Limits reads the limits in force in a month and what was spent against them.
type Limits interface {
	Status(ctx context.Context, uid int64, year, month int, loc *time.Location) (*limits.MonthStatus, error)
}

// Dues reads the bills and card statements due in the months.
type Dues interface {
	Dues(ctx context.Context, uid int64, months []Month, now time.Time) ([]Due, error)
}

// ReserveBalances reads the emergency money.
type ReserveBalances interface {
	// ReserveBalance adds the recorded balance of the reserve boxes not linked to a goal.
	ReserveBalance(ctx context.Context, uid int64, now time.Time) (int64, error)
}

// History evaluates the closed months, lazily, when the list is asked.
type History struct {
	Results Results
	Money   Money
	Limits  Limits
	Dues    Dues
	Reserve ReserveBalances
}

// apply fills the streaks and the reserve of result. now is in the user's time zone.
func (h *History) apply(ctx context.Context, uid int64, now time.Time, result *Result) error {
	loc := now.Location()
	current := monthOf(now)
	lastClosed := current.add(-1)

	records, err := h.Results.ListRecords(ctx, uid)
	if err != nil {
		return err
	}

	met := map[string]map[Month]bool{}
	for _, kind := range streakKinds {
		met[kind] = map[Month]bool{}
	}

	evaluated := map[string]map[Month]bool{KindWithinLimits: {}, KindBillsOnTime: {}}
	var reserves []*Record

	for _, r := range records {
		if r.Kind == KindReserve {
			reserves = append(reserves, r)
		} else if seen := evaluated[r.Kind]; seen != nil {
			seen[r.month()] = true
			met[r.Kind][r.month()] = r.Met
		}
	}

	first, found, err := h.Money.FirstMonth(ctx, uid, current.add(-historyMonths), lastClosed, loc)
	if err != nil {
		return err
	}

	expenses := map[Month]int64{}
	var noBills []Month

	for m := first; found && m <= lastClosed; m++ {
		income, expense, err := h.Money.Totals(ctx, uid, m, loc)
		if err != nil {
			return err
		}

		expenses[m] = expense
		met[KindInBlack][m] = expense > 0 && income > expense

		saved, err := h.Money.Saved(ctx, uid, m, loc)
		if err != nil {
			return err
		}

		met[KindSaving][m] = saved > 0

		if !evaluated[KindWithinLimits][m] {
			status, err := h.Limits.Status(ctx, uid, m.Year(), m.Number(), loc)
			if err != nil {
				return err
			}

			spent, limit := make([]int64, len(status.Items)), make([]int64, len(status.Items))
			for i, item := range status.Items {
				spent[i], limit[i] = item.Spent, item.Limit
			}

			met[KindWithinLimits][m] = withinLimits(spent, limit)
			if final(m, now) {
				if err := h.store(ctx, uid, KindWithinLimits, m, 0, met[KindWithinLimits][m], now, result); err != nil {
					return err
				}
			}
		}

		if !evaluated[KindBillsOnTime][m] {
			noBills = append(noBills, m)
		}
	}

	if len(noBills) > 0 {
		dues, err := h.Dues.Dues(ctx, uid, noBills, now)
		if err != nil {
			return err
		}

		for _, m := range noBills {
			met[KindBillsOnTime][m] = onTime(dues, m, loc)
			if final(m, now) {
				if err := h.store(ctx, uid, KindBillsOnTime, m, 0, met[KindBillsOnTime][m], now, result); err != nil {
					return err
				}
			}
		}
	}

	for _, kind := range streakKinds {
		s := streak(kind, met[kind], lastClosed)
		result.Streaks = append(result.Streaks, s)
		if s.EarnedMark > 0 {
			result.Count++
		}
	}

	return h.applyReserve(ctx, uid, now, expenses, reserves, result)
}

func (h *History) applyReserve(ctx context.Context, uid int64, now time.Time, expenses map[Month]int64, records []*Record, result *Result) error {
	current := monthOf(now)
	reserve := &result.Reserve

	var earned Month
	keep := func(mark int, month Month) {
		if mark > reserve.EarnedMark || (mark == reserve.EarnedMark && month < earned) {
			reserve.EarnedMark, earned = mark, month
		}
	}
	for _, r := range records {
		keep(r.Mark, r.month())
	}

	var total int64
	reserve.Available = true
	for i := 1; i <= reserveAverageMonths; i++ {
		expense := expenses[current.add(-i)]
		reserve.Available = reserve.Available && expense > 0
		total += expense
	}

	if reserve.Available {
		balance, err := h.Reserve.ReserveBalance(ctx, uid, now)
		if err != nil {
			return err
		}

		tenths, mark := reserveCover(balance, total)
		reserve.Months = tenths

		if mark > reserve.EarnedMark {
			if err := h.store(ctx, uid, KindReserve, current, mark, true, now, result); err != nil {
				return err
			}
			keep(mark, current)
		}
	}

	if reserve.EarnedMark > 0 {
		reserve.EarnedMonth = earned.String()
		result.Count++
	}
	reserve.NextMark = nextMark(reserveMarks, reserve.EarnedMark)

	return nil
}

func (h *History) store(ctx context.Context, uid int64, kind string, month Month, mark int, met bool, now time.Time, result *Result) error {
	added, err := h.Results.AddRecord(ctx, &Record{Uid: uid, Kind: kind, ReferenceYear: month.Year(),
		ReferenceMonth: month.Number(), Mark: mark, Met: met, CreatedUnixTime: now.Unix()})
	if added {
		result.stored++
	}

	return err
}
