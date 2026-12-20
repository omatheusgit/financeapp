package installments

import (
	"context"
	"fmt"
	"time"
)

// Store persists plans and entries. The xorm implementation lives in store_xorm.go.
type Store interface {
	// ListActivePlans returns non-deleted plans of one user, or of every user when uid is 0.
	ListActivePlans(ctx context.Context, uid int64) ([]*Plan, error)
	// CreatedNumbers returns the installment numbers whose transaction was created for a plan.
	// Claims still without a transaction are not included.
	CreatedNumbers(ctx context.Context, plan *Plan) ([]int, error)
	// ClaimEntry inserts the entry for (plan, number). It returns false, nil when the
	// entry already exists, so a second run never creates a duplicate.
	ClaimEntry(ctx context.Context, entry *Entry) (bool, error)
	// LinkTransaction stores the transaction created for a claimed entry.
	LinkTransaction(ctx context.Context, entry *Entry, transactionId int64) error
	// ReleaseEntry removes a claimed entry whose transaction failed.
	ReleaseEntry(ctx context.Context, entry *Entry) error
}

// TransactionCreator creates the expense for one installment in the base ledger.
type TransactionCreator interface {
	CreateInstallmentExpense(ctx context.Context, plan *Plan, number int, amount int64, due time.Time) (int64, error)
}

// GoalLinker adds the amount of a posted installment to the goal the plan belongs to.
// goals.Default implements it through GoalContributor in ledger.go.
type GoalLinker interface {
	AddInstallmentContribution(ctx context.Context, uid int64, goalId int64, transactionId int64, amount int64) error
}

// Result reports what one generation run did.
type Result struct {
	Created int `json:"created"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
	// Errors describes each failed installment (plan id, number and cause) for logs.
	Errors []string `json:"errors,omitempty"`
}

// Generator creates the installments that are due.
type Generator struct {
	Store   Store
	Creator TransactionCreator
	// Goals is optional. When nil, plans linked to a goal still create their transactions
	// but add nothing to the goal.
	Goals GoalLinker
}

// GenerateDue creates every installment that is due at now and not created yet,
// for one user or for every user when uid is 0.
// Installments up to AlreadyPaid are never created (no backfill).
func (g *Generator) GenerateDue(ctx context.Context, uid int64, now time.Time) (Result, error) {
	var res Result

	plans, err := g.Store.ListActivePlans(ctx, uid)
	if err != nil {
		return res, err
	}

	for _, plan := range plans {
		r, err := g.generatePlan(ctx, plan, now)
		res.Created += r.Created
		res.Skipped += r.Skipped
		res.Failed += r.Failed
		res.Errors = append(res.Errors, r.Errors...)

		if err != nil {
			return res, fmt.Errorf("plan %d: %w", plan.PlanId, err)
		}
	}

	return res, nil
}

func (g *Generator) generatePlan(ctx context.Context, plan *Plan, now time.Time) (Result, error) {
	var res Result

	parts, err := Split(plan.TotalAmount, plan.Count)
	if err != nil {
		return res, err
	}

	created, err := g.Store.CreatedNumbers(ctx, plan)
	if err != nil {
		return res, err
	}

	done := make(map[int]bool, len(created))
	for _, n := range created {
		done[n] = true
	}

	for n := plan.AlreadyPaid + 1; n <= plan.Count; n++ {
		due := plan.DueDate(n)
		if due.After(now) {
			break
		}

		if done[n] {
			res.Skipped++
			continue
		}

		entry := &Entry{
			Uid:             plan.Uid,
			PlanId:          plan.PlanId,
			Number:          n,
			Amount:          parts[n-1],
			DueUnixTime:     due.Unix(),
			CreatedUnixTime: now.Unix(),
		}

		claimed, err := g.Store.ClaimEntry(ctx, entry)
		if err != nil {
			return res, err
		}

		if !claimed {
			res.Skipped++
			continue
		}

		txId, err := g.Creator.CreateInstallmentExpense(ctx, plan, n, entry.Amount, due)
		if err != nil {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("plan %d installment %d/%d: %v", plan.PlanId, n, plan.Count, err))
			if relErr := g.Store.ReleaseEntry(ctx, entry); relErr != nil {
				return res, fmt.Errorf("create transaction: %v; release entry: %w", err, relErr)
			}
			continue
		}

		if err := g.Store.LinkTransaction(ctx, entry, txId); err != nil {
			return res, err
		}

		res.Created++

		// A failed contribution (goal archived or deleted) never fails the installment: the expense
		// already happened. A re-run does not retry it, and cannot double count, because the entry
		// exists and a goal counts each transaction once.
		if plan.GoalId > 0 && g.Goals != nil {
			if err := g.Goals.AddInstallmentContribution(ctx, plan.Uid, plan.GoalId, txId, entry.Amount); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("plan %d installment %d/%d: goal %d contribution: %v", plan.PlanId, n, plan.Count, plan.GoalId, err))
			}
		}
	}

	return res, nil
}
