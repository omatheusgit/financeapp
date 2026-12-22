// Package insights builds the "daily tip" of the dashboard from simple rules over goals, monthly
// limits and recent entries. It returns only a kind and params per insight; the frontend writes the text.
package insights

import (
	"sort"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
)

// Insight kinds.
const (
	KindGoalNoDeposits = "goal_no_deposits"
	KindGoalOffTrack   = "goal_off_track"
	KindGoalOverdue    = "goal_overdue"
	KindGoalReached    = "goal_reached"
	KindGoalsStale     = "goals_stale"
	KindLimitNear      = "limit_near"
	KindLimitOver      = "limit_over"
	KindNoEntriesDays  = "no_entries_days"
	// Savings boxes: a yield box whose value was not checked for a long time, and money that stops
	// paying IOF within days (waiting a little can save tax).
	KindSavingsCheckStale = "savings_check_stale"
	KindSavingsIofSoon    = "savings_iof_soon"
)

// Severities.
const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityPositive = "positive"
)

// Moods.
const (
	MoodGreat   = "great"
	MoodGood    = "good"
	MoodNeutral = "neutral"
	MoodWorried = "worried"
)

// Thresholds of the rules.
const (
	// MaxInsights is how many insights are returned.
	MaxInsights = 3
	// noDepositsDays is the idle time after which an active goal is reported.
	noDepositsDays = 30
	// minGoalAgeDays is the age a goal needs before goal_no_deposits can fire.
	minGoalAgeDays = 14
	// staleGoalsDays is the idle time of every active goal after which goals_stale fires.
	staleGoalsDays = 7
	// NoEntriesDays is the window without any transaction that fires no_entries_days.
	NoEntriesDays = 3
	// limitNearPercent is the share of a limit that fires limit_near. limit_over needs spending strictly above the limit.
	limitNearPercent = 80
	// savingsCheckDays is the time without a value check after which a box with money and yield is reported.
	savingsCheckDays = 30
	// savingsIofDays is how close (in days) the end of the IOF period must be to report it.
	savingsIofDays = 7
)

const day = 24 * time.Hour

// Insight is one tip. Params hold the values the frontend puts in its text.
type Insight struct {
	Id       string         `json:"id"`
	Kind     string         `json:"kind"`
	Severity string         `json:"severity"`
	Params   map[string]any `json:"params"`

	priority int
}

// Daily is the response of daily.json.
type Daily struct {
	Mood     string    `json:"mood"`
	Insights []Insight `json:"insights"`
}

// LimitItem is the month status of one limited category. Amounts are in centavos.
type LimitItem struct {
	CategoryId   int64
	CategoryName string
	Spent        int64
	Limit        int64
}

// SavingsItem is the part of a savings box the rules read. Amounts are in centavos.
type SavingsItem struct {
	AccountId int64
	Name      string
	// Yields and HasMoney: the box has a yield setup and money in it (only those are checked).
	Yields   bool
	HasMoney bool
	// LastCheckUnix is the time of the last value check, 0 when there was none; CreatedUnix is when the box was set up.
	LastCheckUnix int64
	CreatedUnix   int64
	// UnderIof is the money still inside the IOF days; IofFreeDate ("2006-01-02") is when all of it is free.
	UnderIof    int64
	IofFreeDate string
}

// Input holds everything the rules read.
type Input struct {
	Now   time.Time
	Goals []goals.GoalWithProgress
	// LastContribution is the unix time of the latest contribution per goal id; absent means none.
	LastContribution map[int64]int64
	Limits           []LimitItem
	// RecentTransactions counts transactions in the last NoEntriesDays days.
	RecentTransactions int64
	// Savings are the user's savings boxes (only the fields the rules read).
	Savings []SavingsItem
	// TotalTransactions counts every transaction of the user (only needed when RecentTransactions is 0).
	TotalTransactions int64
}

