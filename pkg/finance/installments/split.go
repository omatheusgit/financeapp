// Package installments implements installment plans ("10 of 18") on top of ezBookkeeping transactions.
//
// This is the section 2 prototype (issue #11). It keeps all logic in this package and
// talks to the base only through small interfaces.
package installments

import "errors"

// ErrInvalidSplit is returned when an amount cannot be split into the requested number of parts.
var ErrInvalidSplit = errors.New("installments: total must be positive and count between 1 and 360")

// MaxCount is the maximum number of installments in one plan.
const MaxCount = 360

// Split divides total (in centavos) into count parts.
// Leftover centavos go to the first parts: 10000 in 3 = 3334 + 3333 + 3333.
func Split(total int64, count int) ([]int64, error) {
	if total <= 0 || count < 1 || count > MaxCount {
		return nil, ErrInvalidSplit
	}

	base := total / int64(count)
	rest := total % int64(count)
	parts := make([]int64, count)

	for i := range parts {
		parts[i] = base
		if int64(i) < rest {
			parts[i]++
		}
	}

	return parts, nil
}

// SumFirst returns the sum of the first n parts.
func SumFirst(parts []int64, n int) int64 {
	if n > len(parts) {
		n = len(parts)
	}

	var sum int64
	for i := 0; i < n; i++ {
		sum += parts[i]
	}

	return sum
}
