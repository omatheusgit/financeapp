package limits

import (
	"errors"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// StatusRequest is the query of status.json.
type StatusRequest struct {
	Year  int `form:"year" binding:"required"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

// toApiError keeps module and base errors and hides the rest behind "operation failed".
func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[limits.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns every active limit of the current user, history included.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	limits, err := Default.List(c, c.GetCurrentUid())
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	if limits == nil {
		limits = []*Limit{}
	}

	return limits, nil
}

// StatusHandler returns the limits in force in a month with what was spent.
func StatusHandler(c *core.WebContext) (any, *errs.Error) {
	var req StatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	status, err := Default.Status(c, c.GetCurrentUid(), req.Year, req.Month, loc)
	if err != nil {
		return nil, toApiError(c, "StatusHandler", err)
	}

	return status, nil
}

// AverageRequest is the query of average.json. Year and month are the current month.
type AverageRequest struct {
	CategoryId int64 `form:"categoryId" binding:"required,min=1"`
	Year       int   `form:"year" binding:"required"`
	Month      int   `form:"month" binding:"required,min=1,max=12"`
}

// AverageHandler returns what a category usually costs per month.
func AverageHandler(c *core.WebContext) (any, *errs.Error) {
	var req AverageRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	average, err := Default.Average(c, c.GetCurrentUid(), req.CategoryId, req.Year, req.Month, loc)
	if err != nil {
		return nil, toApiError(c, "AverageHandler", err)
	}

	return average, nil
}

// AddHandler sets the limit of a category from a month on.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	// Save updates the row of the same category and month when one exists, so look it up first.
	var before map[string]any
	if active, listErr := Default.Store.ListActive(c, uid); listErr == nil {
		if existing := findSameMonth(active, req.CategoryId, req.ValidFromYear, req.ValidFromMonth, 0); existing != nil {
			before = audit.Snapshot(existing)
		}
	}

	limit, err := Default.Save(c, uid, &req)
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	if before != nil {
		audit.RecordUpdate(c, uid, audit.EntityCategoryLimit, audit.IdString(limit.LimitId), before, audit.Snapshot(limit))
	} else {
		audit.RecordId(c, uid, audit.EntityCategoryLimit, limit.LimitId, audit.ActionCreate, audit.Snapshot(limit))
	}

	return limit, nil
}

// ModifyHandler corrects one limit row.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, getErr := Default.Store.Get(c, uid, req.Id); getErr == nil && old != nil {
		before = audit.Snapshot(old)
	}

	limit, err := Default.Modify(c, uid, &req)
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	audit.RecordUpdate(c, uid, audit.EntityCategoryLimit, audit.IdString(limit.LimitId), before, audit.Snapshot(limit))

	return limit, nil
}

// DeleteHandler soft-deletes one limit row or the whole history of its category.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, getErr := Default.Store.Get(c, uid, req.Id); getErr == nil && old != nil {
		before = audit.Snapshot(old)
		before["allVersions"] = req.AllVersions
	}

	if err := Default.Delete(c, uid, &req); err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityCategoryLimit, req.Id, audit.ActionDelete, before)

	return true, nil
}
