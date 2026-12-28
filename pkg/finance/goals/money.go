package goals

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// BoxWriter creates and removes savings boxes (savings.Service implements it).
type BoxWriter interface {
	SaveBox(ctx context.Context, uid int64, in savings.BoxInput, now time.Time) (*savings.BoxView, error)
	DeleteBox(ctx context.Context, uid, accountId int64, in savings.DeleteInput, now time.Time) (int64, error)
}

// NewAccount is the base account created for a new savings box.
type NewAccount struct {
	Name     string
	Currency string
	Icon     int64
	Color    string
}

// AccountWriter creates and removes base accounts.
type AccountWriter interface {
	CreateSavingsAccount(ctx context.Context, uid int64, a NewAccount, now time.Time) (int64, error)
	DeleteAccount(ctx context.Context, uid, accountId int64) error
}

// DepositInput is a contribution to a goal. Amounts are in centavos.
type DepositInput struct {
	GoalId        int64
	TransactionId int64
	AccountId     int64
	Amount        int64
	// FromAccountId moves the money from that account to AccountId with a new transfer; 0 means
	// the money is already there.
	FromAccountId int64
	CategoryId    int64 // of the transfer; 0 picks the default one
	// WholeJar makes a pending goal own the box chosen in its first deposit.
	WholeJar       bool
	JarOwnerAmount *int64
	Key            string // idempotency key of a deposit that moves money
	Now            time.Time
}

// Deposit adds a contribution. The first one of a pending goal with nothing saved also records
// where the money is. replayed is true when the key had already created the contribution.
func (s *Service) Deposit(ctx context.Context, uid int64, in DepositInput) (*Contribution, bool, error) {
	if in.Now.IsZero() {
		in.Now = time.Now()
	}

	goal, err := s.ownedGoal(ctx, uid, in.GoalId)
	if err != nil {
		return nil, false, err
	}
	if goal.Status == StatusArchived {
		return nil, false, ErrGoalArchived
	}
	if in.TransactionId < 0 || in.AccountId < 0 || in.FromAccountId < 0 {
		return nil, false, errs.ErrIncompleteOrIncorrectSubmission
	}
	if in.FromAccountId > 0 && (in.TransactionId != 0 || in.AccountId == 0 || in.Amount <= 0) {
		return nil, false, errs.ErrIncompleteOrIncorrectSubmission
	}

	if in.FromAccountId > 0 && in.Key != "" {
		if err := idempotency.ValidateKey(in.Key); err != nil {
			return nil, false, errs.NewIncompleteOrIncorrectSubmissionError(err)
		}
		if id, found, err := s.Store.Replayed(ctx, uid, idempotency.ScopeGoalContribution, in.Key); err != nil {
			return nil, false, err
		} else if found {
			c, err := s.Store.GetContribution(ctx, uid, id)
			if err == nil && c == nil {
				err = ErrContributionNotFound
			}
			return c, true, err
		}
	}

	if in.AccountId > 0 {
		if err := s.Ledger.CheckAccount(ctx, uid, in.AccountId); err != nil {
			return nil, false, err
		}
	}

	c := &Contribution{Uid: uid, GoalId: goal.GoalId, AccountId: in.AccountId, Amount: in.Amount}
	var tx *models.Transaction

	if in.TransactionId == 0 {
		if in.AccountId <= 0 {
			return nil, false, ErrContributionAccountRequired
		}
		if in.Amount == 0 || in.Amount > MaxAmount || in.Amount < -MaxAmount {
			return nil, false, ErrContributionAmountInvalid
		}
	} else {
		if tx, err = s.linkable(ctx, uid, in.TransactionId); err != nil {
			return nil, false, err
		}
		if err := ValidateContributionAmount(in.Amount, tx.Amount); err != nil {
			return nil, false, err
		}
		c.TransactionId = tx.TransactionId
	}

	st, err := s.load(ctx, uid, 1) // a deposit always looks at accounts
	if err != nil {
		return nil, false, err
	}

	// Where the money goes: the account given, or where the linked transaction put it.
	place := in.AccountId
	if tx != nil {
		st.txs[tx.TransactionId] = tx
		place = st.accountOf(c)
	}

	var share *jarShare
	var account *models.Account
	firstPlace := false
	if in.Amount > 0 && place > 0 {
		if account, err = st.checkPlace(place); err != nil {
			return nil, false, err
		}
		if err := s.checkCurrency(ctx, uid, st, goal, goal.AccountId, account); err != nil {
			return nil, false, err
		}

		joining := in.Amount
		if in.FromAccountId > 0 {
			joining = 0 // the transfer adds it to the box
		}
		if share, err = s.planShare(ctx, uid, st, place, goal.GoalId, joining, in.JarOwnerAmount, in.Now); err != nil {
			return nil, false, err
		}

		firstPlace = goal.AccountId == 0 && st.noted(goal) == 0
	}

	if firstPlace && in.WholeJar {
		// Checked before anything is written.
		probe := *goal
		probe.AccountId = place
		if err := s.link(ctx, uid, st, &probe, in.Now); err != nil {
			return nil, false, err
		}
	}

	var transferId int64
	if in.FromAccountId > 0 {
		if transferId, err = s.transfer(ctx, uid, st, in.FromAccountId, account, in.Amount, in.CategoryId,
			fmt.Sprintf("Depósito na meta %s", goal.Name), in.Now); err != nil {
			return nil, false, err
		}
		out, err := s.linkable(ctx, uid, transferId)
		if err != nil {
			_ = s.Writer.Delete(ctx, uid, transferId)
			return nil, false, err
		}
		c.TransactionId = out.TransactionId
	}

	undo := func() {
		if transferId != 0 {
			_ = s.Writer.Delete(ctx, uid, transferId)
		}
	}

	if in.FromAccountId > 0 && in.Key != "" {
		id, replayed, err := s.Store.AddContributionKeyed(ctx, c, idempotency.ScopeGoalContribution, in.Key)
		if err != nil {
			undo()
			return nil, false, err
		}
		if replayed {
			undo()
			stored, err := s.Store.GetContribution(ctx, uid, id)
			return stored, true, err
		}
	} else if err := s.Store.AddContribution(ctx, c); err != nil {
		undo()
		return nil, false, err
	}

	if err := s.applyShare(ctx, uid, share); err != nil {
		return nil, false, err
	}

	if firstPlace {
		goal.AccountId = place
		if in.WholeJar {
			v, err := s.Jars.JarValue(ctx, uid, place, in.Now)
			if err != nil {
				return nil, false, err
			}
			goal.WholeJar, goal.LinkedAmount, goal.LinkedUnixTime = true, v.Value, in.Now.Unix()
		}
		if err := s.Store.UpdateGoal(ctx, goal); err != nil {
			return nil, false, err
		}
	}

	return c, false, nil
}

