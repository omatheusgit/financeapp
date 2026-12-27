package tour

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// GetHandler returns whether the current user has seen the tour.
func GetHandler(c *core.WebContext) (any, *errs.Error) {
	status, err := Default.Get(c, c.GetCurrentUid())
	if err != nil {
		log.Errorf(c, "[tour.GetHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return status, nil
}

// SaveHandler records the answer of the current user.
func SaveHandler(c *core.WebContext) (any, *errs.Error) {
	var req SaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	status, err := Default.Save(c, c.GetCurrentUid(), &req)
	if err != nil {
		log.Errorf(c, "[tour.SaveHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return status, nil
}

// SeenHandler records screens that the current user had explained.
func SeenHandler(c *core.WebContext) (any, *errs.Error) {
	var req SeenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	status, err := Default.MarkSeen(c, c.GetCurrentUid(), &req)
	if err != nil {
		log.Errorf(c, "[tour.SeenHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return status, nil
}
