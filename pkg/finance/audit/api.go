package audit

import (
	"encoding/json"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// MaxPageSize is the largest page ListHandler returns.
const MaxPageSize = 100

// ListRequest is the query of list.json. Page starts at 1; Count defaults to 50.
type ListRequest struct {
	EntityType string `form:"entity_type"`
	EntityId   string `form:"entity_id"`
	Page       int    `form:"page"`
	Count      int    `form:"count"`
}

// EventView is one event in a list. Changes is the stored JSON as is.
type EventView struct {
	Event
	Changes json.RawMessage `json:"changes"`
}

// ListResponse is one page of events, newest first.
type ListResponse struct {
	Items      []*EventView `json:"items"`
	TotalCount int64        `json:"totalCount"`
	Page       int          `json:"page"`
	Count      int          `json:"count"`
}

// List returns one page of the events of one user, newest first.
func List(c core.Context, uid int64, req ListRequest) (*ListResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Count < 1 {
		req.Count = 50
	}
	if req.Count > MaxPageSize {
		req.Count = MaxPageSize
	}

	where := "uid=?"
	args := []any{uid}
	if req.EntityType != "" {
		where += " AND entity_type=?"
		args = append(args, req.EntityType)
	}
	if req.EntityId != "" {
		where += " AND entity_id=?"
		args = append(args, req.EntityId)
	}

	db := datastore.Container.UserDataStore.Choose(uid)

	total, err := db.NewSession(c).Where(where, args...).Count(&Event{})
	if err != nil {
		return nil, err
	}

	var events []*Event
	err = db.NewSession(c).Where(where, args...).
		OrderBy("created_unix_time DESC, event_id DESC").
		Limit(req.Count, (req.Page-1)*req.Count).
		Find(&events)
	if err != nil {
		return nil, err
	}

	items := make([]*EventView, len(events))
	for i, e := range events {
		raw := json.RawMessage("null")
		if e.Changes != "" && json.Valid([]byte(e.Changes)) {
			raw = json.RawMessage(e.Changes)
		}
		items[i] = &EventView{Event: *e, Changes: raw}
	}

	return &ListResponse{Items: items, TotalCount: total, Page: req.Page, Count: req.Count}, nil
}

// ListHandler returns the current user's audit events, newest first. Filters: entity_type, entity_id.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	var req ListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	res, err := List(c, c.GetCurrentUid(), req)
	if err != nil {
		log.Errorf(c, "[audit.ListHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return res, nil
}
