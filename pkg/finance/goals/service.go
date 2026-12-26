package goals

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Store persists goals and contributions. Every method is scoped to one user (uid).
// Get methods return (nil, nil) when the row does not exist, is deleted or belongs to another user.
type Store interface {
	ListGoals(ctx context.Context, uid int64) ([]*Goal, error)
	GetGoal(ctx context.Context, uid int64, goalId int64) (*Goal, error)
	AddGoal(ctx context.Context, goal *Goal) error
	UpdateGoal(ctx context.Context, goal *Goal) error
	// DeleteGoal soft-deletes the goal and removes its contributions, so their transactions
	// can count toward another goal.
	DeleteGoal(ctx context.Context, uid int64, goalId int64, now int64) error

	ContributionSums(ctx context.Context, uid int64) (map[int64]int64, error)
	// LastContributionTimes returns, per goal id, the latest created_unix_time of its contributions.
	// Goals without contributions are absent.
	LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error)
	ListContributions(ctx context.Context, uid int64, goalId int64) ([]*Contribution, error)
	GetContribution(ctx context.Context, uid int64, contributionId int64) (*Contribution, error)
	// AddContribution returns ErrTransactionAlreadyInGoal when the transaction already counts toward a goal.
	AddContribution(ctx context.Context, c *Contribution) error
	DeleteContribution(ctx context.Context, uid int64, contributionId int64) error
}

// Ledger reads the base ledger. It returns errs.ErrTransactionNotFound or errs.ErrAccountNotFound
// for rows that do not exist or belong to another user.
type Ledger interface {
	GetTransaction(ctx context.Context, uid int64, transactionId int64) (*models.Transaction, error)
	GetTransactions(ctx context.Context, uid int64, transactionIds []int64) ([]*models.Transaction, error)
	CheckAccount(ctx context.Context, uid int64, accountId int64) error
}

// Service holds the goal rules on top of a Store and a Ledger.
type Service struct {
	Store  Store
	Ledger Ledger
}

// GoalInput is the editable part of a goal. Amounts are in centavos.
type GoalInput struct {
	Name           string
	Icon           int64
	Color          string
	TargetAmount   int64
	InitialAmount  int64
	TargetUnixTime int64
	AccountId      int64
	Status         string
	DisplayOrder   int
}

// GoalWithProgress is a goal with its computed progress.
type GoalWithProgress struct {
	*Goal
	Progress Progress `json:"progress"`
}

// ContributionView is a contribution with the transaction it links.
type ContributionView struct {
	*Contribution
	TransactionTime   int64  `json:"transactionTime"`
	TransactionType   int    `json:"transactionType"`
	TransactionAmount int64  `json:"transactionAmount"`
	Comment           string `json:"comment"`
	TransactionFound  bool   `json:"transactionFound"`
}

// sortTime is the transaction time, or the creation time for an account-only contribution.
func (v ContributionView) sortTime() int64 {
	if v.TransactionFound {
		return v.TransactionTime
	}

	return v.CreatedUnixTime
}

// ListGoals returns the user's goals with progress, sorted by display order.
func (s *Service) ListGoals(ctx context.Context, uid int64, now time.Time) ([]GoalWithProgress, error) {
	goals, err := s.Store.ListGoals(ctx, uid)
	if err != nil {
		return nil, err
	}

	sums, err := s.Store.ContributionSums(ctx, uid)
	if err != nil {
		return nil, err
	}

	sort.SliceStable(goals, func(i, j int) bool {
		if goals[i].DisplayOrder != goals[j].DisplayOrder {
			return goals[i].DisplayOrder < goals[j].DisplayOrder
		}
		return goals[i].GoalId < goals[j].GoalId
	})

	result := make([]GoalWithProgress, 0, len(goals))
	for _, g := range goals {
		result = append(result, GoalWithProgress{Goal: g, Progress: ComputeProgress(g, sums[g.GoalId], now)})
	}

	return result, nil
}

// LastContributionTimes returns, per goal id, when the latest contribution was recorded (unix seconds).
func (s *Service) LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error) {
	return s.Store.LastContributionTimes(ctx, uid)
}

