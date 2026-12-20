package installments

import "time"

// Plan is an installment purchase, such as "fridge, 3599.00 in 18x, 10 already paid".
type Plan struct {
	PlanId            int64  `xorm:"PK" json:"id,string"`
	Uid               int64  `xorm:"INDEX(IDX_finance_installment_plan_uid_deleted) NOT NULL" json:"-"`
	Deleted           bool   `xorm:"INDEX(IDX_finance_installment_plan_uid_deleted) NOT NULL" json:"-"`
	Description       string `xorm:"VARCHAR(255) NOT NULL" json:"description"`
	TotalAmount       int64  `xorm:"NOT NULL" json:"totalAmount"`
	Count             int    `xorm:"NOT NULL" json:"count"`
	AlreadyPaid       int    `xorm:"NOT NULL" json:"alreadyPaid"`
	AccountId         int64  `xorm:"NOT NULL" json:"accountId,string"`
	CategoryId        int64  `xorm:"NOT NULL" json:"categoryId,string"`
	GoalId            int64  `xorm:"NOT NULL" json:"goalId,string"`
	GoalName          string `xorm:"VARCHAR(255) NOT NULL" json:"goalName"`
	NextDueYear       int    `xorm:"NOT NULL" json:"nextDueYear"`
	NextDueMonth      int    `xorm:"NOT NULL" json:"nextDueMonth"`
	DueDay            int    `xorm:"NOT NULL" json:"dueDay"`
	TimezoneUtcOffset int16  `xorm:"NOT NULL" json:"timezoneUtcOffset"`
	CreatedUnixTime   int64  `json:"-"`
	UpdatedUnixTime   int64  `json:"-"`
}

// TableName returns the database table name.
func (Plan) TableName() string { return "finance_installment_plan" }

// Entry records that installment Number of a plan was created as a transaction.
// The unique key on (plan_id, number) makes generation idempotent.
type Entry struct {
	EntryId         int64 `xorm:"PK"`
	Uid             int64 `xorm:"INDEX NOT NULL"`
	PlanId          int64 `xorm:"UNIQUE(UQE_finance_installment_entry_plan_number) NOT NULL"`
	Number          int   `xorm:"UNIQUE(UQE_finance_installment_entry_plan_number) NOT NULL"`
	Amount          int64 `xorm:"NOT NULL"`
	DueUnixTime     int64 `xorm:"NOT NULL"`
	TransactionId   int64 `xorm:"NOT NULL"`
	CreatedUnixTime int64
}

// TableName returns the database table name.
func (Entry) TableName() string { return "finance_installment_entry" }

// Validate checks the plan fields that do not depend on the database.
// MaxDescriptionLength leaves room for the " NNN/NNN" suffix in the 255-character transaction comment.
const MaxDescriptionLength = 245

func (p *Plan) Validate() error {
	if _, err := Split(p.TotalAmount, p.Count); err != nil {
		return err
	}

	if p.AlreadyPaid < 0 || p.AlreadyPaid > p.Count {
		return errInvalid("alreadyPaid must be between 0 and count")
	}

	if p.NextDueMonth < 1 || p.NextDueMonth > 12 || p.NextDueYear < 2000 {
		return errInvalid("next due month or year is invalid")
	}

	if p.DueDay < 1 || p.DueDay > 31 {
		return errInvalid("dueDay must be between 1 and 31")
	}

	if len([]rune(p.Description)) > MaxDescriptionLength {
		return errInvalid("description is too long")
	}

	if p.TimezoneUtcOffset < -720 || p.TimezoneUtcOffset > 840 {
		return errInvalid("timezoneUtcOffset must be between -720 and 840 minutes")
	}

	if p.GoalId < 0 {
		return errInvalid("goalId is invalid")
	}

	if p.AccountId <= 0 || p.CategoryId <= 0 {
		return errInvalid("accountId and categoryId are required")
	}

	return nil
}

// DueDate returns the due date of installment number n (1-based), in the plan's time zone.
// The day is clamped to the last day of short months (31 -> 28/29/30).
func (p *Plan) DueDate(n int) time.Time {
	loc := time.FixedZone("plan", int(p.TimezoneUtcOffset)*60)
	offset := n - (p.AlreadyPaid + 1)
	first := time.Date(p.NextDueYear, time.Month(p.NextDueMonth), 1, 12, 0, 0, 0, loc).AddDate(0, offset, 0)
	lastDay := first.AddDate(0, 1, -1).Day()

	day := p.DueDay
	if day > lastDay {
		day = lastDay
	}

	return time.Date(first.Year(), first.Month(), day, 12, 0, 0, 0, loc)
}

type validationError string

func (e validationError) Error() string { return "installments: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }
