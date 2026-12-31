package investments

import "math/big"

// mulDiv returns a*b/c rounded half up, for a, b >= 0 and c > 0. The product goes through math/big
// because quantity times money does not fit an int64. ok is false when the result does not either.
func mulDiv(a, b, c int64) (int64, bool) {
	product := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	product.Add(product, big.NewInt(c/2))
	quotient := product.Quo(product, big.NewInt(c))
	if !quotient.IsInt64() {
		return 0, false
	}

	return quotient.Int64(), true
}

// averagePrice is the invested centavos per quota, rounded half up; 0 when unknown.
func averagePrice(invested, quantityMicro int64) int64 {
	if invested <= 0 || quantityMicro <= 0 {
		return 0
	}

	price, _ := mulDiv(invested, QuantityScale, quantityMicro)
	return price
}

// trade is what a priced buy or sale leaves: the quotas held, their value at the trade price and
// the value of the previous position at that price, set before the money moves.
type trade struct{ held, value, revalued int64 }

// priceTrade prices a buy or a sale of quantity quotas for amount, fees included, on held quotas.
func priceTrade(kind string, held, quantity, amount int64) (trade, error) {
	after, moved := held+quantity, amount
	if kind == EventRedeem {
		if quantity > held {
			return trade{}, ErrRedeemTooMuch
		}
		after, moved = held-quantity, -amount
	}

	value, ok := mulDiv(after, amount, quantity)
	if !ok || after > MaxQuantityMicro || value > MaxAmount || value-moved > MaxAmount {
		return trade{}, invalid("amount is invalid")
	}

	return trade{held: after, value: value, revalued: value - moved}, nil
}
