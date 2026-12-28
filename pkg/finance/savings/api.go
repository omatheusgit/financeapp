package savings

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

// BoxRequest is the body of save.json.
type BoxRequest struct {
	AccountId     int64  `json:"accountId,string" binding:"min=0"`
	YieldKind     string `json:"yieldKind" binding:"omitempty,oneof=none cdi_percent fixed_rate"`
	YieldRateBp   int    `json:"yieldRateBp" binding:"min=0"`
	TaxKind       string `json:"taxKind" binding:"omitempty,oneof=ir_regressive exempt lci lca"`
	AssetClass    string `json:"assetClass" binding:"omitempty,oneof=reserve fixed_income variable_income"`
	LiquidityDays int    `json:"liquidityDays" binding:"min=0"`
	GoalId        int64  `json:"goalId,string" binding:"min=0"`
	// RedeemRule left out keeps the rule of an existing box.
	RedeemRule   string `json:"redeemRule" binding:"omitempty,oneof=unknown daily grace maturity"`
	GraceDays    int    `json:"graceDays" binding:"min=0"`
	MaturityDate string `json:"maturityDate"`
	// InitialBalance (centavos) and InitialUnixTime (0 = now) only apply when the box is created.
	InitialBalance  int64 `json:"initialBalance" binding:"min=0"`
	InitialUnixTime int64 `json:"initialUnixTime" binding:"min=0"`
	// Without AccountId the box gets an account of its own, called Name, and Amount leaves
	// FromAccountId.
	Name          string `json:"name"`
	Currency      string `json:"currency"`
	FromAccountId int64  `json:"fromAccountId,string" binding:"min=0"`
	Amount        int64  `json:"amount" binding:"min=0"`
}

// DeleteRequest is the body of delete.json. Without ToAccountId the money stays on the account.
type DeleteRequest struct {
	AccountId   int64 `json:"accountId,string" binding:"required,min=1"`
	ToAccountId int64 `json:"toAccountId,string" binding:"min=0"`
	// Balance is what the owner saw; only used with ToAccountId.
	Balance int64 `json:"balance"`
}

// IdQuery is the query of get.json.
type IdQuery struct {
	AccountId int64 `form:"accountId" binding:"required,min=1"`
}

// CheckRequest is the body of check.json. Value is what the bank shows, in centavos.
type CheckRequest struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
	Value     int64 `json:"value" binding:"min=0"`
}

// ConfirmRequest is the body of confirm.json.
type ConfirmRequest struct {
	AccountId       int64  `json:"accountId,string" binding:"required,min=1"`
	Value           int64  `json:"value" binding:"min=0"`
	RecordedBalance int64  `json:"recordedBalance"`
	Kind            string `json:"kind" binding:"required,oneof=none yield deposit withdrawal"`
	CategoryId      int64  `json:"categoryId,string" binding:"min=0"`
	OtherAccountId  int64  `json:"otherAccountId,string" binding:"min=0"`
	UnixTime        int64  `json:"unixTime" binding:"min=0"`
}

func clientLocation(c *core.WebContext) *time.Location {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return time.UTC
	}

	return loc
}

// toApiError passes module and base errors through and hides storage errors.
func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[savings.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns the current user's savings boxes.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	boxes, err := Default.ListBoxes(c, c.GetCurrentUid(), time.Now().In(clientLocation(c)))
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	return boxes, nil
}

// GetHandler returns one box with its open deposits and recent checks.
func GetHandler(c *core.WebContext) (any, *errs.Error) {
	var q IdQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	box, err := Default.GetBox(c, c.GetCurrentUid(), q.AccountId, time.Now().In(clientLocation(c)))
	if err != nil {
		return nil, toApiError(c, "GetHandler", err)
	}

	return box, nil
}

