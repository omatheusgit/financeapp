package bills

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
)

// MonthRequest is the query of occurrences.json.
type MonthRequest struct {
	Year  int `form:"year" binding:"required,min=2000,max=9999"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

// BillBody is the body of add.json and modify.json. Amounts are in centavos.
type BillBody struct {
	Id             int64  `json:"id,string"`
	Name           string `json:"name" binding:"required,max=255"`
	ExpectedAmount int64  `json:"expectedAmount" binding:"min=0"`
	DueDay         int    `json:"dueDay" binding:"required,min=1,max=31"`
	AccountId      int64  `json:"accountId,string" binding:"min=0"`
	CategoryId     int64  `json:"categoryId,string" binding:"min=0"`
	StartYear      int    `json:"startYear" binding:"required,min=2000,max=9999"`
	StartMonth     int    `json:"startMonth" binding:"required,min=1,max=12"`
	EndYear        int    `json:"endYear" binding:"min=0,max=9999"`
	EndMonth       int    `json:"endMonth" binding:"min=0,max=12"`
	Active         bool   `json:"active"`
}

// IdBody is the body of delete.json.
type IdBody struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// PaidBody is the body of occurrences/mark_paid.json.
type PaidBody struct {
	Id           int64 `json:"id,string" binding:"required,min=1"`
	PaidAmount   int64 `json:"paidAmount" binding:"min=0"`
	PaidUnixTime int64 `json:"paidUnixTime" binding:"required,min=1"`
	// With CreateExpense the payment also adds the expense to the account.
	CreateExpense bool  `json:"createExpense"`
	AccountId     int64 `json:"accountId,string"`
	CategoryId    int64 `json:"categoryId,string"`
}

func (b BillBody) input() BillInput {
	return BillInput{
		Name:           b.Name,
		ExpectedAmount: b.ExpectedAmount,
		DueDay:         b.DueDay,
		AccountId:      b.AccountId,
		CategoryId:     b.CategoryId,
		StartYear:      b.StartYear,
		StartMonth:     b.StartMonth,
		EndYear:        b.EndYear,
		EndMonth:       b.EndMonth,
		Active:         b.Active,
	}
}

func clientLocation(c *core.WebContext) *time.Location {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return time.Local
	}

	return loc
}

// ListHandler returns the current user's bills.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	return Default.ListBills(c, c.GetCurrentUid())
}

// AddHandler creates a bill for the current user.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req BillBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	bill, e := Default.AddBill(c, uid, req.input())
	if e != nil {
		return nil, e
	}

	audit.RecordId(c, uid, audit.EntityBill, bill.BillId, audit.ActionCreate, audit.Snapshot(bill))
	return bill, nil
}

// ModifyHandler edits one of the current user's bills.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req BillBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	if req.Id <= 0 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errBillNotFound)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, err := Default.Store.GetBill(c, uid, req.Id); err == nil && old != nil {
		before = audit.Snapshot(old)
	}

	bill, e := Default.UpdateBill(c, uid, req.Id, req.input(), clientLocation(c))
	if e != nil {
		return nil, e
	}

	audit.RecordUpdate(c, uid, audit.EntityBill, audit.IdString(bill.BillId), before, audit.Snapshot(bill))
	return bill, nil
}

// DeleteHandler deletes one of the current user's bills.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, err := Default.Store.GetBill(c, uid, req.Id); err == nil && old != nil {
		before = audit.Snapshot(old)
	}

	if e := Default.DeleteBill(c, uid, req.Id); e != nil {
		return nil, e
	}

	audit.RecordId(c, uid, audit.EntityBill, req.Id, audit.ActionDelete, before)

	return true, nil
}

// OccurrencesHandler returns the bills of the asked month, creating the missing occurrences.
func OccurrencesHandler(c *core.WebContext) (any, *errs.Error) {
	var req MonthRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return Default.ListForScreen(c, c.GetCurrentUid(), req.Year, req.Month, time.Now(), clientLocation(c))
}

// MarkPaidHandler checks "Pago?" on an occurrence.
func MarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req PaidBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if req.CreateExpense {
		uid := c.GetCurrentUid()
		before := occurrenceAuditFields(c, uid, req.Id)

		view, e := Default.Pay(c, uid, req.Id, PayInput{Amount: req.PaidAmount, UnixTime: req.PaidUnixTime, AccountId: req.AccountId, CategoryId: req.CategoryId}, time.Now(), clientLocation(c))
		if e != nil {
			return nil, e
		}

		audit.RecordUpdate(c, uid, audit.EntityBillOccurrence, audit.IdString(req.Id), before, occurrenceAuditFields(c, uid, req.Id))
		return view, nil
	}

	return setPaid(c, req.Id, true, req.PaidAmount, req.PaidUnixTime)
}

// UnmarkPaidHandler clears "Pago?" on an occurrence.
func UnmarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return setPaid(c, req.Id, false, 0, 0)
}

// setPaid marks or unmarks an occurrence and records the change in the audit trail.
func setPaid(c *core.WebContext, occurrenceId int64, paid bool, amount, paidUnixTime int64) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	before := occurrenceAuditFields(c, uid, occurrenceId)

	view, e := Default.SetPaid(c, uid, occurrenceId, paid, amount, paidUnixTime, time.Now(), clientLocation(c))
	if e != nil {
		return nil, e
	}

	audit.RecordUpdate(c, uid, audit.EntityBillOccurrence, audit.IdString(occurrenceId), before, occurrenceAuditFields(c, uid, occurrenceId))
	return view, nil
}

// occurrenceAuditFields returns the payment fields of an occurrence, or nil when unreadable.
func occurrenceAuditFields(c *core.WebContext, uid, occurrenceId int64) map[string]any {
	occ, err := Default.Store.GetOccurrence(c, uid, occurrenceId)
	if err != nil || occ == nil {
		return nil
	}

	return map[string]any{
		"billId":         audit.IdString(occ.BillId),
		"year":           occ.ReferenceYear,
		"month":          occ.ReferenceMonth,
		"expectedAmount": occ.ExpectedAmount,
		"paid":           occ.Paid,
		"paidAmount":     occ.PaidAmount,
		"paidUnixTime":   occ.PaidUnixTime,
		"transactionId":  audit.IdString(occ.TransactionId),
	}
}