// linkable returns the transaction a contribution points to.
func (s *Service) linkable(ctx context.Context, uid, transactionId int64) (*models.Transaction, error) {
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

		return out, nil
	}

	return tx, nil
}

// checkSource returns an error unless money can be moved from the account into "to".
func (st *state) checkSource(fromId int64, currency string, toId, amount int64) error {
	from := st.accounts[fromId]
	switch {
	case from == nil:
		return errAccountNotFound
	case fromId == toId:
		return errs.ErrTransactionSourceAndDestinationIdCannotBeEqual
	case from.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS:
		return errs.ErrCannotAddTransactionToParentAccount
	case from.Hidden:
		return errs.ErrCannotAddTransactionToHiddenAccount
	case from.Currency != currency:
		return ErrCurrencyMismatch
	}

	return savings.CheckFunds(from, amount)
}

// transfer records the money moving into "to" and returns the id of its row there.
func (s *Service) transfer(ctx context.Context, uid int64, st *state, fromId int64, to *models.Account, amount, categoryId int64, comment string, now time.Time) (int64, error) {
	if err := st.checkSource(fromId, to.Currency, to.AccountId, amount); err != nil {
		return 0, err
	}

	if categoryId == 0 {
		id, err := s.Writer.DefaultCategoryId(ctx, uid, savings.CheckDeposit)
		if err != nil {
			return 0, err
		}
		if id == 0 {
			return 0, errs.ErrTransactionCategoryNotFound
		}
		categoryId = id
	}

	_, offset := now.Zone()

	return s.Writer.Create(ctx, savings.NewTransaction{
		Uid: uid, Kind: savings.CheckDeposit, BoxAccountId: to.AccountId, OtherAccountId: fromId, CategoryId: categoryId,
		Amount: amount, UnixTime: now.Unix(), TimezoneUtcOffset: int16(offset / 60), Comment: comment,
	})
}

// JarInput is the savings box created together with a goal.
type JarInput struct {
	Name     string // empty uses the goal name
	Currency string // empty uses the user's default currency
	Box      savings.BoxInput
	// Box.InitialBalance is money already at the bank and not in the app. Money in another
	// account of the app is moved with FromAccountId and TransferAmount instead.
	FromAccountId  int64
	TransferAmount int64
	CategoryId     int64
}

