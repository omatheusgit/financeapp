package goals

import (
	"errors"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// GoalRequest is the body of add.json and modify.json. Amounts are in centavos;
// targetUnixTime is 0 for a goal without a target date.
type GoalRequest struct {
	Id             int64  `json:"id,string"`
	Name           string `json:"name" binding:"required,notBlank,max=255"`
	Icon           int64  `json:"icon,string" binding:"min=0"`
	Color          string `json:"color" binding:"max=6"`
	TargetAmount   int64  `json:"targetAmount" binding:"required,min=1"`
	InitialAmount  int64  `json:"initialAmount" binding:"min=0"`
	TargetUnixTime int64  `json:"targetUnixTime" binding:"min=0"`
	AccountId      int64  `json:"accountId,string" binding:"min=0"`
	Status         string `json:"status" binding:"omitempty,oneof=active done archived"`
	DisplayOrder   int    `json:"displayOrder" binding:"min=0"`
	// WholeJar left out keeps what the goal has. See GoalInput for the three fields.
	WholeJar       *bool  `json:"wholeJar"`
	JarOwnerAmount *int64 `json:"jarOwnerAmount"`
	AchievedAmount *int64 `json:"achievedAmount"`
}

// JarRequest is the savings box of add_with_jar.json.
type JarRequest struct {
	Name          string `json:"name" binding:"max=64"`
	Currency      string `json:"currency" binding:"omitempty,len=3,validCurrency"`
	YieldKind     string `json:"yieldKind" binding:"omitempty,oneof=none cdi_percent fixed_rate"`
	YieldRateBp   int    `json:"yieldRateBp" binding:"min=0"`
	TaxKind       string `json:"taxKind" binding:"omitempty,oneof=ir_regressive exempt lci lca"`
	AssetClass    string `json:"assetClass" binding:"omitempty,oneof=reserve fixed_income variable_income"`
	LiquidityDays int    `json:"liquidityDays" binding:"min=0"`
	RedeemRule    string `json:"redeemRule" binding:"omitempty,oneof=unknown daily grace maturity"`
	GraceDays     int    `json:"graceDays" binding:"min=0"`
	MaturityDate  string `json:"maturityDate"`
	// InitialBalance is money already at the bank and not in the app.
	InitialBalance  int64 `json:"initialBalance" binding:"min=0"`
	InitialUnixTime int64 `json:"initialUnixTime" binding:"min=0"`
	// FromAccountId and TransferAmount move money from another account of the app.
	FromAccountId  int64 `json:"fromAccountId,string" binding:"min=0"`
	TransferAmount int64 `json:"transferAmount" binding:"min=0"`
	CategoryId     int64 `json:"categoryId,string" binding:"min=0"`
}

// GoalWithJarRequest is the body of add_with_jar.json.
type GoalWithJarRequest struct {
	GoalRequest
	Jar JarRequest `json:"jar" binding:"required"`
}

// IdRequest is the body of the delete endpoints.
type IdRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// GoalIdQuery is the query of get.json and contributions/list.json.
type GoalIdQuery struct {
	Id int64 `form:"id" binding:"required,min=1"`
}

// ContributionRequest is the body of contributions/add.json. A negative amount withdraws.
type ContributionRequest struct {
	GoalId        int64 `json:"goalId,string" binding:"required,min=1"`
	TransactionId int64 `json:"transactionId,string" binding:"min=0"`
	AccountId     int64 `json:"accountId,string" binding:"min=0"`
	Amount        int64 `json:"amount" binding:"required"`
	// See DepositInput for the fields below.
	FromAccountId  int64  `json:"fromAccountId,string" binding:"min=0"`
	CategoryId     int64  `json:"categoryId,string" binding:"min=0"`
	WholeJar       bool   `json:"wholeJar"`
	JarOwnerAmount *int64 `json:"jarOwnerAmount"`
}

func (r GoalRequest) input() GoalInput {
	return GoalInput{
		Name:           r.Name,
		Icon:           r.Icon,
		Color:          r.Color,
		TargetAmount:   r.TargetAmount,
		InitialAmount:  r.InitialAmount,
		TargetUnixTime: r.TargetUnixTime,
		AccountId:      r.AccountId,
		Status:         r.Status,
		DisplayOrder:   r.DisplayOrder,
		WholeJar:       r.WholeJar,
		JarOwnerAmount: r.JarOwnerAmount,
		AchievedAmount: r.AchievedAmount,
	}
}

// clientNow returns the current time in the client's time zone, or UTC when the client sent none.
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

	log.Errorf(c, "[goals.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns the current user's goals with progress.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	goals, err := Default.ListGoals(c, c.GetCurrentUid(), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	return goals, nil
}

// GetHandler returns one goal with progress.
func GetHandler(c *core.WebContext) (any, *errs.Error) {
	var q GoalIdQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	goal, err := Default.GetGoal(c, c.GetCurrentUid(), q.Id, clientNow(c))
	if err != nil {
		return nil, toApiError(c, "GetHandler", err)
	}

	return goal, nil
}

// AddHandler creates a goal.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req GoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	goal, err := Default.AddGoal(c, uid, req.input())
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityGoal, goal.GoalId, audit.ActionCreate, audit.Snapshot(goal))

	return goal, nil
}

