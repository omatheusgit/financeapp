package bills

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Expense is the entry that paying a bill adds to the ledger.
type Expense struct {
	Uid               int64
	AccountId         int64
	CategoryId        int64
	Amount            int64
	UnixTime          int64
	TimezoneUtcOffset int16
	Comment           string
}

// Expenses creates and deletes payment entries through the base transaction service.
type Expenses interface {
	CreateExpense(ctx context.Context, e Expense) (int64, error)
	DeleteExpense(ctx context.Context, uid, transactionId int64) error
	ExpenseExists(ctx context.Context, uid, transactionId int64) (bool, error)
}

// PayInput pays an occurrence and records the expense.
type PayInput struct {
	Amount     int64
	UnixTime   int64
	AccountId  int64
	CategoryId int64
}

// Pay marks an unpaid occurrence as paid and creates the expense that takes the money from the
// account. The occurrence is claimed first, so a repeated request cannot create two expenses.
func (s *Service) Pay(ctx context.Context, uid, occurrenceId int64, in PayInput, now time.Time, loc *time.Location) (*OccurrenceView, *errs.Error) {
	if in.Amount <= 0 || in.UnixTime <= 0 || in.AccountId <= 0 || in.CategoryId <= 0 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("amount, date, account and category are required"))
	}

	occ, bill, e := s.occurrenceWithBill(ctx, uid, occurrenceId)
	if e != nil {
		return nil, e
	}

	if e := s.References.CheckAccount(ctx, uid, in.AccountId); e != nil {
		return nil, e
	}
	if e := s.References.CheckCategory(ctx, uid, in.CategoryId); e != nil {
		return nil, e
	}

	claimed, err := s.Store.ClaimPayment(ctx, uid, occurrenceId)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	if !claimed {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("this bill is already paid"))
	}

	release := func() {
		occ.Paid, occ.PaidAmount, occ.PaidUnixTime, occ.TransactionId = false, 0, 0, 0
		_ = s.Store.UpdateOccurrence(ctx, occ)
	}

	_, offset := time.Unix(in.UnixTime, 0).In(loc).Zone()
	transactionId, err := s.Expenses.CreateExpense(ctx, Expense{
		Uid:               uid,
		AccountId:         in.AccountId,
		CategoryId:        in.CategoryId,
		Amount:            in.Amount,
		UnixTime:          in.UnixTime,
		TimezoneUtcOffset: int16(offset / 60),
		Comment:           bill.Name,
	})
	if err != nil {
		release()
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}
		return nil, errs.ErrOperationFailed
	}

	occ.Paid, occ.PaidAmount, occ.PaidUnixTime, occ.TransactionId = true, in.Amount, in.UnixTime, transactionId
	if err := s.Store.UpdateOccurrence(ctx, occ); err != nil {
		_ = s.Expenses.DeleteExpense(ctx, uid, transactionId)
		release()
		return nil, errs.ErrOperationFailed
	}

	return view(bill, occ, now, loc), nil
}

// BaseExpenses creates and deletes expenses through the base transaction service, so balances
// change exactly like a manual entry.
type BaseExpenses struct{}

// CreateExpense implements Expenses.
func (BaseExpenses) CreateExpense(ctx context.Context, p Expense) (int64, error) {
	c := coreContext(ctx)

	category, err := services.TransactionCategories.GetCategoryByCategoryId(c, p.Uid, p.CategoryId)
	if err != nil {
		return 0, err
	}
	if category.Type != models.CATEGORY_TYPE_EXPENSE {
		return 0, errs.ErrTransactionCategoryTypeInvalid
	}

	tx := &models.Transaction{
		Uid:               p.Uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        p.CategoryId,
		AccountId:         p.AccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(p.UnixTime),
		TimezoneUtcOffset: p.TimezoneUtcOffset,
		Amount:            p.Amount,
		Comment:           p.Comment,
		CreatedIp:         c.ClientIP(),
	}

	if err := services.Transactions.CreateTransaction(c, tx, nil, nil); err != nil {
		return 0, err
	}

	return tx.TransactionId, nil
}

// DeleteExpense implements Expenses.
func (BaseExpenses) DeleteExpense(ctx context.Context, uid, transactionId int64) error {
	return services.Transactions.DeleteTransaction(coreContext(ctx), uid, transactionId)
}

// ExpenseExists implements Expenses.
func (BaseExpenses) ExpenseExists(ctx context.Context, uid, transactionId int64) (bool, error) {
	_, err := services.Transactions.GetTransactionByTransactionId(coreContext(ctx), uid, transactionId)
	if errors.Is(err, errs.ErrTransactionNotFound) {
		return false, nil
	}

	return err == nil, err
}
