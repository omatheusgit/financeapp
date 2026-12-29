package loans

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

func userDB(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

func newId() (int64, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	return id, nil
}

func listLoans(ctx context.Context, uid int64) ([]*Loan, error) {
	var loans []*Loan
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND deleted=?", uid, false).OrderBy("created_unix_time, loan_id").Find(&loans)
	return loans, err
}

func getLoan(ctx context.Context, uid, loanId int64) (*Loan, error) {
	loan := &Loan{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND loan_id=? AND deleted=?", uid, loanId, false).Get(loan)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrLoanNotFound
	}

	return loan, nil
}

// listEvents returns the events of one loan, or of all loans when loanId is 0, in recording order.
func listEvents(ctx context.Context, uid, loanId int64) ([]*Event, error) {
	var events []*Event
	sess := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid)
	if loanId > 0 {
		sess = sess.And("loan_id=?", loanId)
	}
	err := sess.OrderBy("created_unix_time, event_id").Find(&events)
	return events, err
}

// loansOfPlan returns every loan ever linked to an installment plan, deleted ones included.
func loansOfPlan(ctx context.Context, uid, planId int64) ([]*Loan, error) {
	var loans []*Loan
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND source_plan_id=?", uid, planId).Find(&loans)
	return loans, err
}

func listSplits(ctx context.Context, uid int64) ([]*Split, error) {
	var splits []*Split
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&splits)
	return splits, err
}

// updateLoan writes columns of a loan only if nobody changed it since it was read, so two payments
// sent at once cannot both pass the check of what is left.
func updateLoan(sess datastore.DatabaseSession, loan *Loan, columns ...string) error {
	version := loan.Version
	loan.Version++

	affected, err := sess.ID(loan.LoanId).Where("uid=? AND version=? AND deleted=?", loan.Uid, version, false).
		Cols(append(columns, "version", "updated_unix_time")...).Update(loan)
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrLoanChanged
	}

	return nil
}
