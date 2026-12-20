// Package forecast answers "how much is left in the month": the money in the user's accounts
// minus what is still to be paid before the month ends. Money is int64 centavos.
package forecast

import (
	"sort"
	"time"
)

// Input holds the amounts of the rule, all in centavos of the user's default currency.
type Input struct {
	Available          int64
	UnpaidBills        int64
	UnpaidStatements   int64
	UnpaidInstallments int64
	DaysLeft           int
}

// Result is the outcome of the rule.
type Result struct {
	SafeToSpend int64
	PerDay      int64
}

// Compute applies the rule: safe = available - unpaid bills - unpaid statements - unpaid installments (it may be
// negative); per day = safe / days left rounded down to the centavo, 0 when safe is negative.
func Compute(in Input) Result {
	safe := in.Available - in.UnpaidBills - in.UnpaidStatements - in.UnpaidInstallments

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
