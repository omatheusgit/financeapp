package schedules

import (
	"context"
	"errors"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// ListOverridesRequest is the query of overrides/list.json.
type ListOverridesRequest struct {
	FromYear  int `form:"from_year" binding:"required,min=2000,max=9999"`
	FromMonth int `form:"from_month" binding:"required,min=1,max=12"`
}

// AddOverrideRequest is the body of overrides/add.json. Amount is in centavos, only for "amount".
type AddOverrideRequest struct {
	TemplateId int64  `json:"templateId,string" binding:"required,min=1"`
	Year       int    `json:"year" binding:"required,min=2000,max=9999"`
	Month      int    `json:"month" binding:"required,min=1,max=12"`
	Action     string `json:"action" binding:"required,oneof=skip amount"`
	Amount     int64  `json:"amount" binding:"min=0"`
}

// DeleteOverrideRequest is the body of overrides/delete.json.
type DeleteOverrideRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// baseTemplates looks templates up through the base service, which filters by user.
type baseTemplates struct{}

func (baseTemplates) GetTemplate(ctx context.Context, uid, templateId int64) (*models.TransactionTemplate, error) {
	return services.TransactionTemplates.GetTemplateByTemplateId(coreContext(ctx), uid, templateId)
}

// ListOverridesHandler returns the current user's overrides from a month on.
func ListOverridesHandler(c *core.WebContext) (any, *errs.Error) {
	var req ListOverridesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	list, err := Default.Store.ListOverrides(c, c.GetCurrentUid(), req.FromYear, req.FromMonth)
	if err != nil {
		log.Errorf(c, "[schedules.ListOverridesHandler] failed to list overrides, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	if list == nil {
		list = []*Override{}
	}

	return list, nil
}

// AddOverrideHandler skips one month or changes the amount of one month of a monthly template.
func AddOverrideHandler(c *core.WebContext) (any, *errs.Error) {
	var req AddOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	o := &Override{
		Uid:            c.GetCurrentUid(),
		TemplateId:     req.TemplateId,
		ReferenceYear:  req.Year,
		ReferenceMonth: req.Month,
		Action:         req.Action,
		Amount:         req.Amount,
	}

	err := AddOverride(c, Default.Store, baseTemplates{}, o)
	switch {
	case err == nil:
		audit.RecordId(c, o.Uid, audit.EntityScheduleOverride, o.OverrideId, audit.ActionCreate, map[string]any{
			"templateId": audit.IdString(o.TemplateId), "year": o.ReferenceYear, "month": o.ReferenceMonth, "action": o.Action, "amount": o.Amount,
		})
		return o, nil
	case errors.Is(err, ErrTemplateNotFound):
		return nil, errs.ErrTransactionTemplateNotFound
	case errors.Is(err, ErrInvalidOverride), errors.Is(err, ErrNotMonthly):
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	default:
		log.Errorf(c, "[schedules.AddOverrideHandler] failed to save override, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}
}

// DeleteOverrideHandler removes one of the current user's overrides.
func DeleteOverrideHandler(c *core.WebContext) (any, *errs.Error) {
	var req DeleteOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	deleted, err := Default.Store.DeleteOverride(c, uid, req.Id)
	if err != nil {
		log.Errorf(c, "[schedules.DeleteOverrideHandler] failed to delete override, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	if !deleted {
		return nil, errs.ErrNothingWillBeUpdated
	}

	audit.RecordId(c, uid, audit.EntityScheduleOverride, req.Id, audit.ActionDelete, map[string]any{})
	return true, nil
}
