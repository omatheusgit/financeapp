package savings

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// errorSubcategory is the error subcategory of the savings module. The base uses 0-21; finance
// modules use 50 and above (goals 51, limits 60).
const errorSubcategory = 53

// Module errors. The messages are locale keys ("error.<message>") in the frontend.
var (
	ErrBoxNotFound             = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "savings box not found")
	ErrBalanceChanged          = errs.NewNormalError(errorSubcategory, 2, http.StatusBadRequest, "savings box balance changed, check again")
	ErrCheckKindNotAllowed     = errs.NewNormalError(errorSubcategory, 3, http.StatusBadRequest, "this choice does not match the difference")
	ErrCounterpartRequired     = errs.NewNormalError(errorSubcategory, 4, http.StatusBadRequest, "choose the other account of this movement")
	ErrAccountNotAllowed       = errs.NewNormalError(errorSubcategory, 5, http.StatusBadRequest, "this account cannot be a savings box")
	ErrYieldCategoryMissing    = errs.NewNormalError(errorSubcategory, 6, http.StatusBadRequest, "choose an income category for the yield")
	ErrOpeningNeedsEmpty       = errs.NewNormalError(errorSubcategory, 7, http.StatusBadRequest, "initial balance needs an account with no transactions")
	ErrTransferCategoryMissing = errs.NewNormalError(errorSubcategory, 8, http.StatusBadRequest, "create a transfer category to move the money")
	ErrNotEnoughMoney          = errs.NewNormalError(errorSubcategory, 9, http.StatusBadRequest, "the account does not have this amount")
)
