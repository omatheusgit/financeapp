package cards

import (
	"context"
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// A statement can be informed by its total only, without the purchases. The total is what the
// bank charges, so what the user details later comes out of it: the card holds one expense with
// the part not detailed (total minus purchases, never below zero), kept up to date by Reconcile.
// Being a normal expense, it is in the card balance, the statement, the money to spend and the
// month's spending, in its own category and out of the user's ones.

// DeclaredCategoryName is the category (and sub category) of the expense that is not detailed.
const DeclaredCategoryName = "Fatura sem detalhes"

// DeclaredCommentPrefix starts the comment of the expense that is not detailed (UI text, pt-BR).
const DeclaredCommentPrefix = DeclaredCategoryName + " "

// MaxDeclaredTotal matches the largest amount of a transaction.
const MaxDeclaredTotal = 99999999999

// DeclaredExpense is the expense to create for the part of a statement that is not detailed.
type DeclaredExpense struct {
	Uid               int64
	CardAccountId     int64
	Amount            int64
	UnixTime          int64
	TimezoneUtcOffset int16
	Comment           string
}

// DeclaredLedger reads and writes that expense through the base transaction service.
type DeclaredLedger interface {
	// Get returns the transaction of uid, or nil when it does not exist.
	Get(ctx context.Context, uid, transactionId int64) (*models.Transaction, error)
	Create(ctx context.Context, e DeclaredExpense) (int64, error)
	// Update saves the new amount and time of the transaction.
	Update(ctx context.Context, t *models.Transaction) error
	Delete(ctx context.Context, uid, transactionId int64) error
}

// declaredTime is when the expense is dated: inside the statement period, at the closing date
// when it already closed, today while it is open and at its start when it is still to open.
func declaredTime(p Period, now time.Time) time.Time {
	if now.After(p.End) {
		return p.Closing.Add(12 * time.Hour)
	}
	if now.Before(p.Start) {
		return p.Start.Add(12 * time.Hour)
	}

	return now
}

// storedLocation is the time zone the statement was saved in, from its closing date at 00:00.
// Changes made outside a request have no client time zone to use.
func storedLocation(closingUnixTime int64) *time.Location {
	const day = 24 * 60 * 60
	offset := -int(closingUnixTime % day)
	if offset < -day/2 {
		offset += day
	}

	return time.FixedZone("statement", offset)
}

// SetTotal informs the total of a statement; 0 removes it. A paid statement must be unmarked first.
func (s *Service) SetTotal(ctx context.Context, uid, accountId int64, year, month int, total int64, now time.Time, loc *time.Location) (*StatementView, *errs.Error) {
	if !validMonth(year, month) {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("reference month is invalid"))
	}
	if total < 0 || total > MaxDeclaredTotal {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("total is out of range"))
	}

	settings, e := s.configured(ctx, uid, accountId)
	if e != nil {
		return nil, e
	}

	s.declaredLock.Lock()
	defer s.declaredLock.Unlock()

	view, stored, period, err := s.statementView(ctx, uid, settings, year, month, now, loc)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	if stored != nil && stored.Status == StatusPaid {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("unmark the paid statement before changing its total"))
	}
	if stored == nil {
		if total == 0 {
			return view, nil
		}
		stored = &Statement{Uid: uid, AccountId: accountId, ReferenceYear: year, ReferenceMonth: month,
			ClosingUnixTime: period.Closing.Unix(), DueUnixTime: period.Due.Unix(), Status: period.StatusAt(now)}
		if err := s.Store.SaveStatement(ctx, stored); err != nil {
			return nil, errs.ErrOperationFailed
		}
	}

	previous := stored.DeclaredTotal
	stored.ClosingUnixTime = period.Closing.Unix()
	stored.DueUnixTime = period.Due.Unix()
	if err := s.Store.SaveStatement(ctx, stored); err != nil {
		return nil, errs.ErrOperationFailed
	}

	stored.DeclaredTotal = total
	if err := s.reconcile(ctx, stored, period, now, false); err != nil {
		stored.DeclaredTotal = previous
		_ = s.Store.SaveDeclared(ctx, stored)
		if apiErr, ok := err.(*errs.Error); ok {
			return nil, apiErr
		}
		return nil, errs.ErrOperationFailed
	}

	view, _, _, err = s.statementView(ctx, uid, settings, year, month, now, loc)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	return view, nil
}

