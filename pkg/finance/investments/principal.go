package investments

import (
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Principal is the money the owner put in the holding and has not taken out: the transfers of the
// account plus the money that came from (or left) outside the app. A redemption takes from the
// principal first, and it never goes below zero. A priced sale of quotas takes out their average
// cost instead of the money received (ADR-0046); deleting its transfer undoes that too. Balance
// modifications, which carry the yields, and income or expense typed on the account are not
// principal.
func Principal(transactions []*models.Transaction, accountId int64, events []*Event) int64 {
	// atCost marks the cost of quotas sold, which is not clamped: a sale typed with a date before
	// its purchase must still take the whole cost out.
	type flow struct {
		unixTime, amount int64
		atCost           bool
	}
	var flows []flow

	sales := map[int64]*Event{} // by the transfer of the sale
	for _, e := range events {
		atCost := e.Priced && e.Kind == EventRedeem
		switch {
		case atCost && !e.External:
			sales[e.TransactionId] = e
		case atCost:
			flows = append(flows, flow{e.UnixTime, -e.CostAmount, true})
		case e.External && e.Kind != EventValue:
			amount := e.Amount
			if e.Kind == EventRedeem {
				amount = -amount
			}
			flows = append(flows, flow{e.UnixTime, amount, false})
		}
	}
	for _, t := range transactions {
		if t == nil || t.Deleted || t.AccountId != accountId {
			continue
		}
		unixTime := utils.GetUnixTimeFromTransactionTime(t.TransactionTime)
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			flows = append(flows, flow{unixTime, t.Amount, false})
		case models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
			if sale := sales[t.TransactionId]; sale != nil {
				flows = append(flows, flow{unixTime, -sale.CostAmount, true})
			} else {
				flows = append(flows, flow{unixTime, -t.Amount, false})
			}
		}
	}

	// Money in goes first within the same second.
	sort.SliceStable(flows, func(i, j int) bool {
		if flows[i].unixTime != flows[j].unixTime {
			return flows[i].unixTime < flows[j].unixTime
		}
		return flows[i].amount > flows[j].amount
	})

	var principal int64
	for _, f := range flows {
		if f.atCost || f.amount >= 0 {
			principal += f.amount
		} else {
			principal = max(min(principal, 0), principal+f.amount)
		}
	}

	return max(0, principal)
}
