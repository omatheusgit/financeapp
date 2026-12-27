package achievements

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Plans reads the installment plans through the installments module.
type Plans interface {
	ListActivePlans(ctx context.Context, uid int64) ([]*installments.Plan, error)
	PostedEntries(ctx context.Context, uid int64, planId int64) ([]*installments.Entry, error)
}

// Goals reads the goals through the goals module.
type Goals interface {
	ListGoals(ctx context.Context, uid int64, now time.Time) ([]goals.GoalWithProgress, error)
	ListContributions(ctx context.Context, uid int64, goalId int64) ([]goals.ContributionView, error)
}

// Cards reads card statements through the cards module.
type Cards interface {
	StatementHolding(ctx context.Context, uid, accountId int64, at, now time.Time) (*cards.StatementView, error)
}

// Ledger reads the base ledger.
type Ledger interface {
	// Transactions returns the ids that still exist, among those given.
	Transactions(ctx context.Context, uid int64, ids []int64) ([]*models.Transaction, error)
	Account(ctx context.Context, uid, accountId int64) (*models.Account, error)
	DefaultCurrency(ctx context.Context, uid int64) (string, error)
}

// Service gathers the rule inputs.
type Service struct {
	Plans  Plans
	Goals  Goals
	Cards  Cards
	Ledger Ledger
	// History is optional; nil means no streaks and no reserve.
	History *History
	// Seen is optional; nil means nothing is flagged as unseen.
	Seen SeenStore
}

// List returns the achievements of the user at now (in the client's time zone).
func (s *Service) List(ctx context.Context, uid int64, now time.Time) (*Result, error) {
	in := Input{Now: now}

	plans, err := s.Plans.ListActivePlans(ctx, uid)
	if err != nil {
		return nil, err
	}

	var currency string
	if len(plans) > 0 {
		if currency, err = s.Ledger.DefaultCurrency(ctx, uid); err != nil {
			return nil, err
		}
	}

	for _, plan := range plans {
		fact, err := s.planFact(ctx, uid, plan, currency, now)
		if err != nil {
			return nil, err
		}
		in.Plans = append(in.Plans, fact)
	}

	list, err := s.Goals.ListGoals(ctx, uid, now)
	if err != nil {
		return nil, err
	}

	for _, goal := range list {
		// Reached is what the goals module says (after taxes, no shortfall). A goal that shows
		// its box enters when concluded, which dates it.
		if !goal.Progress.Reached || goal.Progress.Source == goals.SourceJar {
			continue
		}

		fact := GoalFact{GoalId: goal.GoalId, Name: goal.Name, TargetAmount: goal.TargetAmount,
			InitialAmount: goal.InitialAmount, Saved: goal.Progress.Saved}

		// Only reached goals need the history, to date them.
		if goal.InitialAmount < goal.TargetAmount {
			contributions, err := s.Goals.ListContributions(ctx, uid, goal.GoalId)
			if err != nil {
				return nil, err
			}
			for _, c := range contributions {
				fact.Contributions = append(fact.Contributions, ContributionFact{Id: c.ContributionId, Amount: c.Amount, CreatedUnixTime: c.CreatedUnixTime})
			}
		}

		in.Goals = append(in.Goals, fact)
	}

	result := Compute(in)

	if s.History != nil {
		if err := s.History.apply(ctx, uid, now, &result); err != nil {
			return nil, err
		}
	}

	if s.Seen != nil {
		if err := s.flagUnseen(ctx, uid, now, &result); err != nil {
			return nil, err
		}
	}

	return &result, nil
}

func (s *Service) planFact(ctx context.Context, uid int64, plan *installments.Plan, currency string, now time.Time) (PlanFact, error) {
	fact := PlanFact{PlanId: plan.PlanId, Name: plan.Description, Count: plan.Count, AlreadyPaid: plan.AlreadyPaid, TotalAmount: plan.TotalAmount}

	entries, err := s.Plans.PostedEntries(ctx, uid, plan.PlanId)
	if err != nil {
		return fact, err
	}

	for _, e := range entries {
		fact.Posted = append(fact.Posted, PostedFact{Number: e.Number, Amount: e.Amount, TransactionId: e.TransactionId, DueUnixTime: e.DueUnixTime})
	}

	// The transactions only matter once every installment was posted.
	paid, last := paidInstallments(fact)
	if paid < plan.Count || last == nil {
		return fact, nil
	}

	ids := make([]int64, 0, len(fact.Posted))
	for _, p := range fact.Posted {
		ids = append(ids, p.TransactionId)
	}

	transactions, err := s.Ledger.Transactions(ctx, uid, ids)
	if err != nil {
		return fact, err
	}

	byId := make(map[int64]*models.Transaction, len(transactions))
	for _, t := range transactions {
		byId[t.TransactionId] = t
	}

	for _, id := range ids {
		if byId[id] == nil {
			fact.MissingTransaction = true
			return fact, nil
		}
	}

	// The transaction, not the plan, says where the last installment is: both can be edited later.
	transaction := byId[last.TransactionId]

	account, err := s.Ledger.Account(ctx, uid, transaction.AccountId)
	if err != nil {
		return fact, err
	}

	fact.OtherCurrency = account.Currency != currency

	if account.Category != models.ACCOUNT_CATEGORY_CREDIT_CARD {
		return fact, nil
	}

	fact.Card = &CardFact{}
	at := time.Unix(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime), 0).In(now.Location())

	statement, err := s.Cards.StatementHolding(ctx, uid, account.AccountId, at, now)
	if err != nil || statement == nil {
		return fact, err
	}

	fact.Card = &CardFact{Configured: true, Paid: statement.Status == cards.StatusPaid, PaidAmount: statement.PaidAmount,
		PaidUnixTime: statement.PaidUnixTime, Amount: statement.Amount, DeclaredTotal: statement.DeclaredTotal}

	return fact, nil
}
