package investments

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

// detailsRequest is the editable part of a holding.
type detailsRequest struct {
	Type          string `json:"type" binding:"required,oneof=cdb treasury lci_lca fund fii etf other"`
	Institution   string `json:"institution"`
	Indexer       string `json:"indexer" binding:"omitempty,oneof=none cdi_percent ipca_plus fixed selic"`
	RateBp        int    `json:"rateBp" binding:"min=0"`
	MaturityDate  string `json:"maturityDate"`
	Liquidity     string `json:"liquidity" binding:"omitempty,oneof=daily at_maturity unknown"`
	QuantityMicro *int64 `json:"quantityMicro" binding:"omitempty,min=0"`
}

// details reads the request; absent is the quantity to use when none was sent.
func (r detailsRequest) details(absent int64) Details {
	quantity := absent
	if r.QuantityMicro != nil {
		quantity = *r.QuantityMicro
	}

	return Details{Type: r.Type, Institution: r.Institution, Indexer: r.Indexer, RateBp: r.RateBp,
		MaturityDate: r.MaturityDate, Liquidity: r.Liquidity, QuantityMicro: quantity}
}

// CreateRequest is the body of create.json (money in centavos).
type CreateRequest struct {
	detailsRequest
	Name          string `json:"name" binding:"required"`
	Currency      string `json:"currency" binding:"required,len=3,validCurrency"`
	Amount        int64  `json:"amount" binding:"min=0"`
	UnixTime      int64  `json:"unixTime" binding:"min=0"`
	FromAccountId int64  `json:"fromAccountId,string" binding:"min=0"`
	CurrentValue  int64  `json:"currentValue" binding:"min=0"`
}

// ModifyRequest is the body of modify.json. It replaces the name and every detail, except that the
// quantity is kept when none is sent.
type ModifyRequest struct {
	detailsRequest
	AccountId int64  `json:"accountId,string" binding:"required,min=1"`
	Name      string `json:"name" binding:"required"`
}

// DeleteRequest is the body of delete.json. Without ToAccountId the money stays on the account.
type DeleteRequest struct {
	AccountId   int64 `json:"accountId,string" binding:"required,min=1"`
	ToAccountId int64 `json:"toAccountId,string" binding:"min=0"`
	Balance     int64 `json:"balance"`
}

// DepositRequest is the body of deposit.json.
type DepositRequest struct {
	AccountId     int64 `json:"accountId,string" binding:"required,min=1"`
	FromAccountId int64 `json:"fromAccountId,string" binding:"min=0"`
	Amount        int64 `json:"amount" binding:"required,min=1"`
	UnixTime      int64 `json:"unixTime" binding:"min=0"`
	QuantityMicro int64 `json:"quantityMicro" binding:"min=0"`
}

// RedeemRequest is the body of redeem.json.
type RedeemRequest struct {
	AccountId     int64 `json:"accountId,string" binding:"required,min=1"`
	ToAccountId   int64 `json:"toAccountId,string" binding:"min=0"`
	Amount        int64 `json:"amount" binding:"required,min=1"`
	UnixTime      int64 `json:"unixTime" binding:"min=0"`
	QuantityMicro int64 `json:"quantityMicro" binding:"min=0"`
}

// ValueRequest is the body of confirm_value.json.
type ValueRequest struct {
	AccountId int64  `json:"accountId,string" binding:"required,min=1"`
	Value     *int64 `json:"value" binding:"required,min=0"`
}

// DismissNoticeRequest is the body of dismiss_notice.json: the notice the owner saw.
type DismissNoticeRequest struct {
	AccountId    int64  `json:"accountId,string" binding:"required,min=1"`
	MaturityDate string `json:"maturityDate" binding:"required"`
	Step         int    `json:"step" binding:"required,oneof=30 7"`
}

func clientNow(c *core.WebContext) time.Time {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		loc = time.UTC
	}

	return time.Now().In(loc)
}

// toApiError passes module and base errors through and hides storage errors.
func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[investments.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

func idempotencyKey(c *core.WebContext) string {
	return strings.TrimSpace(c.GetHeader(idempotency.Header))
}

// ListHandler returns the current user's holdings.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	holdings, err := Default.List(c, c.GetCurrentUid())
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	return holdings, nil
}

// NoticesHandler returns the maturity notices of today.
func NoticesHandler(c *core.WebContext) (any, *errs.Error) {
	notices, err := Default.Notices(c, c.GetCurrentUid(), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "NoticesHandler", err)
	}

	return notices, nil
}

