package bills

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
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

	return Default.AddBill(c, c.GetCurrentUid(), req.input())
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

	return Default.UpdateBill(c, c.GetCurrentUid(), req.Id, req.input(), clientLocation(c))
}

// DeleteHandler deletes one of the current user's bills.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if e := Default.DeleteBill(c, c.GetCurrentUid(), req.Id); e != nil {
		return nil, e
	}

	return true, nil
}

// OccurrencesHandler returns the bills of the asked month, creating the missing occurrences.
func OccurrencesHandler(c *core.WebContext) (any, *errs.Error) {
	var req MonthRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return Default.ListMonth(c, c.GetCurrentUid(), req.Year, req.Month, time.Now(), clientLocation(c))
}

// MarkPaidHandler checks "Pago?" on an occurrence.
func MarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req PaidBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return Default.SetPaid(c, c.GetCurrentUid(), req.Id, true, req.PaidAmount, req.PaidUnixTime, time.Now(), clientLocation(c))
}

// UnmarkPaidHandler clears "Pago?" on an occurrence.
func UnmarkPaidHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdBody
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return Default.SetPaid(c, c.GetCurrentUid(), req.Id, false, 0, 0, time.Now(), clientLocation(c))
}