// Compute applies the rules. Insights are ordered by priority (most urgent first) and cut to
// MaxInsights, but the mood is decided on all of them.
//
// Mood:
//   - neutral when the user has no goals, limits or transactions (nothing to judge);
//   - worried when any limit_over or goal_overdue fired;
//   - neutral when any other warning fired;
//   - great when something positive fired and no warning did;
//   - good otherwise (only info, or nothing).
func Compute(in Input) Daily {
	var all []Insight

	all = append(all, goalInsights(in)...)
	all = append(all, limitInsights(in)...)
	all = append(all, entryInsights(in)...)
	all = append(all, savingsInsights(in)...)

	hasData := len(in.Goals) > 0 || len(in.Limits) > 0 || in.TotalTransactions > 0 || in.RecentTransactions > 0
	result := Daily{Mood: MoodNeutral, Insights: []Insight{}}
	if !hasData {
		return result
	}

	result.Mood = moodOf(all)

	sort.SliceStable(all, func(i, j int) bool { return all[i].priority < all[j].priority })
	if len(all) > MaxInsights {
		all = all[:MaxInsights]
	}
	if len(all) > 0 {
		result.Insights = all
	}

	return result
}

func moodOf(all []Insight) string {
	warning, positive := false, false

	for _, i := range all {
		if i.Kind == KindLimitOver || i.Kind == KindGoalOverdue {
			return MoodWorried
		}

		switch i.Severity {
		case SeverityWarning:
			warning = true
		case SeverityPositive:
			positive = true
		}
	}

	switch {
	case warning:
		return MoodNeutral
	case positive:
		return MoodGreat
	default:
		return MoodGood
	}
}

// Priorities (lower first).
const (
	prioLimitOver = iota + 1
	prioGoalOverdue
	prioLimitNear
	prioGoalOffTrack
	prioGoalNoDeposits
	prioSavingsIof
	prioNoEntries
	prioSavingsCheck
	prioGoalsStale
	prioGoalReached
)

func idOf(kind string, n int64) string { return kind + ":" + strconv.FormatInt(n, 10) }

func daysBetween(from, to time.Time) int {
	if to.Before(from) {
		return 0
	}

	return int(to.Sub(from) / day)
}

func goalInsights(in Input) []Insight {
	var out []Insight
	var noDeposits []Insight
	idleDays := -1 // smallest idle time among active, unreached goals

	for _, g := range in.Goals {
		if g.Goal == nil {
			continue
		}

		goalId := strconv.FormatInt(g.GoalId, 10)
		p := g.Progress

		if g.Status == goals.StatusDone || g.Status == goals.StatusArchived {
			continue
		}

		if p.Reached {
			out = append(out, Insight{
				Id: idOf(KindGoalReached, g.GoalId), Kind: KindGoalReached, Severity: SeverityPositive,
				Params:   map[string]any{"goalId": goalId, "goalName": g.Name},
				priority: prioGoalReached,
			})
			continue
		}

		if p.Overdue {
			out = append(out, Insight{
				Id: idOf(KindGoalOverdue, g.GoalId), Kind: KindGoalOverdue, Severity: SeverityWarning,
				Params:   map[string]any{"goalId": goalId, "goalName": g.Name},
				priority: prioGoalOverdue,
			})
		} else if p.HasTargetDate && !p.OnTrack {
			out = append(out, Insight{
				Id: idOf(KindGoalOffTrack, g.GoalId), Kind: KindGoalOffTrack, Severity: SeverityWarning,
				Params:   map[string]any{"goalId": goalId, "goalName": g.Name, "monthlyNeeded": p.MonthlyNeeded},
				priority: prioGoalOffTrack,
			})
		}

		if g.CreatedUnixTime <= 0 {
			continue
		}

		created := time.Unix(g.CreatedUnixTime, 0)
		last := created
		if t := in.LastContribution[g.GoalId]; t > 0 {
			last = time.Unix(t, 0)
		}

		idle := daysBetween(last, in.Now)
		if idleDays < 0 || idle < idleDays {
			idleDays = idle
		}

		if idle >= noDepositsDays && daysBetween(created, in.Now) >= minGoalAgeDays {
			noDeposits = append(noDeposits, Insight{
				Id: idOf(KindGoalNoDeposits, g.GoalId), Kind: KindGoalNoDeposits, Severity: SeverityWarning,
				Params:   map[string]any{"goalId": goalId, "goalName": g.Name, "days": idle},
				priority: prioGoalNoDeposits,
			})
		}
	}

	// The longest idle goal comes first.
	sort.SliceStable(noDeposits, func(i, j int) bool {
		return noDeposits[i].Params["days"].(int) > noDeposits[j].Params["days"].(int)
	})
	out = append(out, noDeposits...)

	// One aggregated tip, never next to a per-goal goal_no_deposits.
	if len(noDeposits) == 0 && idleDays >= staleGoalsDays {
		out = append(out, Insight{
			Id: KindGoalsStale, Kind: KindGoalsStale, Severity: SeverityInfo,
			Params:   map[string]any{"days": idleDays},
			priority: prioGoalsStale,
		})
	}

	return out
}

