package installments

import (
	"errors"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// PlanWithProgress is one item of the list response.
type PlanWithProgress struct {
	*Plan
	Progress Progress `json:"progress"`
}

// AddPlanRequest is the body of add.json. Amounts are in centavos.
type AddPlanRequest struct {
	Description       string `json:"description" binding:"required,max=245"`
	TotalAmount       int64  `json:"totalAmount" binding:"required,min=1"`
	Count             int    `json:"count" binding:"required,min=1,max=360"`
	AlreadyPaid       int    `json:"alreadyPaid" binding:"min=0"`
	AccountId         int64  `json:"accountId,string" binding:"required,min=1"`
	CategoryId        int64  `json:"categoryId,string" binding:"required,min=1"`
	GoalId            int64  `json:"goalId,string" binding:"min=0"`
	GoalName          string `json:"goalName" binding:"max=255"`
	NextDueYear       int    `json:"nextDueYear" binding:"required"`
	NextDueMonth      int    `json:"nextDueMonth" binding:"required,min=1,max=12"`
	DueDay            int    `json:"dueDay" binding:"required,min=1,max=31"`
	TimezoneUtcOffset int16  `json:"timezoneUtcOffset" binding:"min=-720,max=840"`
}

// ListHandler returns the current user's plans with progress.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	store := XormStore{}
	plans, err := store.ListActivePlans(c, c.GetCurrentUid())
	if err != nil {
		log.Errorf(c, "[installments.ListHandler] failed to list plans, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	result := make([]PlanWithProgress, 0, len(plans))
	for _, p := range plans {
		created, err := store.CreatedNumbers(c, p)
		if err != nil {
			return nil, errs.ErrOperationFailed
		}

		pr, err := ComputeProgress(p, created)
		if err != nil {
			return nil, errs.ErrOperationFailed
		}

		result = append(result, PlanWithProgress{Plan: p, Progress: pr})
	}

	return result, nil
}

// AddHandler creates a plan for the current user.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req AddPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	plan := &Plan{
		Uid:               c.GetCurrentUid(),
		Description:       req.Description,
		TotalAmount:       req.TotalAmount,
		Count:             req.Count,
		AlreadyPaid:       req.AlreadyPaid,
		AccountId:         req.AccountId,
		CategoryId:        req.CategoryId,
		GoalId:            req.GoalId,
		GoalName:          req.GoalName,
		NextDueYear:       req.NextDueYear,
		NextDueMonth:      req.NextDueMonth,
		DueDay:            req.DueDay,
		TimezoneUtcOffset: req.TimezoneUtcOffset,
	}

	key := strings.TrimSpace(c.GetHeader(idempotency.Header))
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, idempotency.ApiError(err)
		}

		// a replay is answered before validation: the accounts may have changed since the first request
		if storedId, found, err := idempotency.Lookup(c, plan.Uid, idempotency.ScopeInstallmentPlan, key); err != nil {
			log.Errorf(c, "[installments.AddHandler] failed to look up idempotency key, because %s", err.Error())
			return nil, errs.ErrOperationFailed
		} else if found {
			return replayedPlan(c, plan.Uid, storedId)
		}
	}

	if err := plan.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := validateReferences(c, plan); err != nil {
		return nil, err
	}

	if err := validateGoal(c, Goals, plan); err != nil {
		return nil, err
	}

	result, replayed, err := (XormStore{}).AddPlanIdempotent(c, plan, key)
	if err != nil {
		log.Errorf(c, "[installments.AddHandler] failed to add plan, because %s", err.Error())
		return nil, idempotency.ApiError(err)
	}

	if !replayed {
		audit.RecordId(c, result.Uid, audit.EntityInstallmentPlan, result.PlanId, audit.ActionCreate, audit.Snapshot(result))
	}

	return result, nil
}

// Goals checks the goal of a plan. Tests replace it.
var Goals GoalChecker = GoalLookup{}

