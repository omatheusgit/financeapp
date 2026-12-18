package limits

import (
	"net/http"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// Limit is a monthly spending limit for one expense category, valid from a year/month on.
// Changing a limit adds a row with a later valid_from, so past months keep the limit they had.
// The table comes from migration 20261217210400_limits_category_limits.sql (ADR-0003).
type Limit struct {
	LimitId         int64 `xorm:"PK" json:"id,string"`
	Uid             int64 `xorm:"NOT NULL" json:"-"`
	Deleted         bool  `xorm:"NOT NULL" json:"-"`
	CategoryId      int64 `xorm:"NOT NULL" json:"categoryId,string"`
	Amount          int64 `xorm:"NOT NULL" json:"amount"`
	ValidFromYear   int   `xorm:"NOT NULL" json:"validFromYear"`
	ValidFromMonth  int   `xorm:"NOT NULL" json:"validFromMonth"`
	CreatedUnixTime int64 `json:"-"`
	UpdatedUnixTime int64 `json:"-"`
	DeletedUnixTime int64 `json:"-"`
}

// TableName returns the database table name.
func (Limit) TableName() string { return "finance_category_limit" }

// Bounds accepted for a limit. Amount is in centavos.
const (
	MinYear   = 2000
	MaxYear   = 2100
	MaxAmount = int64(99999999999) // 999,999,999.99, the base's largest transaction amount
)

// MonthKey returns year*12+month-1, so months compare as integers.
func MonthKey(year, month int) int { return year*12 + month - 1 }

// ValidFromKey returns the MonthKey of the first month the limit applies to.
func (l *Limit) ValidFromKey() int { return MonthKey(l.ValidFromYear, l.ValidFromMonth) }

// ValidateValues checks the fields that do not depend on the database.
func ValidateValues(amount int64, year, month int) error {
	if amount <= 0 || amount > MaxAmount {
		return errInvalid("amount must be between 1 and 99999999999 centavos")
	}

	if err := ValidateMonth(year, month); err != nil {
		return err
	}

	return nil
}

// ValidateMonth checks a year/month pair.
func ValidateMonth(year, month int) error {
	if month < 1 || month > 12 {
		return errInvalid("month must be between 1 and 12")
	}

	if year < MinYear || year > MaxYear {
		return errInvalid("year must be between 2000 and 2100")
	}

	return nil
}

type validationError string

func (e validationError) Error() string { return "limits: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }

// errorSubcategory is the error subcategory of the limits module. The base uses 0-21.
const errorSubcategory = 60

// Module errors. Their messages are locale keys under "error." in src/locales.
var (
	ErrLimitNotFound              = errs.NewNormalError(errorSubcategory, 0, http.StatusBadRequest, "category limit not found")
	ErrLimitAlreadyExistsForMonth = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "category limit already exists for this month")
)
