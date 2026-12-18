package goals

import (
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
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
	TransactionId int64 `json:"transactionId,string" binding:"required,min=1"`
	Amount        int64 `json:"amount" binding:"required"`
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

	goal, err := Default.AddGoal(c, c.GetCurrentUid(), req.input())
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	return goal, nil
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

	goal, err := Default.UpdateGoal(c, c.GetCurrentUid(), req.Id, req.input())
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	return goal, nil
}

// DeleteHandler soft-deletes a goal and removes its contributions.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := Default.DeleteGoal(c, c.GetCurrentUid(), req.Id, time.Now()); err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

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

// ContributionAddHandler links a transaction to a goal.
func ContributionAddHandler(c *core.WebContext) (any, *errs.Error) {
	var req ContributionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	contribution, err := Default.AddContribution(c, c.GetCurrentUid(), req.GoalId, req.TransactionId, req.Amount)
	if err != nil {
		return nil, toApiError(c, "ContributionAddHandler", err)
	}

	return contribution, nil
}

// ContributionDeleteHandler removes a contribution. The transaction is kept.
func ContributionDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req IdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := Default.RemoveContribution(c, c.GetCurrentUid(), req.Id); err != nil {
		return nil, toApiError(c, "ContributionDeleteHandler", err)
	}

	return true, nil
}
