// Package forecast answers "how much is left in the month": the money to spend plus the scheduled
// income still to arrive, minus what the cards owe, what is overdue or still to be paid before the
// month ends and what the user still wants to save. Money is int64 centavos.
package forecast

import (
	"sort"
	"time"
)

// Input holds the amounts of the rule, all in centavos of the user's default currency.
type Input struct {
	Available          int64
	Incoming           int64
	ToSave             int64
	Reserved           int64 // noted for goals in accounts that count as money to spend
	CardDebt           int64
	UnpaidBills        int64
	UnpaidInstallments int64
	DaysLeft           int
}

// Result is the outcome of the rule.
type Result struct {
	SafeToSpend int64
	PerDay      int64
}

// Compute applies the rule: safe = available + incoming - card debt - unpaid bills - unpaid
// installments - to save - reserved for goals (it may be negative); per day = safe / days left rounded down to the centavo, 0 when safe is negative.
func Compute(in Input) Result {
	safe := in.Available + in.Incoming - in.CardDebt - in.UnpaidBills - in.UnpaidInstallments - in.ToSave - in.Reserved

	perDay := int64(0)
	if safe > 0 && in.DaysLeft > 0 {
		perDay = safe / int64(in.DaysLeft)
	}

	return Result{SafeToSpend: safe, PerDay: perDay}
}

// DaysLeft returns how many days remain in the month of now in loc, today included.
func DaysLeft(now time.Time, loc *time.Location) int {
	local := now.In(loc)
	lastDay := time.Date(local.Year(), local.Month()+1, 0, 0, 0, 0, 0, loc).Day()

	return lastDay - local.Day() + 1
}

// SkippedCurrencies returns the sorted currencies, other than the default one, that were left out.
func SkippedCurrencies(seen map[string]bool) []string {
	result := make([]string, 0, len(seen))
	for currency := range seen {
		result = append(result, currency)
	}
	sort.Strings(result)

	return result
}