// DismissNoticeHandler hides a maturity notice. It is a screen preference, so it is not audited.
func DismissNoticeHandler(c *core.WebContext) (any, *errs.Error) {
	var req DismissNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := Default.DismissNotice(c, c.GetCurrentUid(), req.AccountId, req.MaturityDate, req.Step); err != nil {
		return nil, toApiError(c, "DismissNoticeHandler", err)
	}

	return true, nil
}

// CreateHandler creates a holding with its account.
func CreateHandler(c *core.WebContext) (any, *errs.Error) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	view, replayed, err := Default.Create(c, uid, NewInput{Details: req.details(0), Name: req.Name, Currency: req.Currency,
		Amount: req.Amount, UnixTime: req.UnixTime, FromAccountId: req.FromAccountId, CurrentValue: req.CurrentValue}, idempotencyKey(c), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "CreateHandler", err)
	}
	if !replayed {
		after := audit.Snapshot(view.Holding)
		if after != nil {
			after["amount"] = req.Amount
			after["currentValue"] = req.CurrentValue
			after["fromAccountId"] = audit.IdString(req.FromAccountId)
		}
		audit.RecordId(c, uid, audit.EntityInvestment, view.AccountId, audit.ActionCreate, after)
	}

	return view, nil
}

// ModifyHandler changes the name and details of a holding.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := snapshot(c, uid, req.AccountId)

	view, err := Default.Modify(c, uid, req.AccountId, req.Name, req.details(keepQuantity), clientNow(c).Location())
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	after := audit.Snapshot(view.Holding)
	if after != nil {
		after["name"] = view.Name
	}
	audit.RecordUpdate(c, uid, audit.EntityInvestment, audit.IdString(req.AccountId), before, after)

	return view, nil
}

// snapshot is the audited state of a holding before a change, nil when it cannot be read.
func snapshot(c *core.WebContext, uid, accountId int64) map[string]any {
	view, err := Default.Get(c, uid, accountId)
	if err != nil {
		return nil
	}

	out := audit.Snapshot(view.Holding)
	if out != nil {
		out["name"] = view.Name
	}

	return out
}

// DeleteHandler removes a holding. The account and its transactions stay.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := snapshot(c, uid, req.AccountId)
	if view, err := Default.Get(c, uid, req.AccountId); err == nil && before != nil {
		before["invested"] = view.Invested
		before["value"] = view.Value
	}

	moved, err := Default.Delete(c, uid, req.AccountId, DeleteInput{ToAccountId: req.ToAccountId, Balance: req.Balance}, clientNow(c))
	if err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	if moved > 0 && before != nil {
		before["movedAmount"] = moved
		before["movedToAccountId"] = audit.IdString(req.ToAccountId)
	}
	audit.RecordId(c, uid, audit.EntityInvestment, req.AccountId, audit.ActionDelete, before)

	return true, nil
}

// DepositHandler puts money in a holding.
func DepositHandler(c *core.WebContext) (any, *errs.Error) {
	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return move(c, "DepositHandler", EventDeposit, MoveInput{AccountId: req.AccountId, OtherAccountId: req.FromAccountId, Amount: req.Amount, UnixTime: req.UnixTime, QuantityMicro: req.QuantityMicro})
}

// RedeemHandler takes money out of a holding.
func RedeemHandler(c *core.WebContext) (any, *errs.Error) {
	var req RedeemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	return move(c, "RedeemHandler", EventRedeem, MoveInput{AccountId: req.AccountId, OtherAccountId: req.ToAccountId, Amount: req.Amount, UnixTime: req.UnixTime, QuantityMicro: req.QuantityMicro})
}

func move(c *core.WebContext, where, kind string, in MoveInput) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	view, replayed, err := Default.move(c, uid, kind, in, idempotencyKey(c), clientNow(c))
	if err != nil {
		return nil, toApiError(c, where, err)
	}
	if !replayed {
		audit.RecordId(c, uid, audit.EntityInvestmentMovement, in.AccountId, audit.ActionCreate,
			map[string]any{"kind": kind, "amount": in.Amount, "otherAccountId": audit.IdString(in.OtherAccountId), "unixTime": in.UnixTime,
				"quantityMicro": in.QuantityMicro})
	}

	return view, nil
}

// ConfirmValueHandler records what a holding is worth today.
func ConfirmValueHandler(c *core.WebContext) (any, *errs.Error) {
	var req ValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	result, err := Default.ConfirmValue(c, uid, req.AccountId, *req.Value, clientNow(c))
	if err != nil {
		return nil, toApiError(c, "ConfirmValueHandler", err)
	}
	if result.Difference != 0 {
		audit.RecordId(c, uid, audit.EntityInvestmentMovement, req.AccountId, audit.ActionCreate,
			map[string]any{"kind": EventValue, "amount": result.Difference, "value": *req.Value})
	}

	return result, nil
}