// GetGoal returns one of the user's goals with progress.
func (s *Service) GetGoal(ctx context.Context, uid int64, goalId int64, now time.Time) (*GoalWithProgress, error) {
	goal, err := s.ownedGoal(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}

	sums, err := s.Store.ContributionSums(ctx, uid)
	if err != nil {
		return nil, err
	}

	return &GoalWithProgress{Goal: goal, Progress: ComputeProgress(goal, sums[goal.GoalId], now)}, nil
}

// AddGoal creates a goal. A zero display order puts it after the existing goals.
func (s *Service) AddGoal(ctx context.Context, uid int64, in GoalInput) (*Goal, error) {
	goal := &Goal{Uid: uid}
	in.apply(goal)
	if goal.Status == "" {
		goal.Status = StatusActive
	}

	if err := s.validate(ctx, goal); err != nil {
		return nil, err
	}

	if goal.DisplayOrder == 0 {
		existing, err := s.Store.ListGoals(ctx, uid)
		if err != nil {
			return nil, err
		}
		for _, g := range existing {
			if g.DisplayOrder >= goal.DisplayOrder {
				goal.DisplayOrder = g.DisplayOrder + 1
			}
		}
		if goal.DisplayOrder == 0 {
			goal.DisplayOrder = 1
		}
	}

	if err := s.Store.AddGoal(ctx, goal); err != nil {
		return nil, err
	}

	return goal, nil
}

// UpdateGoal replaces the editable fields of one of the user's goals.
func (s *Service) UpdateGoal(ctx context.Context, uid int64, goalId int64, in GoalInput) (*Goal, error) {
	goal, err := s.ownedGoal(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}

	in.apply(goal)
	if err := s.validate(ctx, goal); err != nil {
		return nil, err
	}

	if err := s.Store.UpdateGoal(ctx, goal); err != nil {
		return nil, err
	}

	return goal, nil
}

// DeleteGoal soft-deletes one of the user's goals.
func (s *Service) DeleteGoal(ctx context.Context, uid int64, goalId int64, now time.Time) error {
	if _, err := s.ownedGoal(ctx, uid, goalId); err != nil {
		return err
	}

	return s.Store.DeleteGoal(ctx, uid, goalId, now.Unix())
}

