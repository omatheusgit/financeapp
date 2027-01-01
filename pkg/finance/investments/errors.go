package investments

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// errorSubcategory is the error subcategory of the investments module. The base uses 0-21; finance
// modules use 50 and above.
const errorSubcategory = 92

// Module errors. The messages are locale keys ("error.<message>") in the frontend. Money moved
// from or to other accounts also returns the errors of pkg/finance/savings.
var (
	ErrHoldingNotFound  = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "investment not found")
	ErrBalanceChanged   = errs.NewNormalError(errorSubcategory, 2, http.StatusBadRequest, "investment value changed, check again")
	ErrAccountNotUsable = errs.NewNormalError(errorSubcategory, 3, http.StatusBadRequest, "this account cannot send or receive investment money")
	ErrRedeemTooMuch    = errs.NewNormalError(errorSubcategory, 4, http.StatusBadRequest, "the investment does not have this amount")
	ErrNoRate           = errs.NewNormalError(errorSubcategory, 5, http.StatusBadRequest, "official CDI rate is not available yet")

	ErrDividendNotFound    = errs.NewNormalError(errorSubcategory, 6, http.StatusBadRequest, "dividend not found")
	ErrDividendNotExpected = errs.NewNormalError(errorSubcategory, 7, http.StatusBadRequest, "dividend was already received")
)
