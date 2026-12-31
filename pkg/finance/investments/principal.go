package investments

import (
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Principal is the money the owner put in the holding and has not taken out: the transfers of the
// account plus the money that came from (or left) outside the app. A redemption takes from the
// principal first, and it never goes below zero. Balance modifications, which carry the yields,
// and income or expense typed on the account are not principal.
func Principal(transactions []*models.Transaction, accountId int64, events []*Event) int64 {
	type flow struct{ unixTime, amount int64 }
	var flows []flow

	for _, t := range transactions {
		if t == nil || t.Deleted || t.AccountId != accountId {
			continue
		}
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			flows = append(flows, flow{utils.GetUnixTimeFromTransactionTime(t.TransactionTime), t.Amount})
		case models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
			flows = append(flows, flow{utils.GetUnixTimeFromTransactionTime(t.TransactionTime), -t.Amount})
		}
	}
	for _, e := range events {
		if !e.External || e.Kind == EventValue {
			continue
		}
		amount := e.Amount
		if e.Kind == EventRedeem {
			amount = -amount
		}
		flows = append(flows, flow{e.UnixTime, amount})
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
		principal = max(0, principal+f.amount)
	}

	return principal
}
