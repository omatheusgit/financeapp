// Package currentbalance lets the user inform how much is in each account today; the opening
// balance is computed from it.
package currentbalance

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// AccountBalance is one account the user can inform, with its balance today.
type AccountBalance struct {
	AccountId int64 `json:"accountId,string"`
	Balance   int64 `json:"balance"`
}

// SetRequest informs the balance of one account today, in centavos.
type SetRequest struct {
	AccountId int64 `json:"accountId,string" binding:"required,min=1"`
	Balance   int64 `json:"balance" binding:"min=-99999999999,max=99999999999"`
}

// Eligible reports whether the balance of the account can be informed: a visible account holding
// money. Cards and debts have the statement total, and savings boxes have the value check, which
// records the yield instead of rewriting the start.
func Eligible(account *models.Account, boxes map[int64]bool) bool {
	return !account.Deleted && !account.Hidden && account.Type == models.ACCOUNT_TYPE_SINGLE_ACCOUNT &&
		!account.Category.IsLiability() && !boxes[account.AccountId]
}

// EndOfToday is the last second of the day of now in its time zone: what is dated later has not
// happened yet.
func EndOfToday(now time.Time) int64 {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Unix() - 1
}

func savingsBoxes(ctx context.Context, uid int64) (map[int64]bool, error) {
	list, err := savings.Default.Store.ListBoxes(ctx, uid)
	if err != nil {
		return nil, err
	}

	boxes := make(map[int64]bool, len(list))
	for _, box := range list {
		boxes[box.AccountId] = true
	}

	return boxes, nil
}

func clientLocation(c *core.WebContext) *time.Location {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return time.Local
	}

	return loc
}

func toApiError(c *core.WebContext, where string, err error) *errs.Error {
	var apiErr *errs.Error
	if errors.As(err, &apiErr) {
		return apiErr
	}

	log.Errorf(c, "[currentbalance.%s] %s", where, err.Error())
	return errs.ErrOperationFailed
}

// ListHandler returns the accounts whose balance can be informed.
func ListHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	boxes, err := savingsBoxes(c, uid)
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, toApiError(c, "ListHandler", err)
	}

	cutoff := EndOfToday(time.Now().In(clientLocation(c)))
	result := make([]*AccountBalance, 0, len(accounts))

	for _, account := range accounts {
		if !Eligible(account, boxes) {
			continue
		}

		balance, err := services.Transactions.GetBalanceAt(c, uid, account, cutoff)
		if err != nil {
			return nil, toApiError(c, "ListHandler", err)
		}

		result = append(result, &AccountBalance{AccountId: account.AccountId, Balance: balance})
	}

	return result, nil
}

// SetHandler makes the balance of one account today be the informed one.
func SetHandler(c *core.WebContext) (any, *errs.Error) {
	var req SetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	boxes, err := savingsBoxes(c, uid)
	if err != nil {
		return nil, toApiError(c, "SetHandler", err)
	}

	account, err := services.Accounts.GetAccountByAccountId(c, uid, req.AccountId)
	if err != nil {
		return nil, toApiError(c, "SetHandler", err)
	}
	if !Eligible(account, boxes) {
		return nil, errs.ErrOperationFailed
	}

	location := clientLocation(c)
	delta, err := services.Transactions.SetBalanceAt(c, uid, req.AccountId, req.Balance, EndOfToday(time.Now().In(location)), location)
	if err != nil {
		return nil, toApiError(c, "SetHandler", err)
	}

	if delta != 0 {
		audit.RecordId(c, uid, audit.EntityAccount, req.AccountId, audit.ActionUpdate, map[string]any{"balanceToday": req.Balance, "openingBalanceChange": delta})
	}

	return &AccountBalance{AccountId: req.AccountId, Balance: req.Balance}, nil
}
