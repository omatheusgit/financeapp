// Package bills keeps fixed monthly bills (contas fixas: aluguel, internet) and their monthly
// occurrences with the "Pago?" flag. Tables come from the goose migrations (ADR-0003).
package bills

import (
	"time"
	"unicode/utf8"
)

// Bill is a fixed monthly bill.
type Bill struct {
	BillId          int64  `xorm:"PK" json:"id,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	Deleted         bool   `xorm:"NOT NULL" json:"-"`
	Name            string `xorm:"VARCHAR(255) NOT NULL" json:"name"`
	AccountId       int64  `xorm:"NOT NULL" json:"accountId,string"`
	CategoryId      int64  `xorm:"NOT NULL" json:"categoryId,string"`
	TemplateId      int64  `xorm:"NOT NULL" json:"-"`
	ExpectedAmount  int64  `xorm:"NOT NULL" json:"expectedAmount"`
	DueDay          int    `xorm:"NOT NULL" json:"dueDay"`
	StartYear       int    `xorm:"NOT NULL" json:"startYear"`
	StartMonth      int    `xorm:"NOT NULL" json:"startMonth"`
	EndYear         int    `xorm:"NOT NULL" json:"endYear"`
	EndMonth        int    `xorm:"NOT NULL" json:"endMonth"`
	Active          bool   `xorm:"NOT NULL" json:"active"`
	DisplayOrder    int    `xorm:"NOT NULL" json:"displayOrder"`
	CreatedUnixTime int64  `json:"-"`
	UpdatedUnixTime int64  `json:"-"`
	DeletedUnixTime int64  `json:"-"`
}

// TableName returns the database table name.
func (Bill) TableName() string { return "finance_recurring_bill" }

// Occurrence is a bill in one month. The unique key (bill_id, reference_year, reference_month)
// in the database makes generation idempotent.
type Occurrence struct {
	OccurrenceId    int64 `xorm:"PK"`
	Uid             int64 `xorm:"NOT NULL"`
	BillId          int64 `xorm:"NOT NULL"`
	ReferenceYear   int   `xorm:"NOT NULL"`
	ReferenceMonth  int   `xorm:"NOT NULL"`
	DueUnixTime     int64 `xorm:"NOT NULL"`
	ExpectedAmount  int64 `xorm:"NOT NULL"`
	Paid            bool  `xorm:"NOT NULL"`
	PaidAmount      int64 `xorm:"NOT NULL"`
	PaidUnixTime    int64 `xorm:"NOT NULL"`
	TransactionId   int64 `xorm:"NOT NULL"`
	CreatedUnixTime int64
	UpdatedUnixTime int64
}

// TableName returns the database table name.
func (Occurrence) TableName() string { return "finance_recurring_bill_occurrence" }

// MaxNameLength is the length of the name column.
const MaxNameLength = 255

type validationError string

func (e validationError) Error() string { return "bills: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }

func monthIndex(year, month int) int { return year*12 + month - 1 }

func validMonth(year, month int) bool {
	return year >= 2000 && year <= 9999 && month >= 1 && month <= 12
}

// Validate checks the bill fields that do not depend on the database.
func (b *Bill) Validate() error {
	if b.Name == "" || utf8.RuneCountInString(b.Name) > MaxNameLength {
		return errInvalid("name is required and must have at most 255 characters")
	}

	if b.ExpectedAmount < 0 {
		return errInvalid("expectedAmount must not be negative")
	}

	if b.DueDay < 1 || b.DueDay > 31 {
		return errInvalid("dueDay must be between 1 and 31")
	}

	if !validMonth(b.StartYear, b.StartMonth) {
		return errInvalid("start month is invalid")
	}

	if b.EndYear != 0 || b.EndMonth != 0 {
		if !validMonth(b.EndYear, b.EndMonth) {
			return errInvalid("end month is invalid")
		}

		if monthIndex(b.EndYear, b.EndMonth) < monthIndex(b.StartYear, b.StartMonth) {
			return errInvalid("end month is before start month")
		}
	}

	return nil
}

// ActiveIn reports whether the bill has an occurrence in year/month.
func (b *Bill) ActiveIn(year, month int) bool {
	if !b.Active || b.Deleted {
		return false
	}

	m := monthIndex(year, month)
	if m < monthIndex(b.StartYear, b.StartMonth) {
		return false
	}

	if b.EndYear != 0 && m > monthIndex(b.EndYear, b.EndMonth) {
		return false
	}

	return true
}

// DueDate returns the due date in year/month at 00:00 in loc. The day is clamped to the last
// day of short months (31 -> 28/29/30).
func DueDate(year, month, dueDay int, loc *time.Location) time.Time {
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	last := first.AddDate(0, 1, -1).Day()

	if dueDay > last {
		dueDay = last
	}

	return time.Date(year, time.Month(month), dueDay, 0, 0, 0, 0, loc)
}

// Overdue reports whether an unpaid occurrence due at dueUnixTime is late at now.
// The due day itself is not late.
func Overdue(paid bool, dueUnixTime int64, now time.Time, loc *time.Location) bool {
	if paid {
		return false
	}

	due := time.Unix(dueUnixTime, 0).In(loc)
	return !now.Before(due.AddDate(0, 0, 1))
}