func limitInsights(in Input) []Insight {
	var out []Insight

	items := append([]LimitItem(nil), in.Limits...)
	sort.SliceStable(items, func(i, j int) bool { return percentOf(items[i]) > percentOf(items[j]) })

	for _, l := range items {
		if l.Limit <= 0 {
			continue
		}

		percent := percentOf(l)
		params := map[string]any{"categoryName": l.CategoryName, "percent": percent}

		switch {
		// Same rule as limits.ComputeLevel: over means strictly above the limit, exactly 100% is still near.
		case l.Spent > l.Limit:
			out = append(out, Insight{
				Id: idOf(KindLimitOver, l.CategoryId), Kind: KindLimitOver, Severity: SeverityWarning,
				Params: params, priority: prioLimitOver,
			})
		case percent >= limitNearPercent:
			out = append(out, Insight{
				Id: idOf(KindLimitNear, l.CategoryId), Kind: KindLimitNear, Severity: SeverityWarning,
				Params: params, priority: prioLimitNear,
			})
		}
	}

	return out
}

// percentOf is floor(spent * 100 / limit), so 79.9% is never reported as 80%.
func percentOf(l LimitItem) int {
	if l.Limit <= 0 {
		return 0
	}

	return int(l.Spent * 100 / l.Limit)
}

func entryInsights(in Input) []Insight {
	if in.RecentTransactions > 0 || in.TotalTransactions == 0 {
		return nil
	}

	return []Insight{{
		Id: KindNoEntriesDays, Kind: KindNoEntriesDays, Severity: SeverityInfo,
		Params:   map[string]any{"days": NoEntriesDays},
		priority: prioNoEntries,
	}}
}

// savingsInsights reports at most one box for each rule: the one closest to losing IOF, and the
// one unchecked for the longest time.
func savingsInsights(in Input) []Insight {
	var out []Insight

	today := time.Date(in.Now.Year(), in.Now.Month(), in.Now.Day(), 0, 0, 0, 0, time.UTC)
	var iof *Insight
	iofDays := 0
	var stale *Insight
	staleDays := 0

	for _, b := range in.Savings {
		accountId := strconv.FormatInt(b.AccountId, 10)

		if b.UnderIof > 0 && b.IofFreeDate != "" {
			if free, err := time.Parse("2006-01-02", b.IofFreeDate); err == nil {
				days := int(free.Sub(today) / day)
				if days >= 1 && days <= savingsIofDays && (iof == nil || days < iofDays) {
					iofDays = days
					iof = &Insight{
						Id: idOf(KindSavingsIofSoon, b.AccountId), Kind: KindSavingsIofSoon, Severity: SeverityInfo,
						Params:   map[string]any{"accountId": accountId, "boxName": b.Name, "days": days, "amount": b.UnderIof},
						priority: prioSavingsIof,
					}
				}
			}
		}

		if b.Yields && b.HasMoney {
			since := b.CreatedUnix
			if b.LastCheckUnix > 0 {
				since = b.LastCheckUnix
			}
			if since <= 0 {
				continue
			}
			idle := daysBetween(time.Unix(since, 0), in.Now)
			if idle >= savingsCheckDays && idle > staleDays {
				staleDays = idle
				stale = &Insight{
					Id: idOf(KindSavingsCheckStale, b.AccountId), Kind: KindSavingsCheckStale, Severity: SeverityInfo,
					Params:   map[string]any{"accountId": accountId, "boxName": b.Name, "days": idle},
					priority: prioSavingsCheck,
				}
			}
		}
	}

	if iof != nil {
		out = append(out, *iof)
	}
	if stale != nil {
		out = append(out, *stale)
	}

	return out
}
