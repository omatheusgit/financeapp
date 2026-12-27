package goals

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// normalSubcategoryGoals is the error subcategory of this module. Upstream subcategories end at 21;
// finance modules use 50 and above so their codes never clash with the base.
const normalSubcategoryGoals = 51

// Module errors. The messages are locale keys ("error.<message>") in the frontend.
var (
	ErrGoalNotFound                = errs.NewNormalError(normalSubcategoryGoals, 1, http.StatusBadRequest, "goal not found")
	ErrContributionNotFound        = errs.NewNormalError(normalSubcategoryGoals, 2, http.StatusBadRequest, "goal contribution not found")
	ErrTransactionAlreadyInGoal    = errs.NewNormalError(normalSubcategoryGoals, 3, http.StatusBadRequest, "transaction already counts toward a goal")
	ErrGoalArchived                = errs.NewNormalError(normalSubcategoryGoals, 4, http.StatusBadRequest, "goal is archived")
	ErrContributionAmountInvalid   = errs.NewNormalError(normalSubcategoryGoals, 5, http.StatusBadRequest, "goal contribution amount is invalid")
	ErrTransactionTypeNotAllowed   = errs.NewNormalError(normalSubcategoryGoals, 6, http.StatusBadRequest, "transaction type cannot count toward a goal")
	ErrContributionAccountRequired = errs.NewNormalError(normalSubcategoryGoals, 7, http.StatusBadRequest, "goal contribution needs an account or a transaction")
	ErrPlaceNotAllowed             = errs.NewNormalError(normalSubcategoryGoals, 8, http.StatusBadRequest, "this account cannot hold the money of a goal")
	ErrCurrencyMismatch            = errs.NewNormalError(normalSubcategoryGoals, 9, http.StatusBadRequest, "goal and account must use the same currency")
	ErrJarRequired                 = errs.NewNormalError(normalSubcategoryGoals, 10, http.StatusBadRequest, "choose a savings box for this goal")
	ErrJarShared                   = errs.NewNormalError(normalSubcategoryGoals, 11, http.StatusBadRequest, "other goals use this savings box")
	ErrJarShareRequired            = errs.NewNormalError(normalSubcategoryGoals, 12, http.StatusBadRequest, "say how much of the savings box stays with the other goal")
	ErrJarShareTooBig              = errs.NewNormalError(normalSubcategoryGoals, 13, http.StatusBadRequest, "the goals would pass the value of the savings box")
	ErrJarInitialAmount            = errs.NewNormalError(normalSubcategoryGoals, 14, http.StatusBadRequest, "a goal with its own savings box starts with the money of the box")
)

var errAccountNotFound = errs.ErrAccountNotFound
