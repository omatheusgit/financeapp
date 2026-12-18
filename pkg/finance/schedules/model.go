// Package schedules adds per-month overrides to the base scheduled transactions (issue #77).
//
// A scheduled template (for example a monthly salary) keeps its normal behaviour. The owner can
// skip one month or change the amount of one month; the month after comes back to the template.
// The package also records each occurrence created from a template, with a unique key, so the
// scheduled transaction job never creates the same occurrence twice.
package schedules

import (
	"errors"
	"time"
)

// Override actions.
const (
	ActionSkip   = "skip"
	ActionAmount = "amount"
)

// Occurrence statuses.
const (
	OccurrenceCreated = "created"
	OccurrenceSkipped = "skipped"
)

// Override changes one month of one scheduled template.
type Override struct {
	OverrideId      int64  `xorm:"PK" json:"id,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	TemplateId      int64  `xorm:"UNIQUE(UQE_finance_schedule_override_period) NOT NULL" json:"templateId,string"`
	ReferenceYear   int    `xorm:"UNIQUE(UQE_finance_schedule_override_period) NOT NULL" json:"year"`
	ReferenceMonth  int    `xorm:"UNIQUE(UQE_finance_schedule_override_period) NOT NULL" json:"month"`
	Action          string `xorm:"VARCHAR(16) NOT NULL" json:"action"`
	Amount          int64  `xorm:"NOT NULL" json:"amount"`
	CreatedUnixTime int64  `json:"-"`
	UpdatedUnixTime int64  `json:"-"`
}

// TableName returns the database table name.
func (Override) TableName() string { return "finance_schedule_override" }

// Occurrence records that a template reached its scheduled date, and what happened.
// The unique key (template_id, year, month, day) keeps the job idempotent.
type Occurrence struct {
	OccurrenceId    int64  `xorm:"PK"`
	Uid             int64  `xorm:"NOT NULL"`
	TemplateId      int64  `xorm:"UNIQUE(UQE_finance_schedule_occurrence_date) NOT NULL"`
	ReferenceYear   int    `xorm:"UNIQUE(UQE_finance_schedule_occurrence_date) NOT NULL"`
	ReferenceMonth  int    `xorm:"UNIQUE(UQE_finance_schedule_occurrence_date) NOT NULL"`
	ReferenceDay    int    `xorm:"UNIQUE(UQE_finance_schedule_occurrence_date) NOT NULL"`
	Status          string `xorm:"VARCHAR(16) NOT NULL"`
	Amount          int64  `xorm:"NOT NULL"`
	TransactionId   int64  `xorm:"NOT NULL"`
	CreatedUnixTime int64
}

// TableName returns the database table name.
func (Occurrence) TableName() string { return "finance_schedule_occurrence" }

// Errors returned by validation.
var (
	ErrInvalidOverride  = errors.New("schedules: invalid override")
	ErrTemplateNotFound = errors.New("schedules: scheduled template not found")
	ErrNotMonthly       = errors.New("schedules: only monthly scheduled income or expense can have a month override")
)

// Validate checks the override fields that do not depend on the database.
func (o *Override) Validate() error {
	if o.Uid <= 0 || o.TemplateId <= 0 {
		return ErrInvalidOverride
	}

	if o.ReferenceYear < 2000 || o.ReferenceYear > 9999 || o.ReferenceMonth < 1 || o.ReferenceMonth > 12 {
		return ErrInvalidOverride
	}

	switch o.Action {
	case ActionSkip:
		if o.Amount != 0 {
			return ErrInvalidOverride
		}
	case ActionAmount:
		if o.Amount <= 0 {
			return ErrInvalidOverride
		}
	default:
		return ErrInvalidOverride
	}

	return nil
}

// Decision is what the job does with one occurrence.
type Decision struct {
	Create bool
	Amount int64
}

// Decide applies an optional override to the template amount. A nil override keeps the template.
func Decide(templateAmount int64, override *Override) Decision {
	if override == nil {
		return Decision{Create: true, Amount: templateAmount}
	}

	switch override.Action {
	case ActionSkip:
		return Decision{Create: false}
	case ActionAmount:
		return Decision{Create: true, Amount: override.Amount}
	default:
		return Decision{Create: true, Amount: templateAmount}
	}
}

// LocalDate returns the calendar date of a unix time at a UTC offset in minutes.
func LocalDate(unixTime int64, utcOffsetMinutes int16) (year, month, day int) {
	t := time.Unix(unixTime, 0).In(time.FixedZone("schedule", int(utcOffsetMinutes)*60))
	return t.Year(), int(t.Month()), t.Day()
}
