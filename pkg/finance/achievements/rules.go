// Package achievements lists what the user finished paying, the goals reached and the streaks of
// closed months. The rules are
// in docs/domain/achievements.md (ADR-0018).
package achievements

import (
	"sort"
	"time"
)

// Input holds the facts the rules need. Amounts are in centavos.
type Input struct {
	Now   time.Time
	Plans []PlanFact
	Goals []GoalFact
}

// PlanFact is a non-deleted installment plan.
type PlanFact struct {
	PlanId      int64
	Name        string
	Count       int
	AlreadyPaid int
	TotalAmount int64
	Posted      []PostedFact
	// MissingTransaction is true when a posted installment lost its transaction.
	MissingTransaction bool
	// Card is nil when the last installment is not on a credit card account.
	Card *CardFact
	// OtherCurrency keeps the amounts of the plan out of the sums.
	OtherCurrency bool
}

// PostedFact is one installment posted by the app.
type PostedFact struct {
	Number        int
	Amount        int64
	TransactionId int64
	DueUnixTime   int64
}

// CardFact is the card statement that holds the last installment.
type CardFact struct {
	// Configured is false when the card has no closing and due day.
	Configured    bool
	Paid          bool
	PaidAmount    int64
	PaidUnixTime  int64
	Amount        int64
	DeclaredTotal int64
}

// GoalFact is a non-deleted savings goal.
type GoalFact struct {
	GoalId        int64
	Name          string
	TargetAmount  int64
	InitialAmount int64
	Saved         int64
	Contributions []ContributionFact
}

// ContributionFact is one contribution to (or withdrawal from) a goal.
type ContributionFact struct {
	Id              int64
	Amount          int64
	CreatedUnixTime int64
}

// Result is the response of list.json.
type Result struct {
	// Count is the achievement total. Paid-off purchases are a record and are not counted.
	Count     int        `json:"count"`
	Goals     []Goal     `json:"goals"`
	Purchases []Purchase `json:"purchases"`
	// FreedPerMonth sums the last installment of the purchases finished in the last 12 months.
	FreedPerMonth int64        `json:"freedPerMonth"`
	PaidOffTotal  int64        `json:"paidOffTotal"`
	InProgress    []InProgress `json:"inProgress"`
	Streaks       []Streak     `json:"streaks"`
	Reserve       Reserve      `json:"reserve"`

	// Unseen holds the keys of what was not announced yet (never of goals).
	Unseen []string `json:"unseen"`

	// seeded is how many keys the first run recorded as seen.
	seeded int
	// stored is how many month results this request wrote, for the audit trail.
	stored int
}

// Goal is a reached goal.
type Goal struct {
	GoalId           int64  `json:"goalId,string"`
	Name             string `json:"name"`
	TargetAmount     int64  `json:"targetAmount"`
	AchievedUnixTime int64  `json:"achievedUnixTime"`
}

// Purchase is a paid-off installment purchase.
type Purchase struct {
	PlanId           int64  `json:"planId,string"`
	Name             string `json:"name"`
	Count            int    `json:"count"`
	LastAmount       int64  `json:"lastAmount"`
	TotalAmount      int64  `json:"totalAmount"`
	FinishedUnixTime int64  `json:"finishedUnixTime"`
	// OtherCurrency says the amounts are not in the default currency.
	OtherCurrency bool `json:"otherCurrency"`
}

// InProgress is a purchase that is not finished yet.
type InProgress struct {
	Name  string `json:"name"`
	Paid  int    `json:"paid"`
	Count int    `json:"count"`
}

// Compute applies the rules. It is pure: the clock is in.Now.
func Compute(in Input) Result {
	result := Result{Goals: []Goal{}, Purchases: []Purchase{}, InProgress: []InProgress{}, Streaks: []Streak{}}
	yearAgo := in.Now.AddDate(-1, 0, 0).Unix()

	for _, plan := range in.Plans {
		paid, last := paidInstallments(plan)

		if paid < plan.Count {
			result.InProgress = append(result.InProgress, InProgress{Name: plan.Name, Paid: paid, Count: plan.Count})
			continue
		}

		// Registered as already paid, or a posted transaction was deleted: nothing was followed.
		if last == nil || plan.MissingTransaction {
			continue
		}

		finished := last.DueUnixTime

		if card := plan.Card; card != nil {
			if !card.Configured {
				continue
			}
			if !card.Paid {
				result.InProgress = append(result.InProgress, InProgress{Name: plan.Name, Paid: paid, Count: plan.Count})
				continue
			}
			// "Paid" with nothing, or with less than the statement or its informed total, is not proof.
			if card.PaidAmount <= 0 || card.PaidAmount < max(card.Amount, card.DeclaredTotal) {
				continue
			}
			finished = card.PaidUnixTime
		}

		result.Purchases = append(result.Purchases, Purchase{PlanId: plan.PlanId, Name: plan.Name, Count: plan.Count,
			LastAmount: last.Amount, TotalAmount: plan.TotalAmount, FinishedUnixTime: finished, OtherCurrency: plan.OtherCurrency})

		if plan.OtherCurrency {
			continue
		}

		result.PaidOffTotal += plan.TotalAmount
		if finished > yearAgo {
			result.FreedPerMonth += last.Amount
		}
	}

	for _, goal := range in.Goals {
		if goal.InitialAmount >= goal.TargetAmount || goal.Saved < goal.TargetAmount {
			continue
		}

		result.Goals = append(result.Goals, Goal{GoalId: goal.GoalId, Name: goal.Name, TargetAmount: goal.TargetAmount,
			AchievedUnixTime: reachedAt(goal)})
	}

	result.Count = len(result.Goals)

	sort.SliceStable(result.Purchases, func(i, j int) bool {
		return result.Purchases[i].FinishedUnixTime > result.Purchases[j].FinishedUnixTime
	})
	sort.SliceStable(result.Goals, func(i, j int) bool {
		return result.Goals[i].AchievedUnixTime > result.Goals[j].AchievedUnixTime
	})
	// Fewest installments left first; with a tie, the one with more already paid.
	sort.SliceStable(result.InProgress, func(i, j int) bool {
		a, b := result.InProgress[i], result.InProgress[j]
		if a.Count-a.Paid != b.Count-b.Paid {
			return a.Count-a.Paid < b.Count-b.Paid
		}
		return a.Paid > b.Paid
	})

	return result
}

// paidInstallments returns how many installments are paid and the last one, when the app posted it.
func paidInstallments(plan PlanFact) (int, *PostedFact) {
	paid := plan.AlreadyPaid
	seen := make(map[int]bool, len(plan.Posted))
	var last *PostedFact

	for i := range plan.Posted {
		entry := &plan.Posted[i]
		if entry.Number <= plan.AlreadyPaid || entry.Number > plan.Count || seen[entry.Number] {
			continue
		}

		seen[entry.Number] = true
		paid++

		if entry.Number == plan.Count {
			last = entry
		}
	}

	return paid, last
}

// reachedAt returns when the running sum reached the target after the last time it was below it.
func reachedAt(goal GoalFact) int64 {
	list := append([]ContributionFact(nil), goal.Contributions...)
	sort.Slice(list, func(i, j int) bool {
		if list[i].CreatedUnixTime != list[j].CreatedUnixTime {
			return list[i].CreatedUnixTime < list[j].CreatedUnixTime
		}
		return list[i].Id < list[j].Id
	})

	saved := goal.InitialAmount
	var reached int64

	for _, c := range list {
		before := saved
		saved += c.Amount

		if before < goal.TargetAmount && saved >= goal.TargetAmount {
			reached = c.CreatedUnixTime
		}
	}

	return reached
}
