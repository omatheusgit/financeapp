package statementcheck

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// errorSubcategory is the error subcategory of the statementcheck module. The base uses 0-21.
const errorSubcategory = 70

// Module errors. Their messages are locale keys under "error." in src/locales.
var (
	ErrFileMissing      = errs.NewNormalError(errorSubcategory, 0, http.StatusBadRequest, "statement file is missing")
	ErrFileTooLarge     = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "statement file is too large")
	ErrNotPdf           = errs.NewNormalError(errorSubcategory, 2, http.StatusBadRequest, "statement file is not a pdf")
	ErrPdfUnreadable    = errs.NewNormalError(errorSubcategory, 3, http.StatusBadRequest, "statement pdf cannot be read")
	ErrPdfWithoutText   = errs.NewNormalError(errorSubcategory, 4, http.StatusBadRequest, "statement pdf has no text layer")
	ErrCardNotConfigure = errs.NewNormalError(errorSubcategory, 5, http.StatusBadRequest, "card closing and due day are not configured")
)