// Created is what AddGoalWithJar made.
type Created struct {
	Goal      *Goal
	AccountId int64
	Replayed  bool
}

// AddGoalWithJar creates a savings account, its box and the goal that owns it. When a step
// fails, what the earlier steps made is removed, so nothing is left behind.
func (s *Service) AddGoalWithJar(ctx context.Context, uid int64, in GoalInput, jar JarInput, key string, now time.Time) (*Created, error) {
	goal := &Goal{Uid: uid}
	in.apply(goal)
	goal.Status, goal.AccountId = StatusActive, 0
	if err := goal.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	// The box holds the money: an amount written down would count it a second time.
	if goal.InitialAmount != 0 {
		return nil, ErrJarInitialAmount
	}
	if jar.TransferAmount < 0 || jar.TransferAmount > MaxAmount || (jar.TransferAmount > 0) != (jar.FromAccountId > 0) {
		return nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
		}
		if id, found, err := s.Store.Replayed(ctx, uid, idempotency.ScopeGoalWithJar, key); err != nil {
			return nil, err
		} else if found {
			return s.replayedGoal(ctx, uid, id)
		}
	}

	st, err := s.load(ctx, uid, jar.FromAccountId)
	if err != nil {
		return nil, err
	}

	currency := strings.TrimSpace(jar.Currency)
	if currency == "" {
		if currency, err = s.Ledger.DefaultCurrency(ctx, uid); err != nil {
			return nil, err
		}
	}
	if jar.FromAccountId > 0 {
		if err := st.checkSource(jar.FromAccountId, currency, 0, jar.TransferAmount); err != nil {
			return nil, err
		}
	}

	name := strings.TrimSpace(jar.Name)
	if name == "" {
		name = goal.Name
	}

	accountId, err := s.Accounts.CreateSavingsAccount(ctx, uid, NewAccount{Name: name, Currency: currency, Color: goal.Color}, now)
	if err != nil {
		return nil, err
	}

	var transferId int64
	boxSaved := false
	undo := func() {
		if transferId != 0 {
			_ = s.Writer.Delete(ctx, uid, transferId)
		}
		if boxSaved {
			_, _ = s.Boxes.DeleteBox(ctx, uid, accountId, savings.DeleteInput{}, now)
		}
		_ = s.Accounts.DeleteAccount(ctx, uid, accountId)
	}

	box := jar.Box
	box.AccountId, box.GoalId = accountId, 0
	box.ParentAccountId = jar.FromAccountId
	// The base refuses a transfer dated at or before the opening balance of an account.
	if jar.TransferAmount > 0 && box.InitialBalance > 0 && (box.InitialUnixTime == 0 || box.InitialUnixTime >= now.Unix()) {
		box.InitialUnixTime = now.Unix() - 1
	}
	view, err := s.Boxes.SaveBox(ctx, uid, box, now)
	if err != nil {
		undo()
		return nil, err
	}
	boxSaved = true
	value := view.Expected

	if jar.FromAccountId > 0 {
		to := &models.Account{AccountId: accountId, Currency: currency}
		if transferId, err = s.transfer(ctx, uid, st, jar.FromAccountId, to, jar.TransferAmount, jar.CategoryId,
			savings.CheckComment(savings.CheckDeposit, name), now); err != nil {
			undo()
			return nil, err
		}
		value += jar.TransferAmount
	}

	goal.AccountId, goal.WholeJar, goal.LinkedAmount, goal.LinkedUnixTime = accountId, true, value, now.Unix()
	setDisplayOrder(goal, st.goals)

	if key == "" {
		if err := s.Store.AddGoal(ctx, goal); err != nil {
			undo()
			return nil, err
		}
	} else {
		id, replayed, err := s.Store.AddGoalKeyed(ctx, goal, key)
		if err != nil {
			undo()
			return nil, err
		}
		if replayed {
			undo()
			return s.replayedGoal(ctx, uid, id)
		}
	}

	return &Created{Goal: goal, AccountId: accountId}, nil
}

func (s *Service) replayedGoal(ctx context.Context, uid, goalId int64) (*Created, error) {
	goal, err := s.ownedGoal(ctx, uid, goalId)
	if err != nil {
		return nil, err
	}

	return &Created{Goal: goal, AccountId: goal.AccountId, Replayed: true}, nil
}
