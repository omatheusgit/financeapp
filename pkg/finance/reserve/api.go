package reserve

import (
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// Default wires the service to the finance modules.
var Default = &Service{Boxes: savings.Default, Goals: goals.Default, Company: company.Default,
	Currencies: forecast.BaseAccounts{}, Costs: forecast.Default, Settings: XormStore{}}

// CoverageHandler returns the emergency reserve of the current user.
func CoverageHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Coverage(c, c.GetCurrentUid(), time.Now().In(loc))
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[reserve.CoverageHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}

// SettingsHandler saves what the current user set for the reserve.
func SettingsHandler(c *core.WebContext) (any, *errs.Error) {
	var req Settings
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if err := req.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	if err := Default.Settings.SaveSettings(c, uid, req); err != nil {
		log.Errorf(c, "[reserve.SettingsHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	audit.RecordId(c, uid, audit.EntityReserveSettings, uid, audit.ActionUpdate,
		map[string]any{"monthlyCost": req.MonthlyCost, "greenMonths": req.GreenMonths, "fullMonths": req.FullMonths})

	return true, nil
}
