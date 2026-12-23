// Package trips groups the expenses of a trip under their own budget. An expense belongs to a
// trip when it carries the trip's tag; those expenses stay out of the monthly category limits.
package trips

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// Trip is one trip. The table comes from migration 20261223030000_trips_trips.sql (ADR-0003).
type Trip struct {
	TripId          int64  `xorm:"PK" json:"id,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	Deleted         bool   `xorm:"NOT NULL" json:"-"`
	Name            string `xorm:"NOT NULL" json:"name"`
	StartDate       string `xorm:"NOT NULL" json:"startDate"` // YYYY-MM-DD
	EndDate         string `xorm:"NOT NULL" json:"endDate"`   // YYYY-MM-DD
	Budget          int64  `xorm:"NOT NULL" json:"budget"`    // centavos
	TagId           int64  `xorm:"NOT NULL" json:"tagId,string"`
	CreatedUnixTime int64  `json:"-"`
	UpdatedUnixTime int64  `json:"-"`
	DeletedUnixTime int64  `json:"-"`
}

// TableName returns the database table name.
func (Trip) TableName() string { return "finance_trip" }

// Expense is one expense of a trip. Amount is in centavos of Currency.
type Expense struct {
	TransactionId int64  `json:"id,string"`
	Time          int64  `json:"time"`
	CategoryId    int64  `json:"categoryId,string"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	Comment       string `json:"comment"`
}

// Summary is a trip with what was spent on it, over all time.
type Summary struct {
	*Trip
	Spent                 int64 `json:"spent"` // user's default currency only
	Count                 int   `json:"count"`
	OtherCurrencyExcluded bool  `json:"otherCurrencyExcluded"`
}

// Detail is a summary with the expenses, newest first.
type Detail struct {
	Summary
	Expenses []*Expense `json:"expenses"`
}

// Bounds of a trip.
const (
	MaxNameLength = 64                 // the base's tag name limit
	MaxBudget     = int64(99999999999) // 999,999,999.99
)

// SaveRequest is the body of add.json; modify.json also sends the id. Budget is in centavos.
type SaveRequest struct {
	Id        int64  `json:"id,string"`
	Name      string `json:"name" binding:"required"`
	StartDate string `json:"startDate" binding:"required"`
	EndDate   string `json:"endDate" binding:"required"`
	Budget    int64  `json:"budget" binding:"required"`
}

// DeleteRequest is the body of delete.json.
type DeleteRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// errorSubcategory is the error subcategory of the trips module.
const errorSubcategory = 71

// Module errors. Their messages are locale keys under "error." in src/locales.
var (
	ErrTripNotFound   = errs.NewNormalError(errorSubcategory, 0, http.StatusBadRequest, "trip not found")
	ErrTripNameInUse  = errs.NewNormalError(errorSubcategory, 1, http.StatusBadRequest, "trip name is already in use")
	ErrTripValues     = errs.NewNormalError(errorSubcategory, 2, http.StatusBadRequest, "trip values are invalid")
	ErrTripDatesOrder = errs.NewNormalError(errorSubcategory, 3, http.StatusBadRequest, "trip ends before it starts")
)

// normalize trims the name and checks the values.
func (r *SaveRequest) normalize() error {
	r.Name = strings.TrimSpace(r.Name)

	if r.Name == "" || utf8.RuneCountInString(r.Name) > MaxNameLength || r.Budget < 1 || r.Budget > MaxBudget {
		return ErrTripValues
	}

	start, startErr := time.Parse(time.DateOnly, r.StartDate)
	end, endErr := time.Parse(time.DateOnly, r.EndDate)

	if startErr != nil || endErr != nil {
		return ErrTripValues
	}

	if end.Before(start) {
		return ErrTripDatesOrder
	}

	return nil
}
