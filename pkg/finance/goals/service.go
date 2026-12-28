package goals

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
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

	ListAllContributions(ctx context.Context, uid int64) ([]*Contribution, error)
	// AddGoalKeyed and AddContributionKeyed insert the row and remember the idempotency key in
	// one database transaction. When the key is already stored they insert nothing and return
	// the stored row id with replayed=true.
	AddGoalKeyed(ctx context.Context, goal *Goal, key string) (id int64, replayed bool, err error)
	AddContributionKeyed(ctx context.Context, c *Contribution, scope, key string) (id int64, replayed bool, err error)
	Replayed(ctx context.Context, uid int64, scope, key string) (int64, bool, error)
	// LastContributionTimes returns, per goal id, the latest created_unix_time of its contributions.
	// Goals without contributions are absent.
	LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error)
	ListContributions(ctx context.Context, uid int64, goalId int64) ([]*Contribution, error)
	GetContribution(ctx context.Context, uid int64, contributionId int64) (*Contribution, error)
	// AddContribution returns ErrTransactionAlreadyInGoal when the transaction already counts toward a goal.
	AddContribution(ctx context.Context, c *Contribution) error
	DeleteContribution(ctx context.Context, uid int64, contributionId int64) error
	// MoveContributions says the money of these contributions now sits in accountId.
	MoveContributions(ctx context.Context, uid int64, contributionIds []int64, accountId int64) error
}

// Ledger reads the base ledger. It returns errs.ErrTransactionNotFound or errs.ErrAccountNotFound
// for rows that do not exist or belong to another user.
type Ledger interface {
	GetTransaction(ctx context.Context, uid int64, transactionId int64) (*models.Transaction, error)
	GetTransactions(ctx context.Context, uid int64, transactionIds []int64) ([]*models.Transaction, error)
	CheckAccount(ctx context.Context, uid int64, accountId int64) error
	ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error)
	DefaultCurrency(ctx context.Context, uid int64) (string, error)
}

// Service holds the goal rules on top of a Store and a Ledger.
type Service struct {
	Store  Store
	Ledger Ledger
	// Jars is optional; nil means no savings boxes.
	Jars Jars
	// Writer, Boxes and Accounts are only needed to move money and to create a box with a goal.
	Writer   savings.Writer
	Boxes    BoxWriter
	Accounts AccountWriter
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
	// WholeJar is nil to keep what the goal has (false when the place changes).
	WholeJar *bool
	// JarOwnerAmount is what stays with the goal that owned the box this goal joins.
	JarOwnerAmount *int64
	// AchievedAmount is the value frozen when a goal that owns a box is concluded; nil means
	// the box value after taxes.
	AchievedAmount *int64
}

// GoalWithProgress is a goal with its computed progress.
type GoalWithProgress struct {
	*Goal
	Progress Progress `json:"progress"`
	// PlaceKind is PlacePending, PlaceAccount or PlaceJar.
	PlaceKind string `json:"placeKind"`
	Currency  string `json:"currency"`
	// SharedWith lists the other active goals with money in the goal's place.
	SharedWith []GoalRef `json:"sharedWith"`
	// Places is what the goal noted in each account.
	Places []PlaceAmount `json:"places"`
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
	st, err := s.load(ctx, uid)
	if err != nil {
		return nil, err
	}

	return s.views(ctx, uid, st, now)
}

// LastContributionTimes returns, per goal id, when the latest contribution was recorded (unix seconds).
func (s *Service) LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error) {
	return s.Store.LastContributionTimes(ctx, uid)
}

// GetGoal returns one of the user's goals with progress.
func (s *Service) GetGoal(ctx context.Context, uid int64, goalId int64, now time.Time) (*GoalWithProgress, error) {
	if _, err := s.ownedGoal(ctx, uid, goalId); err != nil {
		return nil, err
	}

	list, err := s.ListGoals(ctx, uid, now)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].GoalId == goalId {
			return &list[i], nil
		}
	}

	return nil, ErrGoalNotFound
}