// AddContribution adds money to one of the user's goals (negative amount withdraws).
// With transactionId > 0 it links that transaction; accountId is optional then.
// With transactionId == 0 it is an account-only contribution and accountId is required.
func (s *Service) AddContribution(ctx context.Context, uid int64, goalId int64, transactionId int64, amount int64, accountId int64) (*Contribution, error) {
	goal, err := s.ownedGoal(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}
	if goal.Status == StatusArchived {
		return nil, ErrGoalArchived
	}

	if transactionId < 0 || accountId < 0 {
		return nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	if accountId > 0 {
		if err := s.Ledger.CheckAccount(ctx, uid, accountId); err != nil {
			return nil, err
		}
	}

	if transactionId == 0 {
		if accountId <= 0 {
			return nil, ErrContributionAccountRequired
		}
		if amount == 0 || amount > MaxAmount || amount < -MaxAmount {
			return nil, ErrContributionAmountInvalid
		}

		c := &Contribution{Uid: uid, GoalId: goal.GoalId, AccountId: accountId, Amount: amount}
		if err := s.Store.AddContribution(ctx, c); err != nil {
			return nil, err
		}

		return c, nil
	}

	tx, err := s.Ledger.GetTransaction(ctx, uid, transactionId)
	if err != nil {
		return nil, err
	}
	if tx == nil || tx.Uid != uid {
		return nil, errs.ErrTransactionNotFound
	}
	if tx.Type == models.TRANSACTION_DB_TYPE_MODIFY_BALANCE {
		return nil, ErrTransactionTypeNotAllowed
	}

	// A transfer is stored as two rows (TRANSFER_OUT and TRANSFER_IN, linked by RelatedId).
	// Always link the TRANSFER_OUT row, so one transfer can count for one goal only.
	if tx.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN {
		if tx.RelatedId <= 0 {
			return nil, errs.ErrTransactionNotFound
		}

		out, err := s.Ledger.GetTransaction(ctx, uid, tx.RelatedId)
		if err != nil {
			return nil, err
		}
		if out == nil || out.Uid != uid || out.Type != models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
			return nil, errs.ErrTransactionNotFound
		}

		tx = out
	}

	if err := ValidateContributionAmount(amount, tx.Amount); err != nil {
		return nil, err
	}

	c := &Contribution{Uid: uid, GoalId: goal.GoalId, TransactionId: tx.TransactionId, AccountId: accountId, Amount: amount}
	if err := s.Store.AddContribution(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

// ValidateContributionAmount checks that a contribution is not zero and not larger than its transaction.
func ValidateContributionAmount(amount int64, transactionAmount int64) error {
	if amount == 0 || amount > MaxAmount || amount < -MaxAmount {
		return ErrContributionAmountInvalid
	}

	abs := amount
	if abs < 0 {
		abs = -abs
	}
	// Refunds are negative amounts in the base, so only the size of the transaction counts.
	if transactionAmount < 0 {
		transactionAmount = -transactionAmount
	}
	if abs > transactionAmount {
		return ErrContributionAmountInvalid
	}

	return nil
}

// ListContributions returns the contributions of one of the user's goals, newest transaction first.
func (s *Service) ListContributions(ctx context.Context, uid int64, goalId int64) ([]ContributionView, error) {
	if _, err := s.ownedGoal(ctx, uid, goalId); err != nil {
		return nil, err
	}

	contributions, err := s.Store.ListContributions(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}

	result := make([]ContributionView, 0, len(contributions))
	if len(contributions) == 0 {
		return result, nil
	}

	ids := make([]int64, 0, len(contributions))
	for _, c := range contributions {
		if c.TransactionId > 0 {
			ids = append(ids, c.TransactionId)
		}
	}

	txs, err := s.Ledger.GetTransactions(ctx, uid, ids)
	if err != nil {
		return nil, err
	}

	byId := make(map[int64]*models.Transaction, len(txs))
	for _, tx := range txs {
		byId[tx.TransactionId] = tx
	}

	for _, c := range contributions {
		view := ContributionView{Contribution: c}
		if tx, ok := byId[c.TransactionId]; ok {
			view.TransactionFound = true
			view.TransactionTime = utils.GetUnixTimeFromTransactionTime(tx.TransactionTime)
			view.TransactionType = int(tx.Type)
			view.TransactionAmount = tx.Amount
			view.Comment = tx.Comment
		}
		result = append(result, view)
	}

	sort.SliceStable(result, func(i, j int) bool {
		ti, tj := result[i].sortTime(), result[j].sortTime()
		return ti > tj
	})

	return result, nil
}

// RemoveContribution deletes one of the user's contributions. The transaction itself is kept.
func (s *Service) RemoveContribution(ctx context.Context, uid int64, contributionId int64) error {
	c, err := s.Store.GetContribution(ctx, uid, contributionId)
	if err != nil {
		return err
	}
	if c == nil || c.Uid != uid {
		return ErrContributionNotFound
	}

	return s.Store.DeleteContribution(ctx, uid, contributionId)
}

func (s *Service) ownedGoal(ctx context.Context, uid int64, goalId int64) (*Goal, error) {
	if goalId <= 0 {
		return nil, ErrGoalNotFound
	}

	goal, err := s.Store.GetGoal(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}
	if goal == nil || goal.Uid != uid || goal.Deleted {
		return nil, ErrGoalNotFound
	}

	return goal, nil
}

func (s *Service) validate(ctx context.Context, goal *Goal) error {
	if err := goal.Validate(); err != nil {
		return errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if goal.AccountId > 0 {
		if err := s.Ledger.CheckAccount(ctx, goal.Uid, goal.AccountId); err != nil {
			return err
		}
	}

	return nil
}

func (in GoalInput) apply(goal *Goal) {
	goal.Name = strings.TrimSpace(in.Name)
	goal.Icon = in.Icon
	goal.Color = strings.ToLower(in.Color)
	goal.TargetAmount = in.TargetAmount
	goal.InitialAmount = in.InitialAmount
	goal.TargetUnixTime = in.TargetUnixTime
	goal.AccountId = in.AccountId
	goal.Status = in.Status
	goal.DisplayOrder = in.DisplayOrder
}