// Reconcile updates the expense not detailed of every informed statement of the accounts, after
// their transactions changed.
func (s *Service) Reconcile(ctx context.Context, uid int64, accountIds []int64, now time.Time) error {
	s.declaredLock.Lock()
	defer s.declaredLock.Unlock()

	for _, accountId := range accountIds {
		statements, err := s.Store.ListDeclared(ctx, uid, accountId)
		if err != nil {
			return err
		}
		if len(statements) == 0 {
			continue
		}

		settings, err := s.Store.GetSettings(ctx, uid, accountId)
		if err != nil {
			return err
		}
		if settings == nil {
			continue
		}

		for _, st := range statements {
			loc := storedLocation(st.ClosingUnixTime)
			period := StatementPeriod(settings.ClosingDay, settings.DueDay, st.ReferenceYear, time.Month(st.ReferenceMonth), loc)
			if err := s.reconcile(ctx, st, period, now.In(loc), true); err != nil {
				return err
			}
		}
	}

	return nil
}

// reconcile makes the expense of st match its informed total and stores the result.
// With followUser, what the user did to that expense wins: a new amount changes the total and
// deleting it (or moving it to another account) removes the total.
func (s *Service) reconcile(ctx context.Context, st *Statement, period Period, now time.Time, followUser bool) error {
	var current *models.Transaction

	if st.DeclaredTransactionId > 0 {
		t, err := s.Declared.Get(ctx, st.Uid, st.DeclaredTransactionId)
		if err != nil {
			return err
		}
		if t != nil && t.AccountId == st.AccountId && t.Type == models.TRANSACTION_DB_TYPE_EXPENSE {
			current = t
		} else if followUser {
			st.DeclaredTotal, st.DeclaredAmount, st.DeclaredTransactionId = 0, 0, 0
			return s.Store.SaveDeclared(ctx, st)
		}
	}

	transactions, err := s.Ledger.Transactions(ctx, st.Uid, st.AccountId, period.Start, period.End)
	if err != nil {
		return err
	}

	detailed := make([]*models.Transaction, 0, len(transactions))
	inPeriod := false
	for _, t := range transactions {
		if current != nil && t.TransactionId == current.TransactionId {
			inPeriod = true
			continue
		}
		detailed = append(detailed, t)
	}
	sum := SumStatement(detailed)

	if followUser && current != nil && current.Amount != st.DeclaredAmount {
		st.DeclaredTotal = max(sum+current.Amount, 0)
	}

	want := int64(0)
	if st.DeclaredTotal > 0 {
		want = max(st.DeclaredTotal-sum, 0)
	}

	at := declaredTime(period, now)
	_, offset := at.Zone()

	switch {
	case want == 0:
		if current != nil {
			if err := s.Declared.Delete(ctx, st.Uid, current.TransactionId); err != nil {
				return err
			}
		}
		st.DeclaredTransactionId = 0
	case current == nil:
		id, err := s.Declared.Create(ctx, DeclaredExpense{Uid: st.Uid, CardAccountId: st.AccountId, Amount: want,
			UnixTime: at.Unix(), TimezoneUtcOffset: int16(offset / 60),
			Comment: DeclaredCommentPrefix + fmt.Sprintf("%02d/%d", st.ReferenceMonth, st.ReferenceYear)})
		if err != nil {
			return err
		}
		st.DeclaredTransactionId = id
	case current.Amount != want || !inPeriod:
		changed := *current
		changed.Amount = want
		if !inPeriod { // the closing day changed
			changed.TransactionTime = at.Unix() * 1000
			changed.TimezoneUtcOffset = int16(offset / 60)
		}
		if err := s.Declared.Update(ctx, &changed); err != nil {
			return err
		}
	}

	st.DeclaredAmount = want
	return s.Store.SaveDeclared(ctx, st)
}
