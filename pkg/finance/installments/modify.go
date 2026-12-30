package installments

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// ModifyPlanRequest is the body of modify.json: the same fields as add.json plus the plan id.
type ModifyPlanRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
	AddPlanRequest
}

// DeletePlanRequest is the body of delete.json.
type DeletePlanRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// ApplyChange returns the stored plan with the requested changes. Once an installment was posted
// (hasEntries), the amounts and the schedule months are frozen: progress is computed from them, so
// changing them would rewrite the past. Name, account, category, goal and due day stay editable
// and only affect the installments still to be posted.
func ApplyChange(stored *Plan, req *AddPlanRequest, hasEntries bool) (*Plan, error) {
	changed := *stored
	changed.Description = strings.TrimSpace(req.Description)
	changed.TotalAmount = req.TotalAmount
	changed.Count = req.Count
	changed.AlreadyPaid = req.AlreadyPaid
	changed.AccountId = req.AccountId
	changed.CategoryId = req.CategoryId
	changed.GoalId = req.GoalId
	changed.GoalName = req.GoalName
	changed.NextDueYear = req.NextDueYear
	changed.NextDueMonth = req.NextDueMonth
	changed.DueDay = req.DueDay
	changed.TimezoneUtcOffset = req.TimezoneUtcOffset

	if hasEntries && (changed.TotalAmount != stored.TotalAmount || changed.Count != stored.Count ||
		changed.AlreadyPaid != stored.AlreadyPaid || changed.NextDueYear != stored.NextDueYear ||
		changed.NextDueMonth != stored.NextDueMonth || changed.TimezoneUtcOffset != stored.TimezoneUtcOffset) {
		return nil, errInvalid("amount, installments and next due month cannot change after an installment was posted")
	}

	if changed.Description == "" {
		return nil, errInvalid("description is required")
	}

	if err := changed.Validate(); err != nil {
		return nil, err
	}

	return &changed, nil
}

// GetPlan returns one active plan of the user, or nil when there is none.
func (XormStore) GetPlan(ctx context.Context, uid int64, planId int64) (*Plan, error) {
	plan := &Plan{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND plan_id=? AND deleted=?", uid, planId, false).Get(plan)

	if err != nil || !found {
		return nil, err
	}

	return plan, nil
}

// HasEntries reports whether any installment of the plan was posted or is being posted.
func (XormStore) HasEntries(ctx context.Context, uid int64, planId int64) (bool, error) {
	return userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND plan_id=?", uid, planId).Exist(&Entry{})
}

// CheckLoweredTotal refuses a total a plan may not be lowered to. The loans module sets it, so a
// purchase is never worth less than what was lent out of it.
var CheckLoweredTotal func(ctx context.Context, uid int64, planId int64, total int64) error

// UpdatePlan saves the editable fields of an active plan.
func (s XormStore) UpdatePlan(ctx context.Context, plan *Plan) error {
	if CheckLoweredTotal != nil {
		stored, err := s.GetPlan(ctx, plan.Uid, plan.PlanId)
		if err != nil {
			return err
		}

		if stored != nil && plan.TotalAmount < stored.TotalAmount {
			if err := CheckLoweredTotal(ctx, plan.Uid, plan.PlanId, plan.TotalAmount); err != nil {
				return err
			}
		}
	}

	plan.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(plan.Uid).NewSession(coreContext(ctx)).
		Where("uid=? AND plan_id=? AND deleted=?", plan.Uid, plan.PlanId, false).
		Cols("description", "total_amount", "count", "already_paid", "account_id", "category_id", "goal_id", "goal_name",
			"next_due_year", "next_due_month", "due_day", "timezone_utc_offset", "updated_unix_time").
		Update(plan)

	return err
}

// DeletePlan marks a plan as deleted so nothing else is posted. Entries and the transactions
// already in the ledger stay. It reports false when the user has no such active plan.
func (XormStore) DeletePlan(ctx context.Context, uid int64, planId int64) (bool, error) {
	affected, err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND plan_id=? AND deleted=?", uid, planId, false).
		Cols("deleted", "updated_unix_time").
		Update(&Plan{Deleted: true, UpdatedUnixTime: time.Now().Unix()})

	return affected > 0, err
}

var errPlanNotFound = errors.New("installment plan not found")

// ModifyHandler edits a plan of the current user.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	store := XormStore{}
	uid := c.GetCurrentUid()

	stored, err := store.GetPlan(c, uid, req.Id)
	if err != nil {
		log.Errorf(c, "[installments.ModifyHandler] failed to get plan, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	} else if stored == nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errPlanNotFound)
	}

	hasEntries, err := store.HasEntries(c, uid, req.Id)
	if err != nil {
		log.Errorf(c, "[installments.ModifyHandler] failed to check entries, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	changed, err := ApplyChange(stored, &req.AddPlanRequest, hasEntries)
	if err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	// an account or category that was hidden later must not block renaming the plan
	if changed.AccountId != stored.AccountId || changed.CategoryId != stored.CategoryId {
		if apiErr := validateReferences(c, changed); apiErr != nil {
			return nil, apiErr
		}
	}

	if changed.GoalId != stored.GoalId {
		if apiErr := validateGoal(c, Goals, changed); apiErr != nil {
			return nil, apiErr
		}
	}

	if err := store.UpdatePlan(c, changed); err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[installments.ModifyHandler] failed to update plan, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	audit.RecordId(c, uid, audit.EntityInstallmentPlan, changed.PlanId, audit.ActionUpdate, audit.Snapshot(changed))

	return changed, nil
}

// DeleteHandler removes a plan of the current user, keeping what was already posted.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeletePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	store := XormStore{}
	uid := c.GetCurrentUid()

	stored, err := store.GetPlan(c, uid, req.Id)
	if err != nil {
		log.Errorf(c, "[installments.DeleteHandler] failed to get plan, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	deleted, err := store.DeletePlan(c, uid, req.Id)
	if err != nil {
		log.Errorf(c, "[installments.DeleteHandler] failed to delete plan, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	} else if !deleted || stored == nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errPlanNotFound)
	}

	audit.RecordId(c, uid, audit.EntityInstallmentPlan, req.Id, audit.ActionDelete, audit.Snapshot(stored))

	return true, nil
}