// validateGoal checks that the goal of a plan belongs to the user and is not archived.
func validateGoal(c *core.WebContext, checker GoalChecker, plan *Plan) *errs.Error {
	if plan.GoalId <= 0 {
		return nil
	}

	err := checker.CheckGoal(c, plan.Uid, plan.GoalId)
	if err == nil {
		return nil
	}

	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[installments.AddHandler] failed to check goal, because %s", err.Error())
	return errs.ErrOperationFailed
}

// validateReferences checks that the account and the category belong to the current user
// and can receive an installment expense.
func validateReferences(c *core.WebContext, plan *Plan) *errs.Error {
	account, err := services.Accounts.GetAccountByAccountId(c, plan.Uid, plan.AccountId)
	if err != nil || account == nil {
		return errs.ErrAccountNotFound
	}

	var parentAccount *models.Account
	if account.ParentAccountId > 0 {
		parentAccount, err = services.Accounts.GetAccountByAccountId(c, plan.Uid, account.ParentAccountId)
		if err != nil || parentAccount == nil {
			return errs.ErrAccountNotFound
		}
	}

	category, err := services.TransactionCategories.GetCategoryByCategoryId(c, plan.Uid, plan.CategoryId)
	if err != nil || category == nil {
		return errs.ErrTransactionCategoryNotFound
	}

	var parent *models.TransactionCategory
	if category.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
		parent, err = services.TransactionCategories.GetCategoryByCategoryId(c, plan.Uid, category.ParentCategoryId)
		if err != nil || parent == nil {
			return errs.ErrTransactionCategoryNotFound
		}
	}

	return checkReferences(account, parentAccount, category, parent)
}

// checkReferences applies the same rules as TransactionService.CreateTransaction, so a plan
// accepted here does not fail later in every generation run. parentAccount is nil for a top-level
// account and parent is nil for a primary category.
func checkReferences(account, parentAccount *models.Account, category, parent *models.TransactionCategory) *errs.Error {
	if account.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return errs.ErrCannotAddTransactionToParentAccount
	}
	if account.Hidden {
		return errs.ErrCannotAddTransactionToHiddenAccount
	}
	// Hiding a parent account leaves its sub-accounts visible, but the base refuses transactions on them.
	if parentAccount != nil && parentAccount.Hidden {
		return errs.ErrCannotUseHiddenAccount
	}

	if category.Type != models.CATEGORY_TYPE_EXPENSE {
		return errs.ErrTransactionCategoryTypeInvalid
	}
	if category.ParentCategoryId == models.LevelOneTransactionCategoryParentId || parent == nil {
		return errs.ErrCannotUsePrimaryCategoryForTransaction
	}
	if category.Hidden || parent.Hidden {
		return errs.ErrCannotUseHiddenTransactionCategory
	}

	return nil
}

// GenerateHandler runs generation now for the current user. Running it twice creates nothing new.
func GenerateHandler(c *core.WebContext) (any, *errs.Error) {
	res, err := Default.GenerateDue(c, c.GetCurrentUid(), time.Now())
	if err != nil {
		log.Errorf(c, "[installments.GenerateHandler] generation failed, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	for _, e := range res.Errors {
		log.Warnf(c, "[installments.GenerateHandler] %s", e)
	}

	return res, nil
}

// RunJob runs generation for every user. Called by the cron job.
func RunJob(c core.Context) error {
	res, err := Default.GenerateDue(c, 0, time.Now())
	log.Infof(c, "[installments.RunJob] created %d, skipped %d, failed %d", res.Created, res.Skipped, res.Failed)
	for _, e := range res.Errors {
		log.Warnf(c, "[installments.RunJob] %s", e)
	}
	return err
}

// replayedPlan returns the plan stored for an idempotency key.
func replayedPlan(c *core.WebContext, uid int64, storedId string) (any, *errs.Error) {
	stored, err := (XormStore{}).GetPlanByStoredId(c, uid, storedId)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	return stored, nil
}
