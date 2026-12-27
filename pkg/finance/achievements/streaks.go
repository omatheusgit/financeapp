package achievements

import (
	"fmt"
	"slices"
	"time"
)

// Kinds of the achievements made of closed months, plus the reserve.
const (
	KindSaving       = "saving"
	KindInBlack      = "inBlack"
	KindWithinLimits = "withinLimits"
	KindBillsOnTime  = "billsOnTime"
	KindReserve      = "reserve"
)

// historyMonths bounds how many closed months are evaluated.
const historyMonths = 24

// provisionalDays is the day of the following month up to whose end a closed month stays
// provisional: payments and expenses of its last days are often recorded after it closed.
const provisionalDays = 10

// final reports whether the results of month can be stored. now is in the user's time zone.
func final(month Month, now time.Time) bool {
	next := month.add(1)
	return !now.Before(time.Date(next.Year(), time.Month(next.Number()), provisionalDays+1, 0, 0, 0, 0, now.Location()))
}

// reserveAverageMonths is how many closed months make the average expense of the reserve.
const reserveAverageMonths = 3

var (
	streakKinds = []string{KindSaving, KindInBlack, KindWithinLimits, KindBillsOnTime}
	streakMarks = map[string][]int{
		KindSaving:       {3, 6, 12},
		KindInBlack:      {1, 3, 6, 12},
		KindWithinLimits: {1, 3, 6},
		KindBillsOnTime:  {1, 3, 6},
	}
	reserveMarks = []int{1, 3, 6}
)

// Month is a calendar month as year*12 + month - 1, so months are consecutive integers.
type Month int

func monthOf(t time.Time) Month { return Month(t.Year()*12 + int(t.Month()) - 1) }

func (m Month) add(n int) Month { return m + Month(n) }

// Year returns the calendar year.
func (m Month) Year() int { return int(m) / 12 }

// Number returns the month of the year, 1 to 12.
func (m Month) Number() int { return int(m)%12 + 1 }

// String returns "YYYY-MM".
func (m Month) String() string { return fmt.Sprintf("%04d-%02d", m.Year(), m.Number()) }

// Streak is one achievement made of consecutive closed months.
type Streak struct {
	Kind  string `json:"kind"`
	Marks []int  `json:"marks"`
	// EarnedMark is the highest mark the best streak ever reached, 0 when none.
	EarnedMark int `json:"earnedMark"`
	// BestStreak is the longest run of months that met the rule.
	BestStreak int `json:"bestStreak"`
	// EarnedMonth is the month ("YYYY-MM") that first reached EarnedMark, "" when none.
	EarnedMonth string `json:"earnedMonth"`
	// CurrentStreak ends in the last closed month.
	CurrentStreak int `json:"currentStreak"`
	// NextMark is the first mark not earned yet, 0 when all are.
	NextMark int `json:"nextMark"`
}

// Reserve is how long the emergency money covers the average expense.
type Reserve struct {
	// Available is false while the last 3 closed months do not all have expenses.
	Available bool `json:"available"`
	// Months is in tenths: 25 is two months and a half.
	Months      int64  `json:"months"`
	EarnedMark  int    `json:"earnedMark"`
	EarnedMonth string `json:"earnedMonth"`
	NextMark    int    `json:"nextMark"`
}

func nextMark(marks []int, earned int) int {
	for _, mark := range marks {
		if mark > earned {
			return mark
		}
	}

	return 0
}

// streak applies the rule to the months that counted; a month missing from met breaks the run.
func streak(kind string, met map[Month]bool, lastClosed Month) Streak {
	marks := streakMarks[kind]
	result := Streak{Kind: kind, Marks: marks}

	months := make([]Month, 0, len(met))
	for m, ok := range met {
		if ok && m <= lastClosed {
			months = append(months, m)
		}
	}
	slices.Sort(months)

	run := 0
	for i, m := range months {
		if i > 0 && months[i-1] == m-1 {
			run++
		} else {
			run = 1
		}

		result.BestStreak = max(result.BestStreak, run)

		for _, mark := range marks {
			if run >= mark && mark > result.EarnedMark {
				result.EarnedMark, result.EarnedMonth = mark, m.String()
			}
		}

		if m == lastClosed {
			result.CurrentStreak = run
		}
	}

	result.NextMark = nextMark(marks, result.EarnedMark)

	return result
}

// reserveCover returns the covered months in tenths and the highest mark they reach, given the
// balance and the total expense of the averaged months. Integers only.
func reserveCover(balance, expense int64) (tenths int64, mark int) {
	balance = max(balance, 0)

	for _, m := range reserveMarks {
		if balance*reserveAverageMonths >= int64(m)*expense {
			mark = m
		}
	}

	return balance * reserveAverageMonths * 10 / expense, mark
}

// withinLimits: some limited category had expense and no limit was passed.
func withinLimits(spent, limit []int64) bool {
	any := false

	for i := range spent {
		if spent[i] > limit[i] {
			return false
		}
		any = any || spent[i] > 0
	}

	return any
}

// Due is a bill occurrence or a card statement due in one month.
type Due struct {
	Month       Month
	DueUnixTime int64
	// RegisteredUnixTime is when the bill or the card account was created in the app.
	RegisteredUnixTime int64
	// Card statements must also be covered by the amount paid. Owed is in centavos.
	Card       bool
	Owed       int64
	Paid       bool
	PaidAmount int64
	// PaidUnixTime is the payment date the user gave.
	PaidUnixTime int64
}

// onTime reports whether the month had something due and all of it was paid by the due day.
// Months before a bill or card was registered do not look at it, and a statement with nothing
// owed is not due.
func onTime(dues []Due, month Month, loc *time.Location) bool {
	day := func(unix int64) string { return time.Unix(unix, 0).In(loc).Format(time.DateOnly) }
	any := false

	for _, d := range dues {
		if d.Month != month || monthOf(time.Unix(d.RegisteredUnixTime, 0).In(loc)) > month || (d.Card && d.Owed <= 0) {
			continue
		}

		if !d.Paid || day(d.PaidUnixTime) > day(d.DueUnixTime) {
			return false
		}

		// Same proof as a paid-off purchase: "paid" with nothing or with less is not enough.
		if d.Card && (d.PaidAmount <= 0 || d.PaidAmount < d.Owed) {
			return false
		}

		any = true
	}

	return any
}
