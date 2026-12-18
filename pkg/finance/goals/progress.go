package goals

import "time"

// Progress is the computed state of a goal. Amounts are in centavos.
type Progress struct {
	Saved     int64 `json:"saved"`
	Remaining int64 `json:"remaining"`
	// Percent is floor(saved * 100 / target), clamped to 0..100.
	Percent int `json:"percent"`
	// Reached is true when saved >= target. It does not change the goal status.
	Reached bool `json:"reached"`
	// The fields below are only set when the goal has a target date.
	HasTargetDate bool `json:"hasTargetDate"`
	// MonthsLeft counts the months from the current month through the target month (at least 1).
	MonthsLeft int `json:"monthsLeft"`
	// MonthlyNeeded is remaining / MonthsLeft, rounded up to the centavo.
	MonthlyNeeded int64 `json:"monthlyNeeded"`
	// Overdue is true when the target date is before today and the goal is not reached.
	Overdue bool `json:"overdue"`
	// OnTrack is true when saved is at least the amount expected by a straight line from the
	// initial amount in the creation month to the target amount in the target month.
	OnTrack bool `json:"onTrack"`
}

// ComputeProgress returns the progress of goal given the sum of its contributions,
// with "now" in the user's time zone.
func ComputeProgress(goal *Goal, contributionSum int64, now time.Time) Progress {
	p := Progress{Saved: goal.InitialAmount + contributionSum}

	if p.Saved < goal.TargetAmount {
		p.Remaining = goal.TargetAmount - p.Saved
	}
	p.Reached = p.Remaining == 0

	switch {
	case p.Saved <= 0:
		p.Percent = 0
	case p.Saved >= goal.TargetAmount:
		p.Percent = 100
	default:
		p.Percent = int(p.Saved * 100 / goal.TargetAmount)
	}

	target, ok := goal.TargetDate(now.Location())
	if !ok {
		return p
	}

	p.HasTargetDate = true
	p.MonthsLeft = monthsBetween(now, target) + 1
	if p.MonthsLeft < 1 {
		p.MonthsLeft = 1
	}
	p.MonthlyNeeded = ceilDiv(p.Remaining, int64(p.MonthsLeft))

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	targetDay := time.Date(target.Year(), target.Month(), target.Day(), 0, 0, 0, 0, now.Location())
	p.Overdue = !p.Reached && targetDay.Before(today)

	switch {
	case p.Reached:
		p.OnTrack = true
	case p.Overdue:
		p.OnTrack = false
	default:
		p.OnTrack = p.Saved >= expectedSaved(goal, now, target)
	}

	return p
}

// expectedSaved is the amount a goal should have by the current month on a straight line from
// the initial amount in the creation month to the target amount in the target month.
func expectedSaved(goal *Goal, now time.Time, target time.Time) int64 {
	created := now
	if goal.CreatedUnixTime > 0 {
		created = time.Unix(goal.CreatedUnixTime, 0).In(now.Location())
	}

	total := monthsBetween(created, target)
	if total <= 0 {
		return goal.InitialAmount
	}

	elapsed := monthsBetween(created, now)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > total {
		elapsed = total
	}

	return goal.InitialAmount + ceilDiv((goal.TargetAmount-goal.InitialAmount)*int64(elapsed), int64(total))
}

// monthsBetween returns the number of calendar months from a's month to b's month (negative if b is earlier).
func monthsBetween(a time.Time, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
}

// ceilDiv divides a non-negative a by a positive b, rounding up.
func ceilDiv(a int64, b int64) int64 {
	if a <= 0 {
		return 0
	}

	return (a + b - 1) / b
}
