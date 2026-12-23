package insights

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// spendingInsights returns at most one tip of each kind read from the expenses.
func spendingInsights(in Input) []Insight {
	var out []Insight

	for _, tip := range []*Insight{subscriptionUp(in), limitPace(in), weekdaySpend(in)} {
		if tip != nil {
			out = append(out, *tip)
		}
	}

	return out
}

// subscriptionUp reports the largest recent price increase of a subscription.
func subscriptionUp(in Input) *Insight {
	var top *Expected

	for i, e := range in.Recurring {
		if !e.NewPrice || e.Amount <= e.PreviousAmount || daysBetween(time.Unix(e.LastUnix, 0), in.Now) > priceNewsDays {
			continue
		}

		if top == nil || e.Amount-e.PreviousAmount > top.Amount-top.PreviousAmount {
			top = &in.Recurring[i]
		}
	}

	if top == nil {
		return nil
	}

	return &Insight{
		Id: KindSubscriptionUp + ":" + top.Name, Kind: KindSubscriptionUp, Severity: SeverityInfo,
		Params:   map[string]any{"name": top.Name, "previous": top.PreviousAmount, "amount": top.Amount},
		priority: prioSubscriptionUp,
	}
}

// limitPace reports the variable limit that will be passed first if spending goes on at the same
// daily pace. A category with a fixed repeated expense (rent) has no pace.
func limitPace(in Input) *Insight {
	today := in.Now.Day()
	if today < paceMinDay {
		return nil
	}

	monthStart := time.Date(in.Now.Year(), in.Now.Month(), 1, 0, 0, 0, 0, in.Now.Location())
	daysInMonth := monthStart.AddDate(0, 1, -1).Day()

	var out *Insight
	firstDay := daysInMonth + 1

	for _, l := range in.Limits {
		if l.Limit <= 0 || l.Spent <= 0 || l.Spent > l.Limit {
			continue
		}

		ids := make(map[int64]bool, len(l.CategoryIds))
		for _, id := range l.CategoryIds {
			ids[id] = true
		}

		fixed := false
		for _, e := range in.Recurring {
			fixed = fixed || (e.Fixed && ids[e.CategoryId])
		}

		entries := 0
		for _, e := range in.Expenses {
			if ids[e.CategoryId] && e.Unix >= monthStart.Unix() {
				entries++
			}
		}

		if fixed || entries < paceMinEntries {
			continue
		}

		// The first day on which spent/today*day is above the limit.
		day := int(l.Limit*int64(today)/l.Spent) + 1
		if day > today && day <= daysInMonth && day < firstDay {
			firstDay = day
			out = &Insight{
				Id: idOf(KindLimitPace, l.CategoryId), Kind: KindLimitPace, Severity: SeverityInfo,
				Params:   map[string]any{"categoryName": l.CategoryName, "day": day},
				priority: prioLimitPace,
			}
		}
	}

	return out
}

// weekdaySpend says which weekday has the most variable spending, and only on that weekday, so
// that the same sentence does not repeat every day. The largest entry of each weekday is left
// out, so that one big purchase does not decide.
func weekdaySpend(in Input) *Insight {
	repeated := make(map[string]bool, len(in.Recurring))
	for _, e := range in.Recurring {
		if e.Fixed {
			repeated[strings.ToLower(strings.TrimSpace(e.Name))] = true
		}
	}

	var sum, largest [7]float64
	count := 0
	oldest := in.Now.Unix()

	for _, e := range in.Expenses {
		if repeated[strings.ToLower(strings.TrimSpace(e.Comment))] {
			continue
		}

		w := time.Unix(e.Unix, 0).In(in.Now.Location()).Weekday()
		sum[w] += float64(e.Amount)
		largest[w] = math.Max(largest[w], float64(e.Amount))
		oldest = min(oldest, e.Unix)
		count++
	}

	if count < weekdayMinEntries || daysBetween(time.Unix(oldest, 0), in.Now) < weekdayMinDays {
		return nil
	}

	total, top := 0.0, 0
	for w := range sum {
		sum[w] -= largest[w]
		total += sum[w]
		if sum[w] > sum[top] {
			top = w
		}
	}

	others := (total - sum[top]) / 6
	if sum[top] <= 0 || sum[top] < others*weekdayRatio || top != int(in.Now.Weekday()) {
		return nil
	}

	return &Insight{
		Id: KindWeekdaySpend + ":" + strconv.Itoa(top), Kind: KindWeekdaySpend, Severity: SeverityInfo,
		Params:   map[string]any{"weekday": top},
		priority: prioWeekdaySpend,
	}
}