// AddWithJarHandler creates a goal together with its own savings box.
func AddWithJarHandler(c *core.WebContext) (any, *errs.Error) {
	var req GoalWithJarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	j := req.Jar
	created, err := Default.AddGoalWithJar(c, uid, req.input(), JarInput{
		Name: j.Name, Currency: j.Currency, FromAccountId: j.FromAccountId, TransferAmount: j.TransferAmount, CategoryId: j.CategoryId,
		Box: savings.BoxInput{
			YieldKind: j.YieldKind, YieldRateBp: j.YieldRateBp, TaxKind: j.TaxKind, AssetClass: j.AssetClass,
			LiquidityDays: j.LiquidityDays, RedeemRule: j.RedeemRule, GraceDays: j.GraceDays, MaturityDate: j.MaturityDate,
			InitialBalance: j.InitialBalance, InitialUnixTime: j.InitialUnixTime,
		},
	}, strings.TrimSpace(c.GetHeader(idempotency.Header)), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "AddWithJarHandler", err)
	}

	if !created.Replayed {
		audit.RecordId(c, uid, audit.EntityGoal, created.Goal.GoalId, audit.ActionCreate, audit.Snapshot(created.Goal))
		audit.RecordId(c, uid, audit.EntitySavingsBox, created.AccountId, audit.ActionCreate,
			map[string]any{"goalId": audit.IdString(created.Goal.GoalId), "initialBalance": j.InitialBalance, "transferAmount": j.TransferAmount})
	}

	return created.Goal, nil
}

// ModifyHandler replaces the editable fields of a goal.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req GoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	if req.Id <= 0 {
		return nil, ErrGoalNotFound
	}

	uid := c.GetCurrentUid()
	before := goalSnapshot(c, uid, req.Id)

	goal, err := Default.UpdateGoal(c, uid, req.Id, req.input())
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	audit.RecordUpdate(c, uid, audit.EntityGoal, audit.IdString(goal.GoalId), before, audit.Snapshot(goal))

	return goal, nil
}

// DeleteHandler soft-deletes a goal and removes its contributions.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	before := goalSnapshot(c, uid, req.Id)

	if err := Default.DeleteGoal(c, uid, req.Id, time.Now()); err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityGoal, req.Id, audit.ActionDelete, before)

	return true, nil
}

// ContributionListHandler returns the contributions of a goal.
func ContributionListHandler(c *core.WebContext) (any, *errs.Error) {
	var q GoalIdQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	contributions, err := Default.ListContributions(c, c.GetCurrentUid(), q.Id)
	if err != nil {
		return nil, toApiError(c, "ContributionListHandler", err)
	}

	return contributions, nil
}

// ContributionAddHandler adds a contribution (account and/or transaction) to a goal.
func ContributionAddHandler(c *core.WebContext) (any, *errs.Error) {
	var req ContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	contribution, replayed, err := Default.Deposit(c, uid, DepositInput{
		GoalId: req.GoalId, TransactionId: req.TransactionId, Amount: req.Amount, AccountId: req.AccountId,
		FromAccountId: req.FromAccountId, CategoryId: req.CategoryId, WholeJar: req.WholeJar,
		JarOwnerAmount: req.JarOwnerAmount, Key: strings.TrimSpace(c.GetHeader(idempotency.Header)), Now: clientNow(c),
	})
	if err != nil {
		return nil, toApiError(c, "ContributionAddHandler", err)
	}
	if replayed {
		return contribution, nil
	}

	audit.RecordId(c, uid, audit.EntityGoalContribution, contribution.ContributionId, audit.ActionCreate, audit.Snapshot(contribution))

	return contribution, nil
}

// ContributionDeleteHandler removes a contribution. The transaction is kept.
func ContributionDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, getErr := Default.Store.GetContribution(c, uid, req.Id); getErr == nil && old != nil {
		before = audit.Snapshot(old)
	}

	if err := Default.RemoveContribution(c, uid, req.Id); err != nil {
		return nil, toApiError(c, "ContributionDeleteHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityGoalContribution, req.Id, audit.ActionDelete, before)

	return true, nil
}

// goalSnapshot returns the audit fields of a goal, or nil when it cannot be read.
func goalSnapshot(c *core.WebContext, uid, goalId int64) map[string]any {
	goal, err := Default.Store.GetGoal(c, uid, goalId)
	if err != nil || goal == nil {
		return nil
	}

	return audit.Snapshot(goal)
}
