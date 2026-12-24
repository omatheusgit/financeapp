package userdata

import (
	"slices"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
)

// Reference is an account and category that something will still post to.
type Reference struct {
	AccountId  int64
	CategoryId int64
}

// Pending lists what installment plans with parts left and bills not yet ended post to. Deleting
// one of these accounts or categories would leave them failing silently.
func Pending(c core.Context, uid int64, now time.Time) ([]Reference, error) {
	var references []Reference

	plans, err := installments.Default.Store.ListActivePlans(c, uid)
	if err != nil {
		return nil, err
	}

	for _, plan := range plans {
		created, err := installments.Default.Store.CreatedNumbers(c, plan)
		if err != nil {
			return nil, err
		}

		if plan.AlreadyPaid+len(created) < plan.Count {
			references = append(references, Reference{plan.AccountId, plan.CategoryId})
		}
	}

	list, err := bills.Default.Store.ListBills(c, uid)
	if err != nil {
		return nil, err
	}

	for _, bill := range list {
		ended := bill.EndYear > 0 && bill.EndYear*12+bill.EndMonth < now.Year()*12+int(now.Month())
		if bill.Active && !ended {
			references = append(references, Reference{bill.AccountId, bill.CategoryId})
		}
	}

	return references, nil
}

// UsesAccount reports whether any reference posts to one of the accounts.
func UsesAccount(references []Reference, accountIds ...int64) bool {
	return slices.ContainsFunc(references, func(r Reference) bool {
		return r.AccountId > 0 && slices.Contains(accountIds, r.AccountId)
	})
}

// UsesCategory reports whether any reference uses one of the categories.
func UsesCategory(references []Reference, categoryIds ...int64) bool {
	return slices.ContainsFunc(references, func(r Reference) bool {
		return r.CategoryId > 0 && slices.Contains(categoryIds, r.CategoryId)
	})
}