// SaveHandler turns an account into a box or changes its settings.
func SaveHandler(c *core.WebContext) (any, *errs.Error) {
	var req BoxRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	input := BoxInput{
		AccountId:     req.AccountId,
		YieldKind:     req.YieldKind,
		YieldRateBp:   req.YieldRateBp,
		TaxKind:       req.TaxKind,
		AssetClass:    req.AssetClass,
		LiquidityDays: req.LiquidityDays,
		GoalId:        req.GoalId,
		RedeemRule:    req.RedeemRule,
		GraceDays:     req.GraceDays,
		MaturityDate:  req.MaturityDate,

		InitialBalance:  req.InitialBalance,
		InitialUnixTime: req.InitialUnixTime,
	}
	now := time.Now().In(clientLocation(c))

	if req.AccountId == 0 {
		box, replayed, err := Default.CreateBox(c, uid, NewBoxInput{BoxInput: input, Name: req.Name, Currency: req.Currency,
			FromAccountId: req.FromAccountId, Amount: req.Amount}, strings.TrimSpace(c.GetHeader(idempotency.Header)), now)
		if err != nil {
			return nil, toApiError(c, "SaveHandler", err)
		}
		if !replayed {
			after := audit.Snapshot(box.Box)
			if after != nil {
				after["amount"] = req.Amount
				after["initialBalance"] = req.InitialBalance
			}
			audit.RecordId(c, uid, audit.EntitySavingsBox, box.AccountId, audit.ActionCreate, after)
		}

		return box, nil
	}

	var before map[string]any
	if old, getErr := Default.Store.GetBox(c, uid, req.AccountId); getErr == nil && old != nil {
		before = audit.Snapshot(old)
	}

	box, err := Default.SaveBox(c, uid, input, now)
	if err != nil {
		return nil, toApiError(c, "SaveHandler", err)
	}

	if before != nil {
		audit.RecordUpdate(c, uid, audit.EntitySavingsBox, audit.IdString(box.AccountId), before, audit.Snapshot(box.Box))
	} else {
		after := audit.Snapshot(box.Box)
		if req.InitialBalance > 0 && after != nil {
			// The opening balance changed the ledger: keep what was added and when.
			after["initialBalance"] = req.InitialBalance
			after["initialUnixTime"] = req.InitialUnixTime
		}
		audit.RecordId(c, uid, audit.EntitySavingsBox, box.AccountId, audit.ActionCreate, after)
	}

	return box, nil
}

// DeleteHandler removes the box settings and checks. The account stays.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, getErr := Default.Store.GetBox(c, uid, req.AccountId); getErr == nil && old != nil {
		before = audit.Snapshot(old)
	}

	moved, err := Default.DeleteBox(c, uid, req.AccountId, DeleteInput{ToAccountId: req.ToAccountId, Balance: req.Balance}, time.Now().In(clientLocation(c)))
	if err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	if moved > 0 && before != nil {
		before["movedAmount"] = moved
		before["movedToAccountId"] = audit.IdString(req.ToAccountId)
	}
	audit.RecordId(c, uid, audit.EntitySavingsBox, req.AccountId, audit.ActionDelete, before)

	return true, nil
}

// CheckHandler compares the typed value with the box and suggests what the difference was.
func CheckHandler(c *core.WebContext) (any, *errs.Error) {
	var req CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	suggestion, err := Default.Check(c, c.GetCurrentUid(), req.AccountId, req.Value, time.Now().In(clientLocation(c)))
	if err != nil {
		return nil, toApiError(c, "CheckHandler", err)
	}

	return suggestion, nil
}

// ConfirmHandler records a check and creates the transaction the owner confirmed.
func ConfirmHandler(c *core.WebContext) (any, *errs.Error) {
	var req ConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc := clientLocation(c)
	uid := c.GetCurrentUid()
	check, err := Default.Confirm(c, uid, ConfirmInput{
		AccountId:       req.AccountId,
		TypedValue:      req.Value,
		RecordedBalance: req.RecordedBalance,
		Kind:            req.Kind,
		CategoryId:      req.CategoryId,
		OtherAccountId:  req.OtherAccountId,
		UnixTime:        req.UnixTime,
	}, loc, time.Now().In(loc))
	if err != nil {
		return nil, toApiError(c, "ConfirmHandler", err)
	}

	// A confirmed check may also create a ledger transaction; the event links it by transactionId.
	audit.RecordId(c, uid, audit.EntitySavingsCheck, check.CheckId, audit.ActionCreate, audit.Snapshot(check))

	return check, nil
}

// MonthsHandler returns the closed months of the user's boxes (one box with accountId), oldest
// first: one row per box and month with confirmed, estimated and the zone the month was closed in.
func MonthsHandler(c *core.WebContext) (any, *errs.Error) {
	var q struct {
		AccountId int64 `form:"accountId" binding:"min=0"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	rows, err := Default.MonthHistory(c, c.GetCurrentUid(), q.AccountId)
	if err != nil {
		return nil, toApiError(c, "MonthsHandler", err)
	}

	return rows, nil
}
