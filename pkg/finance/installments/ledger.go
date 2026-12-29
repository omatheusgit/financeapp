package installments

import (
	"context"
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// LedgerCreator creates installment expenses through the base transaction service,
// so balances are updated exactly like a manual entry.
type LedgerCreator struct{}

// PlanTags returns the tags the entries of a plan are created with. The loans module sets it, so a
// purchase someone else is paying back stays marked in every installment. An error fails the
// installment, which the next run retries, rather than posting it unmarked.
var PlanTags func(ctx context.Context, uid int64, planId int64) ([]int64, error)

// CreateInstallmentExpense implements TransactionCreator.
func (LedgerCreator) CreateInstallmentExpense(ctx context.Context, plan *Plan, number int, amount int64, due time.Time) (int64, error) {
	c := coreContext(ctx)

	tx := &models.Transaction{
		Uid:               plan.Uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        plan.CategoryId,
		AccountId:         plan.AccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(due.Unix()),
		TimezoneUtcOffset: plan.TimezoneUtcOffset,
		Amount:            amount,
		Comment:           fmt.Sprintf("%s %d/%d", plan.Description, number, plan.Count),
		CreatedIp:         c.ClientIP(),
		ScheduledCreated:  true,
	}

	var tagIds []int64

	if PlanTags != nil {
		ids, err := PlanTags(c, plan.Uid, plan.PlanId)
		if err != nil {
			return 0, err
		}

		tagIds = ids
	}

	if err := services.Transactions.CreateTransaction(c, tx, tagIds, nil); err != nil {
		return 0, err
	}

	return tx.TransactionId, nil
}

// GoalContributor adds installment amounts to goals through the goals module.
type GoalContributor struct{}

// AddInstallmentContribution implements GoalLinker. The contribution links the installment's
// transaction, so it is unique per transaction.
func (GoalContributor) AddInstallmentContribution(ctx context.Context, uid int64, goalId int64, transactionId int64, amount int64) error {
	_, err := goals.Default.AddContribution(ctx, uid, goalId, transactionId, amount, 0)
	return err
}

// GoalChecker checks that a goal can receive installment contributions.
type GoalChecker interface {
	CheckGoal(ctx context.Context, uid int64, goalId int64) error
}

// GoalLookup checks goals through the goals module.
type GoalLookup struct{}

// CheckGoal implements GoalChecker: the goal must exist, belong to the user and not be archived.
func (GoalLookup) CheckGoal(ctx context.Context, uid int64, goalId int64) error {
	goal, err := goals.Default.GetGoal(ctx, uid, goalId, time.Now())
	if err != nil {
		return err
	}
	if goal.Status == goals.StatusArchived {
		return goals.ErrGoalArchived
	}

	return nil
}

// Default wires the generator to the base database and ledger.
var Default = &Generator{Store: XormStore{}, Creator: LedgerCreator{}, Goals: GoalContributor{}}
