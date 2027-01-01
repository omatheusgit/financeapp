package installments

import (
	"context"
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// LedgerCreator creates installment expenses through the base transaction service,
// so balances are updated exactly like a manual entry.
type LedgerCreator struct{}

// Share is the part of one installment that someone else pays back.
type Share struct {
	TagId  int64 // marks that part
	Amount int64 // 0 when nobody pays it back
	// Record stores the split when the installment is posted as two entries, inside their database
	// transaction: the one the plan links (the owner's part) and the tagged one.
	Record func(sess datastore.DatabaseSession, ownId int64, partId int64) error
}

// PlanShare returns the share of an installment. The loans module sets it, so a purchase someone
// else is paying back is split in every installment. An error fails the installment, which the next
// run retries, rather than posting it unsplit.
var PlanShare func(ctx context.Context, plan *Plan, number int, amount int64) (Share, error)

// PlanOthers returns the part of an installment not generated yet that someone else pays back. It
// only reads; the loans module sets it.
var PlanOthers func(ctx context.Context, plan *Plan, number int, amount int64) (int64, error)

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

	var share Share

	if PlanShare != nil {
		var err error
		if share, err = PlanShare(c, plan, number, amount); err != nil {
			return 0, err
		}
	}

	if share.Amount > 0 && share.Amount < amount {
		// two entries of the same day and account: the owner's part, which the plan links, and the
		// tagged part
		part := *tx
		part.Amount = share.Amount
		tx.Amount = amount - share.Amount

		err := services.Transactions.BatchCreateTransactionsWithHook(c, plan.Uid, []*models.Transaction{tx, &part},
			map[int][]int64{1: {share.TagId}}, nil, func(sess datastore.DatabaseSession) error {
				return share.Record(sess, tx.TransactionId, part.TransactionId)
			})
		if err != nil {
			return 0, err
		}

		return tx.TransactionId, nil
	}

	var tagIds []int64
	if share.Amount > 0 {
		tagIds = []int64{share.TagId}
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
	// an installment split with someone else links only the owner's part, and a contribution cannot
	// be larger than its transaction
	tx, err := services.Transactions.GetTransactionByTransactionId(coreContext(ctx), uid, transactionId)
	if err != nil {
		return err
	}
	amount = min(amount, tx.Amount)

	_, err = goals.Default.AddContribution(ctx, uid, goalId, transactionId, amount, 0)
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
