package loans

import (
	"fmt"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
)

// States of an installment. A loan also uses late, due_today, received, written_off and open.
const (
	StatePaid     = "paid"
	StateLate     = "late"
	StateDueToday = "due_today"
	StatePartial  = "partial"
	StateUpcoming = "upcoming"

	StateReceived   = "received"
	StateWrittenOff = "written_off"
	StateOpen       = "open"
)

// Interest returns the simple interest set when a loan is created or edited, in centavos, rounded
// half up. It is never compound. rateBp is in basis points (10% = 1000): per month over count
// months, or per year over count/12 years. For InterestTotal, total is what will be paid back.
func Interest(mode string, principal int64, rateBp int, total int64, count int) (int64, error) {
	if principal < 1 || principal > MaxAmount || count < 1 || count > MaxCount {
		return 0, ErrLoanValues
	}

	switch mode {
	case InterestNone:
		return 0, nil
	case InterestTotal:
		if total < principal || total > MaxAmount {
			return 0, ErrLoanValues
		}

		return total - principal, nil
	case InterestMonthly, InterestYearly:
		if rateBp < 0 || rateBp > MaxRateBp {
			return 0, ErrLoanValues
		}

		divisor := int64(10000)
		if mode == InterestYearly {
			divisor *= 12
		}

		// at most 1e11 * 1e5 * 60 = 6e17, which fits in int64
		interest := (principal*int64(rateBp)*int64(count) + divisor/2) / divisor
		if interest > MaxAmount-principal {
			return 0, ErrLoanValues
		}

		return interest, nil
	default:
		return 0, ErrLoanValues
	}
}

// Installment is one part the person still has to pay or has paid. They are the loan's own and
// independent of the card installments of a purchase.
type Installment struct {
	Number     int    `json:"number"`
	Amount     int64  `json:"amount"`
	PaidAmount int64  `json:"paidAmount"`
	DueDate    string `json:"dueDate"` // YYYY-MM-DD, empty without a due day
	State      string `json:"state"`
}

// Totals is what a loan adds up to.
type Totals struct {
	Total         int64 `json:"totalAmount"`
	ExtraInterest int64 `json:"extraInterestAmount"`
	Received      int64 `json:"receivedAmount"`
	Remaining     int64 `json:"remainingAmount"` // 0 once written off
}

// Compute builds the totals and the schedule of a loan. events must be in the order they were
// recorded. Principal plus the interest set on the loan is split into equal parts, leftover
// centavos on the first ones; payments fill them in order; extra interest is split over the parts
// not fully paid at that moment, so a paid part stays paid.
func Compute(loan *Loan, events []*Event, today time.Time) (Totals, []Installment, error) {
	var totals Totals

	amounts, err := installments.Split(loan.PrincipalAmount+loan.InterestAmount, loan.InstallmentCount)
	if err != nil {
		return totals, nil, ErrLoanValues
	}

	totals.Total = loan.PrincipalAmount + loan.InterestAmount
	paid := make([]int64, len(amounts))

	for _, e := range events {
		switch e.Kind {
		case EventPayment:
			totals.Received += e.Amount
			left := e.Amount

			for i := range amounts {
				part := min(left, amounts[i]-paid[i])
				paid[i] += part
				left -= part
			}
		case EventInterest:
			totals.ExtraInterest += e.Amount
			totals.Total += e.Amount

			var open []int
			for i := range amounts {
				if paid[i] < amounts[i] {
					open = append(open, i)
				}
			}
			if len(open) == 0 {
				open = []int{len(amounts) - 1}
			}

			share, rest := e.Amount/int64(len(open)), e.Amount%int64(len(open))
			for n, i := range open {
				amounts[i] += share
				if int64(n) < rest {
					amounts[i]++
				}
			}
		}
	}

	if loan.Status != StatusWrittenOff {
		totals.Remaining = max(totals.Total-totals.Received, 0)
	}

	day := today.Format(time.DateOnly)
	list := make([]Installment, len(amounts))

	for i := range amounts {
		item := Installment{Number: i + 1, Amount: amounts[i], PaidAmount: paid[i], DueDate: dueDate(loan, i)}

		switch {
		case item.PaidAmount >= item.Amount:
			item.State = StatePaid
		case loan.Status == StatusWrittenOff:
			item.State = StateWrittenOff
		case item.DueDate != "" && item.DueDate < day:
			item.State = StateLate
		case item.DueDate == day:
			item.State = StateDueToday
		case item.PaidAmount > 0:
			item.State = StatePartial
		default:
			item.State = StateUpcoming
		}

		list[i] = item
	}

	return totals, list, nil
}

// dueDate is the due date of the installment at index, the day clamped to the month length.
func dueDate(loan *Loan, index int) string {
	if loan.DueDay == 0 {
		return ""
	}

	first := time.Date(loan.FirstDueYear, time.Month(loan.FirstDueMonth), 1, 0, 0, 0, 0, time.UTC).AddDate(0, index, 0)
	day := min(loan.DueDay, first.AddDate(0, 1, -1).Day())

	return fmt.Sprintf("%04d-%02d-%02d", first.Year(), int(first.Month()), day)
}

// loanState sums up a loan for lists: the most urgent of its installments.
func loanState(loan *Loan, totals Totals, list []Installment) string {
	if loan.Status == StatusWrittenOff {
		return StateWrittenOff
	}
	if totals.Remaining == 0 {
		return StateReceived
	}

	state := StateOpen
	for _, item := range list {
		if item.State == StateLate {
			return StateLate
		}
		if item.State == StateDueToday {
			state = StateDueToday
		}
	}

	return state
}

// InstallmentShare is how much of installment number of a purchase of total in count parts
// belongs to a loan of principal. The shares are pro rata and add up to exactly principal.
func InstallmentShare(principal, total int64, count, number int) (int64, error) {
	parts, err := installments.Split(total, count)
	if err != nil || number < 1 || number > count {
		return 0, ErrLoanValues
	}

	principal = min(principal, total)
	upTo := func(n int) int64 {
		product := new(big.Int).Mul(big.NewInt(principal), big.NewInt(installments.SumFirst(parts, n)))
		return product.Quo(product, big.NewInt(total)).Int64()
	}

	return upTo(number) - upTo(number-1), nil
}

// SplitPayment divides a payment into principal and interest: the principal is paid back first.
func SplitPayment(principal, receivedBefore, amount int64) (principalPart, interestPart int64) {
	principalPart = min(max(principal-receivedBefore, 0), amount)

	return principalPart, amount - principalPart
}
