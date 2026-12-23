package trips

import (
	"errors"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// GetRequest is the query of get.json.
type GetRequest struct {
	Id int64 `form:"id" binding:"required,min=1"`
}

// toApiError keeps module and base errors and hides the rest behind "operation failed".
func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[trips.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns every trip of the current user with its totals.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	trips, err := Default.List(c, c.GetCurrentUid())
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	return trips, nil
}

// GetHandler returns one trip with its expenses.
func GetHandler(c *core.WebContext) (any, *errs.Error) {
	var req GetRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	trip, err := Default.Get(c, c.GetCurrentUid(), req.Id)
	if err != nil {
		return nil, toApiError(c, "GetHandler", err)
	}

	return trip, nil
}

// AddHandler creates a trip.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	trip, err := Default.Add(c, uid, &req)
	if err != nil {
		return nil, toApiError(c, "AddHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityTrip, trip.TripId, audit.ActionCreate, audit.Snapshot(trip))

	return trip, nil
}

// ModifyHandler changes a trip.
func ModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	var before map[string]any
	if old, getErr := Default.Store.Get(c, uid, req.Id); getErr == nil && old != nil {
		before = audit.Snapshot(old)
	}

	trip, err := Default.Modify(c, uid, &req)
	if err != nil {
		return nil, toApiError(c, "ModifyHandler", err)
	}

	audit.RecordUpdate(c, uid, audit.EntityTrip, audit.IdString(trip.TripId), before, audit.Snapshot(trip))

	return trip, nil
}

// DeleteHandler removes a trip and keeps its expenses.
func DeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	trip, err := Default.Delete(c, uid, req.Id)
	if err != nil {
		return nil, toApiError(c, "DeleteHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityTrip, trip.TripId, audit.ActionDelete, audit.Snapshot(trip))

	return true, nil
}
