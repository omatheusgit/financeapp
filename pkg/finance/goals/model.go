// Package goals implements savings goals ("metas"): a target amount, the money already saved before
// the app, and contributions that link existing ledger transactions to the goal.
package goals

import (
	"regexp"
	"strings"
	"time"
)

// Goal statuses. A goal is never moved to done automatically; the user does it.
const (
	StatusActive   = "active"
	StatusDone     = "done"
	StatusArchived = "archived"
)

// MaxAmount caps money fields (100 billion reais in centavos) so progress math cannot overflow int64.
const MaxAmount int64 = 10_000_000_000_000

// MaxNameLength is the length of the name column.
const MaxNameLength = 255

// Target dates outside this range are rejected (2000-01-01 to 2200-01-01 UTC).
const (
	minTargetUnixTime int64 = 946684800
	maxTargetUnixTime int64 = 7258118400
)

// Goal is a savings goal, such as "trip, 8000.00 by December, 1500.00 already saved".
type Goal struct {
	GoalId         int64  `xorm:"PK" json:"id,string"`
	Uid            int64  `xorm:"NOT NULL" json:"-"`
	Deleted        bool   `xorm:"NOT NULL" json:"-"`
	Name           string `xorm:"VARCHAR(255) NOT NULL" json:"name"`
	Icon           int64  `xorm:"NOT NULL" json:"icon,string"`
	Color          string `xorm:"VARCHAR(6) NOT NULL" json:"color"`
	TargetAmount   int64  `xorm:"NOT NULL" json:"targetAmount"`
	InitialAmount  int64  `xorm:"NOT NULL" json:"initialAmount"`
	TargetUnixTime int64  `xorm:"NOT NULL" json:"targetUnixTime"`
	SeparateMoney  bool   `xorm:"NOT NULL" json:"-"`
	AccountId      int64  `xorm:"NOT NULL" json:"accountId,string"`
	Status         string `xorm:"VARCHAR(16) NOT NULL" json:"status"`
	// WholeJar says the goal owns the savings box in AccountId: its progress is the box value.
	WholeJar        bool  `xorm:"NOT NULL" json:"wholeJar"`
	LinkedAmount    int64 `xorm:"NOT NULL" json:"-"`
	LinkedUnixTime  int64 `xorm:"NOT NULL" json:"-"`
	DisplayOrder    int   `xorm:"NOT NULL" json:"displayOrder"`
	CreatedUnixTime int64 `json:"createdUnixTime"`
	UpdatedUnixTime int64 `json:"-"`
	DeletedUnixTime int64 `json:"-"`
}

// TableName returns the database table name.
func (Goal) TableName() string { return "finance_goal" }

// Contribution adds money to a goal or withdraws it. It points to the account that holds the money
// (AccountId), to a ledger transaction (TransactionId), or both. A positive amount adds to the goal,
// a negative amount withdraws from it. A transaction counts toward at most one goal
// (partial unique key on uid, transaction_id where transaction_id > 0); TransactionId 0 means
// an account-only contribution.
type Contribution struct {
	ContributionId  int64 `xorm:"PK" json:"id,string"`
	Uid             int64 `xorm:"NOT NULL" json:"-"`
	GoalId          int64 `xorm:"NOT NULL" json:"goalId,string"`
	TransactionId   int64 `xorm:"NOT NULL" json:"transactionId,string"`
	AccountId       int64 `xorm:"NOT NULL" json:"accountId,string"`
	Amount          int64 `xorm:"NOT NULL" json:"amount"`
	CreatedUnixTime int64 `json:"createdUnixTime"`
}

// TableName returns the database table name.
func (Contribution) TableName() string { return "finance_goal_contribution" }

var colorPattern = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// Validate checks the goal fields that do not depend on the database.
func (g *Goal) Validate() error {
	name := strings.TrimSpace(g.Name)
	if name == "" {
		return errInvalid("name is required")
	}
	if len([]rune(name)) > MaxNameLength {
		return errInvalid("name is too long")
	}

	if g.Icon < 0 {
		return errInvalid("icon is invalid")
	}

	if g.Color != "" && !colorPattern.MatchString(g.Color) {
		return errInvalid("color must be 6 hexadecimal digits")
	}

	if g.TargetAmount <= 0 || g.TargetAmount > MaxAmount {
		return errInvalid("targetAmount must be positive and at most the maximum amount")
	}

	if g.InitialAmount < 0 || g.InitialAmount > MaxAmount {
		return errInvalid("initialAmount must be between zero and the maximum amount")
	}

	if g.TargetUnixTime != 0 && (g.TargetUnixTime < minTargetUnixTime || g.TargetUnixTime > maxTargetUnixTime) {
		return errInvalid("targetUnixTime is out of range")
	}

	if g.AccountId < 0 {
		return errInvalid("accountId is invalid")
	}

	if !IsValidStatus(g.Status) {
		return errInvalid("status must be active, done or archived")
	}

	if g.DisplayOrder < 0 {
		return errInvalid("displayOrder must not be negative")
	}

	return nil
}

// IsValidStatus reports whether s is a known goal status.
func IsValidStatus(s string) bool {
	return s == StatusActive || s == StatusDone || s == StatusArchived
}

// TargetDate returns the goal's target date in loc, and false when the goal has no target date.
func (g *Goal) TargetDate(loc *time.Location) (time.Time, bool) {
	if g.TargetUnixTime == 0 {
		return time.Time{}, false
	}

	return time.Unix(g.TargetUnixTime, 0).In(loc), true
}

type validationError string

func (e validationError) Error() string { return "goals: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }
