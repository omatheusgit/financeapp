package installments

import "math"

// Progress summarizes how much of a plan is paid.
type Progress struct {
	Paid          int     `json:"paid"`
	Count         int     `json:"count"`
	PaidAmount    int64   `json:"paidAmount"`
	Remaining     int64   `json:"remaining"`
	Percent       float64 `json:"percent"`
	NextNumber    int     `json:"nextNumber,omitempty"`
	NextAmount    int64   `json:"nextAmount,omitempty"`
	NextDueUnix   int64   `json:"nextDueUnixTime,omitempty"`
	CreatedNumber []int   `json:"createdNumbers"`
}

// ComputeProgress returns the progress of a plan given the installment numbers already created.
// Installments 1..AlreadyPaid count as paid without transactions; created numbers count as paid too.
func ComputeProgress(p *Plan, created []int) (Progress, error) {
	parts, err := Split(p.TotalAmount, p.Count)
	if err != nil {
		return Progress{}, err
	}

	seen := make(map[int]bool, len(created))
	for _, n := range created {
		if n > p.AlreadyPaid && n <= p.Count {
			seen[n] = true
		}
	}

	paid := p.AlreadyPaid
	var paidAmount int64 = SumFirst(parts, p.AlreadyPaid)
	numbers := make([]int, 0, len(seen))

	for n := p.AlreadyPaid + 1; n <= p.Count; n++ {
		if seen[n] {
			paid++
			paidAmount += parts[n-1]
			numbers = append(numbers, n)
		}
	}

	pr := Progress{
		Paid:          paid,
		Count:         p.Count,
		PaidAmount:    paidAmount,
		Remaining:     p.TotalAmount - paidAmount,
		Percent:       math.Round(float64(paid)*1000/float64(p.Count)) / 10,
		CreatedNumber: numbers,
	}

	for n := p.AlreadyPaid + 1; n <= p.Count; n++ {
		if !seen[n] {
			pr.NextNumber = n
			pr.NextAmount = parts[n-1]
			pr.NextDueUnix = p.DueDate(n).Unix()
			break
		}
	}

	return pr, nil
}
