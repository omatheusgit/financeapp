package cards

import (
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// ListRequest is the query of list.json: the reference (due) month.
type ListRequest struct {
	Year  int `form:"year" binding:"required,min=2000,max=9999"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

// StatementsRequest is the query of statements.json. AccountId 0 means every configured card.
type StatementsRequest struct {
	AccountId int64 `form:"accountId" binding:"min=0"`
	FromYear  int   `form:"fromYear" binding:"required,min=2000,max=9999"`
	FromMonth int   `form:"fromMonth" binding:"required,min=1,max=12"`
	ToYear    int   `form:"toYear" binding:"required,min=2000,max=9999"`
	ToMonth   int   `form:"toMonth" binding:"required,min=1,max=12"`
}

// SaveSettingsRequest is the body of settings/save.json.
type SaveSettingsRequest struct {
	AccountId  int64 `json:"accountId,string" binding:"required,min=1"`
	ClosingDay int   `json:"closingDay" binding:"required,min=1,max=31"`
	DueDay     int   `json:"dueDay" binding:"required,min=1,max=31"`
}

// AccountRequest is the body of settings/delete.json.
type AccountRequest struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
}

// MarkPaidBody is the body of statement/mark_paid.json. Amounts are in centavos.
type MarkPaidBody struct {
	AccountId            int64 `json:"accountId,string" binding:"required,min=1"`
	Year                 int   `json:"year" binding:"required,min=2000,max=9999"`
	Month                int   `json:"month" binding:"required,min=1,max=12"`
	PaidAmount           int64 `json:"paidAmount" binding:"min=0"`
	PaidUnixTime         int64 `json:"paidUnixTime" binding:"required,min=1"`
	PaymentTransactionId int64 `json:"paymentTransactionId,string" binding:"min=0"`
	// CreateTransfer asks the server to create the payment transfer from SourceAccountId to the
	// card. CategoryId is optional (0 = default transfer category).
	CreateTransfer  bool  `json:"createTransfer"`
	SourceAccountId int64 `json:"sourceAccountId,string" binding:"min=0"`
	CategoryId      int64 `json:"categoryId,string" binding:"min=0"`
}

// SetTotalBody is the body of statement/set_total.json. Total is in centavos; 0 removes it.
type SetTotalBody struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
	Year      int   `json:"year" binding:"required,min=2000,max=9999"`
	Month     int   `json:"month" binding:"required,min=1,max=12"`
	Total     int64 `json:"total" binding:"min=0"`
}

// UnmarkBody is the body of statement/unmark_paid.json.
type UnmarkBody struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
	Year      int   `json:"year" binding:"required,min=2000,max=9999"`
	Month     int   `json:"month" binding:"required,min=1,max=12"`
}

func clientLocation(c *core.WebContext) *time.Location {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return time.Local
	}

	return loc
}

// ListHandler returns the current user's credit cards with the statement due in the asked month.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	var req ListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	cards, err := Default.ListCards(c, c.GetCurrentUid(), req.Year, req.Month, time.Now(), clientLocation(c))
	if err != nil {
		log.Errorf(c, "[cards.ListHandler] failed to list cards, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return cards, nil
}

// StatementsHandler lists the statements of the current user's cards due in a month range.
func StatementsHandler(c *core.WebContext) (any, *errs.Error) {
	var req StatementsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	months := MonthsBetween(req.FromYear, req.FromMonth, req.ToYear, req.ToMonth)
	if months == nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("month range is empty or longer than 36 months"))
	}

	return Default.ListStatements(c, c.GetCurrentUid(), req.AccountId, months, time.Now(), clientLocation(c))
}

// SaveSettingsHandler sets the closing and due day of one of the current user's cards.
func SaveSettingsHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, err := Default.Store.GetSettings(c, uid, req.AccountId); err == nil && old != nil {
		before = audit.Snapshot(old)
	}

	settings, e := Default.SaveSettings(c, uid, req.AccountId, req.ClosingDay, req.DueDay)
	if e != nil {
		return nil, e
	}

	if before != nil {
		audit.RecordUpdate(c, uid, audit.EntityCardSettings, audit.IdString(req.AccountId), before, audit.Snapshot(settings))
	} else {
		audit.RecordId(c, uid, audit.EntityCardSettings, req.AccountId, audit.ActionCreate, audit.Snapshot(settings))
	}

	return settings, nil
}

// DeleteSettingsHandler removes the closing and due day of one of the current user's cards.
func DeleteSettingsHandler(c *core.WebContext) (any, *errs.Error) {
	var req AccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, err := Default.Store.GetSettings(c, uid, req.AccountId); err == nil && old != nil {
		before = audit.Snapshot(old)
	}

	if e := Default.DeleteSettings(c, uid, req.AccountId); e != nil {
		return nil, e
	}

	audit.RecordId(c, uid, audit.EntityCardSettings, req.AccountId, audit.ActionDelete, before)

	return true, nil
}

// MarkPaidHandler marks a statement as paid and, when asked, creates the payment transfer.
func MarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req MarkPaidBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := statementAuditFields(c, uid, req.AccountId, req.Year, req.Month)

	view, e := Default.MarkPaid(c, uid, MarkPaidRequest{
		AccountId:            req.AccountId,
		Year:                 req.Year,
		Month:                req.Month,
		PaidAmount:           req.PaidAmount,
		PaidUnixTime:         req.PaidUnixTime,
		PaymentTransactionId: req.PaymentTransactionId,
		CreateTransfer:       req.CreateTransfer,
		SourceAccountId:      req.SourceAccountId,
		CategoryId:           req.CategoryId,
	}, time.Now(), clientLocation(c))
	if e != nil {
		return nil, e
	}

	recordStatement(c, uid, req.AccountId, req.Year, req.Month, before)
	return view, nil
}

// UnmarkPaidHandler clears the payment of a statement.
func UnmarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req UnmarkBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := statementAuditFields(c, uid, req.AccountId, req.Year, req.Month)

	view, e := Default.Unmark(c, uid, req.AccountId, req.Year, req.Month, time.Now(), clientLocation(c))
	if e != nil {
		return nil, e
	}

	recordStatement(c, uid, req.AccountId, req.Year, req.Month, before)
	return view, nil
}

// SetTotalHandler informs the total of a statement without its purchases.
func SetTotalHandler(c *core.WebContext) (any, *errs.Error) {
	var req SetTotalBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := statementAuditFields(c, uid, req.AccountId, req.Year, req.Month)

	view, e := Default.SetTotal(c, uid, req.AccountId, req.Year, req.Month, req.Total, time.Now(), clientLocation(c))
	if e != nil {
		return nil, e
	}

	recordStatement(c, uid, req.AccountId, req.Year, req.Month, before)
	return view, nil
}

// statementKey is the audit entity id of a statement: account id and reference month.
func statementKey(accountId int64, year, month int) string {
	return fmt.Sprintf("%d:%04d-%02d", accountId, year, month)
}

// statementAuditFields returns the payment fields of a stored statement, or nil when none is stored.
func statementAuditFields(c *core.WebContext, uid, accountId int64, year, month int) map[string]any {
	st, err := Default.Store.GetStatement(c, uid, accountId, year, month)
	if err != nil || st == nil {
		return nil
	}

	return map[string]any{
		"status":               st.Status,
		"declaredTotal":        st.DeclaredTotal,
		"closedAmount":         st.ClosedAmount,
		"paidAmount":           st.PaidAmount,
		"paidUnixTime":         st.PaidUnixTime,
		"paymentTransactionId": audit.IdString(st.PaymentTransactionId),
	}
}

// recordStatement records the change of a statement as an update, or as a create when none was stored before.
func recordStatement(c *core.WebContext, uid, accountId int64, year, month int, before map[string]any) {
	after := statementAuditFields(c, uid, accountId, year, month)
	if before == nil {
		audit.Record(c, uid, audit.EntityCardStatement, statementKey(accountId, year, month), audit.ActionCreate, after)
		return
	}

	audit.RecordUpdate(c, uid, audit.EntityCardStatement, statementKey(accountId, year, month), before, after)
}
