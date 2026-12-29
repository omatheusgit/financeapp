package loans

import (
	"errors"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// IdRequest is the body of delete.json.
type IdRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// clientNow returns the current time in the client's time zone: due states depend on the day.
func clientNow(c *core.WebContext) (time.Time, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return time.Time{}, errs.ErrClientTimezoneOffsetInvalid
	}

	return time.Now().In(loc), nil
}

func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[loans.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

func key(c *core.WebContext) string {
	return strings.TrimSpace(c.GetHeader(idempotency.Header))
}

// loanAudit holds the loan fields of the audit trail. The person and the description stay out.
func loanAudit(loan *Loan) map[string]any {
	return audit.Snapshot(loan, "person", "description", "createdUnixTime")
}

// auditEntries records the ledger entries a loan booked.
func auditEntries(c *core.WebContext, uid int64, change *Change) {
	for _, t := range change.Entries {
		audit.RecordId(c, uid, audit.EntityTransaction, t.TransactionId, audit.ActionCreate,
			map[string]any{"type": t.Type, "amount": t.Amount, "accountId": audit.IdString(t.AccountId), "source": "loan", "loanId": audit.IdString(change.View.LoanId)})
	}

	for _, r := range change.Reduced {
		audit.RecordId(c, uid, audit.EntityTransaction, r.TransactionId, audit.ActionUpdate,
			map[string]any{"amount": [2]any{r.Before, r.After}, "source": "loan", "loanId": audit.IdString(change.View.LoanId)})
	}
}

// SummaryHandler returns the loans, the reminders and the unlinked tagged entries.
func SummaryHandler(c *core.WebContext) (any, *errs.Error) {
	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	summary, err := Default.Summary(c, c.GetCurrentUid(), now)
	if err != nil {
		return nil, toApiError(c, "SummaryHandler", err)
	}

	return summary, nil
}

// AddHandler creates a loan.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req AddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	uid := c.GetCurrentUid()
	change, err := Default.Add(c, uid, req, key(c), now)
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	if !change.Replayed {
		audit.RecordId(c, uid, audit.EntityLoan, change.View.LoanId, audit.ActionCreate, loanAudit(change.View.Loan))
		auditEntries(c, uid, change)
	}

	return change.View, nil
}

// ModifyHandler replaces the editable fields of a loan.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	uid := c.GetCurrentUid()
	before, change, err := Default.Modify(c, uid, req, now)
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	old, next := loanAudit(&before), loanAudit(change.View.Loan)
	old["detailsChanged"] = false
	next["detailsChanged"] = before.Person != change.View.Person || before.Description != change.View.Description
	audit.RecordUpdate(c, uid, audit.EntityLoan, audit.IdString(req.Id), old, next)

	return change.View, nil
}

// DeleteHandler removes a loan record; the ledger is not touched.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	loan, err := Default.Delete(c, uid, req.Id, time.Now())
	if err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityLoan, req.Id, audit.ActionDelete, loanAudit(loan))

	return true, nil
}

// eventResponse audits a new event and its entries and returns the loan.
func eventResponse(c *core.WebContext, uid int64, change *Change) (any, *errs.Error) {
	if !change.Replayed && change.Event != nil {
		data := audit.Snapshot(change.Event)
		data["loanId"] = audit.IdString(change.View.LoanId)
		audit.RecordId(c, uid, audit.EntityLoanEvent, change.Event.EventId, audit.ActionCreate, data)
		auditEntries(c, uid, change)
	}

	return change.View, nil
}

// PaymentAddHandler records money received.
func PaymentAddHandler(c *core.WebContext) (any, *errs.Error) {
	var req PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	uid := c.GetCurrentUid()
	change, err := Default.AddPayment(c, uid, req, key(c), now)
	if err != nil {
		return nil, toApiError(c, "PaymentAddHandler", err)
	}

	return eventResponse(c, uid, change)
}

// InterestAddHandler adds interest to a loan.
func InterestAddHandler(c *core.WebContext) (any, *errs.Error) {
	var req InterestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	uid := c.GetCurrentUid()
	change, err := Default.AddInterest(c, uid, req, key(c), now)
	if err != nil {
		return nil, toApiError(c, "InterestAddHandler", err)
	}

	return eventResponse(c, uid, change)
}

// WriteOffHandler gives up on what is left of a loan.
func WriteOffHandler(c *core.WebContext) (any, *errs.Error) {
	var req WriteOffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	now, apiErr := clientNow(c)
	if apiErr != nil {
		return nil, apiErr
	}

	uid := c.GetCurrentUid()
	change, err := Default.WriteOff(c, uid, req, key(c), now)
	if err != nil {
		return nil, toApiError(c, "WriteOffHandler", err)
	}

	if !change.Replayed {
		audit.RecordId(c, uid, audit.EntityLoan, req.Id, audit.ActionUpdate,
			map[string]any{"status": [2]any{StatusOpen, StatusWrittenOff}, "writtenOffAmount": [2]any{0, change.View.WrittenOffAmount}})
		auditEntries(c, uid, change)
	}

	return change.View, nil
}
