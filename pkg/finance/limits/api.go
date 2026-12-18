package limits

import (
	"errors"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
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

// AddHandler sets the limit of a category from a month on.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	limit, err := Default.Save(c, c.GetCurrentUid(), &req)
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	return limit, nil
}

// ModifyHandler corrects one limit row.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req ModifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	limit, err := Default.Modify(c, c.GetCurrentUid(), &req)
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	return limit, nil
}

// DeleteHandler soft-deletes one limit row or the whole history of its category.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := Default.Delete(c, c.GetCurrentUid(), &req); err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	return true, nil
}
