package company

import (
	"errors"
	"strconv"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// SetRequest is the body of set.json.
type SetRequest struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
	Company   bool  `json:"company"`
}

// CompanyAccounts is the response of accounts.json: the company accounts, sub accounts included.
type CompanyAccounts struct {
	AccountIds []string `json:"accountIds"`
}

func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[company.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns the company accounts of the current user.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	ids, err := Default.AccountIds(c, c.GetCurrentUid())
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	result := &CompanyAccounts{AccountIds: make([]string, 0, len(ids))}
	for _, id := range ids {
		result.AccountIds = append(result.AccountIds, strconv.FormatInt(id, 10))
	}

	return result, nil
}

// SetHandler marks or unmarks an account as the company's.
func SetHandler(c *core.WebContext) (any, *errs.Error) {
	var req SetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	if err := Default.Set(c, uid, req.AccountId, req.Company); err != nil {
		return nil, toApiError(c, "SetHandler", err)
	}

	audit.RecordId(c, uid, audit.EntityAccount, req.AccountId, audit.ActionUpdate, map[string]any{"company": req.Company})

	return true, nil
}
