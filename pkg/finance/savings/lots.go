package savings

import (
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Movement kinds of a box, read from its base transactions.
const (
	MovementDeposit    = "deposit"
	MovementWithdrawal = "withdrawal"
	MovementYield      = "yield"
)

// Movement is one base transaction of a box account, seen from the box. Amount is positive for
// deposits and yields, negative for withdrawals.
type Movement struct {
	TransactionId int64  `json:"transactionId,string"`
	UnixTime      int64  `json:"unixTime"`
	Kind          string `json:"kind"`
	Amount        int64  `json:"amount"`
}

// Lot is one deposit and how much of it is still in the box. Withdrawals take money from the
// oldest deposits first (first in, first out), the order banks use for fixed income redemptions.
type Lot struct {
	TransactionId int64 `json:"transactionId,string"`
	UnixTime      int64 `json:"unixTime"`
	Amount        int64 `json:"amount"`
	Remaining     int64 `json:"remaining"`
}

// Movements turns the base transactions of a box account into box movements, oldest first.
// yieldIds are the income transactions created as confirmed yields by a value check; any other
// money that comes in (transfer, income, opening balance) is a deposit.
func Movements(transactions []*models.Transaction, accountId int64, yieldIds map[int64]bool) []Movement {
	movements := make([]Movement, 0, len(transactions))

	for _, t := range transactions {
		if t == nil || t.Deleted || t.AccountId != accountId {
			continue
		}

		var amount int64
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_MODIFY_BALANCE:
			amount = t.RelatedAccountAmount
		case models.TRANSACTION_DB_TYPE_INCOME, models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			amount = t.Amount
		case models.TRANSACTION_DB_TYPE_EXPENSE, models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
			amount = -t.Amount
		default:
			continue
		}
		if amount == 0 {
			continue
		}

		kind := MovementDeposit
		switch {
		case amount < 0:
			kind = MovementWithdrawal
		case t.Type == models.TRANSACTION_DB_TYPE_INCOME && yieldIds[t.TransactionId]:
			kind = MovementYield
		}

		movements = append(movements, Movement{
			TransactionId: t.TransactionId,
			UnixTime:      utils.GetUnixTimeFromTransactionTime(t.TransactionTime),
			Kind:          kind,
			Amount:        amount,
		})
	}

	sort.SliceStable(movements, func(i, j int) bool {
		if movements[i].UnixTime != movements[j].UnixTime {
			return movements[i].UnixTime < movements[j].UnixTime
		}
		return movements[i].TransactionId < movements[j].TransactionId
	})

	return movements
}

// BuildLots replays the movements (oldest first) and returns the deposits with what is left of
// each, and the sum of what is left (the principal). Yields do not create lots. A withdrawal
// takes from the oldest lots first; once every lot is empty, the rest of the withdrawal came out
// of yields and leaves the lots untouched.
func BuildLots(movements []Movement) ([]Lot, int64) {
	lots := make([]Lot, 0)
	first := 0

	for _, m := range movements {
		switch m.Kind {
		case MovementDeposit:
			lots = append(lots, Lot{TransactionId: m.TransactionId, UnixTime: m.UnixTime, Amount: m.Amount, Remaining: m.Amount})
		case MovementWithdrawal:
			left := -m.Amount
			for left > 0 && first < len(lots) {
				take := min(left, lots[first].Remaining)
				lots[first].Remaining -= take
				left -= take
				if lots[first].Remaining == 0 {
					first++
				}
			}
		}
	}

	var principal int64
	for _, l := range lots {
		principal += l.Remaining
	}

	return lots, principal
}

// OpenLots returns the lots that still hold money, oldest first.
func OpenLots(lots []Lot) []Lot {
	open := make([]Lot, 0, len(lots))
	for _, l := range lots {
		if l.Remaining > 0 {
			open = append(open, l)
		}
	}

	return open
}