// AddGoal creates a goal. A zero display order puts it after the existing goals.
func (s *Service) AddGoal(ctx context.Context, uid int64, in GoalInput) (*Goal, error) {
	now := time.Now()
	goal := &Goal{Uid: uid}
	in.apply(goal)
	if goal.Status == "" {
		goal.Status = StatusActive
	}

	if err := goal.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	st, err := s.load(ctx, uid, goal.AccountId)
	if err != nil {
		return nil, err
	}

	var share *jarShare
	if goal.AccountId > 0 {
		if _, err := st.checkPlace(goal.AccountId); err != nil {
			return nil, err
		}
		if share, err = s.planShare(ctx, uid, st, goal.AccountId, 0, goal.InitialAmount, in.JarOwnerAmount, now); err != nil {
			return nil, err
		}
	}
	if in.WholeJar != nil && *in.WholeJar {
		if err := s.link(ctx, uid, st, goal, now); err != nil {
			return nil, err
		}
	}

	setDisplayOrder(goal, st.goals)

	if err := s.Store.AddGoal(ctx, goal); err != nil {
		return nil, err
	}

	if err := s.applyShare(ctx, uid, share); err != nil {
		return nil, err
	}

	return goal, nil
}

// link makes the goal own the whole box it is in.
func (s *Service) link(ctx context.Context, uid int64, st *state, goal *Goal, now time.Time) error {
	if !st.jars[goal.AccountId] {
		return ErrJarRequired
	}
	for _, other := range st.goals {
		if other.GoalId != goal.GoalId && st.uses(other, goal.AccountId) {
			return ErrJarShared
		}
	}

	v, err := s.Jars.JarValue(ctx, uid, goal.AccountId, now)
	if err != nil {
		return err
	}
	goal.WholeJar, goal.LinkedAmount, goal.LinkedUnixTime = true, v.Value, now.Unix()

	return nil
}

func setDisplayOrder(goal *Goal, existing []*Goal) {
	if goal.DisplayOrder != 0 {
		return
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

// UpdateGoal replaces the editable fields of one of the user's goals.
func (s *Service) UpdateGoal(ctx context.Context, uid int64, goalId int64, in GoalInput) (*Goal, error) {
	now := time.Now()
	if _, err := s.ownedGoal(ctx, uid, goalId); err != nil {
		return nil, err
	}

	st, err := s.load(ctx, uid, in.AccountId)
	if err != nil {
		return nil, err
	}
	var old *Goal
	for _, g := range st.goals {
		if g.GoalId == goalId {
			old = g
		}
	}
	if old == nil {
		return nil, ErrGoalNotFound
	}

	copied := *old
	goal := &copied
	in.apply(goal)
	if err := goal.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	moved := goal.AccountId != old.AccountId
	if moved {
		goal.WholeJar = false
	}
	if in.WholeJar != nil && !*in.WholeJar {
		goal.WholeJar = false
	}
	linking := in.WholeJar != nil && *in.WholeJar && !goal.WholeJar

	var share *jarShare
	if goal.AccountId > 0 && (moved || (goal.Status == StatusActive && old.Status != StatusActive)) {
		// A deleted account that the goal already had stays as it was.
		account, err := st.checkPlace(goal.AccountId)
		if err != nil && moved {
			return nil, err
		}
		if moved {
			if err := s.checkCurrency(ctx, uid, st, old, old.AccountId, account); err != nil {
				return nil, err
			}
		}
		if goal.Status == StatusActive {
			if share, err = s.planShare(ctx, uid, st, goal.AccountId, goalId, st.buckets(goal, 0)[goal.AccountId], in.JarOwnerAmount, now); err != nil {
				return nil, err
			}
		}
	}
	if linking {
		if err := s.link(ctx, uid, st, goal, now); err != nil {
			return nil, err
		}
	}

	// Concluding a goal freezes what was achieved and releases the box.
	var frozen int64
	if goal.Status == StatusDone && old.Status != StatusDone && st.owns(old) {
		achieved := in.AchievedAmount
		if achieved == nil {
			v, err := s.Jars.JarValue(ctx, uid, old.AccountId, now)
			if err != nil {
				return nil, err
			}
			achieved = &v.Net
		}
		if *achieved < 0 || *achieved > MaxAmount {
			return nil, ErrContributionAmountInvalid
		}
		frozen = *achieved - st.noted(goal)
		goal.WholeJar = false
	}

	if err := s.Store.UpdateGoal(ctx, goal); err != nil {
		return nil, err
	}
	if frozen != 0 {
		if err := s.Store.AddContribution(ctx, &Contribution{Uid: uid, GoalId: goalId, Amount: frozen}); err != nil {
			return nil, err
		}
	}
	if err := s.applyShare(ctx, uid, share); err != nil {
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
	c, _, err := s.Deposit(ctx, uid, DepositInput{GoalId: goalId, TransactionId: transactionId, Amount: amount, AccountId: accountId})
	return c, err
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
