package loans

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// errorSubcategory keeps the module's error codes apart from the base (up to 21) and other modules.
const errorSubcategory = 90

// Module errors. The messages are locale keys ("error.<message>") in the frontend.
var (
	ErrLoanNotFound       = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "loan not found")
	ErrLoanValues         = errs.NewNormalError(errorSubcategory, 2, http.StatusBadRequest, "loan values are invalid")
	ErrSourceNotAllowed   = errs.NewNormalError(errorSubcategory, 3, http.StatusBadRequest, "this source cannot be used for this loan")
	ErrSourceAlreadyUsed  = errs.NewNormalError(errorSubcategory, 4, http.StatusBadRequest, "this entry already belongs to a loan")
	ErrAccountNotAllowed  = errs.NewNormalError(errorSubcategory, 5, http.StatusBadRequest, "this account cannot be used for a loan")
	ErrAmountAboveOwed    = errs.NewNormalError(errorSubcategory, 6, http.StatusBadRequest, "amount is above what is left to receive")
	ErrLoanWrittenOff     = errs.NewNormalError(errorSubcategory, 7, http.StatusBadRequest, "loan was already given up")
	ErrTotalBelowReceived = errs.NewNormalError(errorSubcategory, 8, http.StatusBadRequest, "total cannot be below what was already received")
	ErrCategoryRequired   = errs.NewNormalError(errorSubcategory, 9, http.StatusBadRequest, "choose a category for this loan entry")
	ErrLoanChanged        = errs.NewNormalError(errorSubcategory, 10, http.StatusBadRequest, "loan changed, try again")
	ErrNothingToReceive   = errs.NewNormalError(errorSubcategory, 11, http.StatusBadRequest, "there is nothing left to receive")

	ErrPrincipalAboveExpense = errs.NewNormalError(errorSubcategory, 12, http.StatusBadRequest, "amount is above the expense, charge the difference as interest")
	ErrPrincipalLocked       = errs.NewNormalError(errorSubcategory, 13, http.StatusBadRequest, "the lent amount cannot change on this loan")
	ErrPurchaseBelowLent     = errs.NewNormalError(errorSubcategory, 14, http.StatusBadRequest, "purchase total is below the amount lent")
)
