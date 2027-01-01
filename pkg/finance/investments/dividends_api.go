package investments

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
)

// CreateDividendRequest is the body of dividends/create.json (money in centavos). AccountId is the
// holding; ToAccountId 0 is outside the app.
type CreateDividendRequest struct {
	AccountId   int64  `json:"accountId,string" binding:"required,min=1"`
	Amount      int64  `json:"amount" binding:"required,min=1"`
	Date        string `json:"date" binding:"required"`
	ToAccountId int64  `json:"toAccountId,string" binding:"min=0"`
	Status      string `json:"status" binding:"required,oneof=received expected"`
}

// ModifyDividendRequest is the body of dividends/modify.json. It replaces the three fields.
type ModifyDividendRequest struct {
	Id          int64  `json:"id,string" binding:"required,min=1"`
	Amount      int64  `json:"amount" binding:"required,min=1"`
	Date        string `json:"date" binding:"required"`
	ToAccountId int64  `json:"toAccountId,string" binding:"min=0"`
}

// ReceiveDividendRequest is the body of dividends/receive.json. What is left out stays as expected.
type ReceiveDividendRequest struct {
	Id          int64  `json:"id,string" binding:"required,min=1"`
	Amount      int64  `json:"amount" binding:"min=0"`
	Date        string `json:"date"`
	ToAccountId *int64 `json:"toAccountId,string" binding:"omitempty,min=0"`
}

// DeleteDividendRequest is the body of dividends/delete.json.
type DeleteDividendRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// DividendsHandler returns the dividends of the current user with their totals.
func DividendsHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	currency, err := defaultEvolutionSources.Currencies.DefaultCurrency(c, uid)
	if err != nil {
		return nil, toApiError(c, "DividendsHandler", err)
	}

	dividends, err := Default.Dividends(c, uid, currency, clientNow(c))
	if err != nil {
		return nil, toApiError(c, "DividendsHandler", err)
	}

	return dividends, nil
}

// CreateDividendHandler notes a dividend.
func CreateDividendHandler(c *core.WebContext) (any, *errs.Error) {
	var req CreateDividendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	dividend, replayed, err := Default.AddDividend(c, uid, DividendInput{AccountId: req.AccountId, Amount: req.Amount,
		Date: req.Date, ToAccountId: req.ToAccountId, Status: req.Status}, idempotencyKey(c), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "CreateDividendHandler", err)
	}
	if !replayed {
		audit.RecordId(c, uid, audit.EntityInvestmentDividend, dividend.DividendId, audit.ActionCreate, audit.Snapshot(dividend))
	}

	return dividend, nil
}

// dividendSnapshot is the audited state of a dividend before a change, nil when it cannot be read.
func dividendSnapshot(c *core.WebContext, uid, id int64) map[string]any {
	dividend, err := Default.Dividend(c, uid, id)
	if err != nil {
		return nil
	}

	return audit.Snapshot(dividend)
}

// ModifyDividendHandler changes an expected dividend.
func ModifyDividendHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyDividendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := dividendSnapshot(c, uid, req.Id)
	dividend, err := Default.ModifyDividend(c, uid, req.Id, DividendInput{Amount: req.Amount, Date: req.Date, ToAccountId: req.ToAccountId}, clientNow(c))
	if err != nil {
		return nil, toApiError(c, "ModifyDividendHandler", err)
	}
	audit.RecordUpdate(c, uid, audit.EntityInvestmentDividend, audit.IdString(req.Id), before, audit.Snapshot(dividend))

	return dividend, nil
}

// ReceiveDividendHandler marks an expected dividend as received.
func ReceiveDividendHandler(c *core.WebContext) (any, *errs.Error) {
	var req ReceiveDividendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := dividendSnapshot(c, uid, req.Id)
	dividend, replayed, err := Default.ReceiveDividend(c, uid, req.Id,
		ReceiptInput{Amount: req.Amount, Date: req.Date, ToAccountId: req.ToAccountId}, idempotencyKey(c), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "ReceiveDividendHandler", err)
	}
	if !replayed {
		audit.RecordUpdate(c, uid, audit.EntityInvestmentDividend, audit.IdString(req.Id), before, audit.Snapshot(dividend))
	}

	return dividend, nil
}

// DeleteDividendHandler removes a dividend and its income.
func DeleteDividendHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteDividendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	dividend, err := Default.DeleteDividend(c, uid, req.Id)
	if err != nil {
		return nil, toApiError(c, "DeleteDividendHandler", err)
	}
	audit.RecordId(c, uid, audit.EntityInvestmentDividend, req.Id, audit.ActionDelete, audit.Snapshot(dividend))

	return true, nil
}
