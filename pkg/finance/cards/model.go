// Package cards keeps the closing and due day of each credit card account and the monthly
// statement (fatura) with its "Pago?" state. Tables come from the goose migrations (ADR-0003).
package cards

// Settings is the closing and due day of one credit card account.
type Settings struct {
	AccountId       int64 `xorm:"PK" json:"accountId,string"`
	Uid             int64 `xorm:"NOT NULL" json:"-"`
	ClosingDay      int   `xorm:"NOT NULL" json:"closingDay"`
	DueDay          int   `xorm:"NOT NULL" json:"dueDay"`
	CreatedUnixTime int64 `json:"-"`
	UpdatedUnixTime int64 `json:"-"`
}

// TableName returns the database table name.
func (Settings) TableName() string { return "finance_card_settings" }

// Statement status values. They are validated in Go, not with database CHECKs (ADR-0003).
const (
	StatusOpen   = "open"
	StatusClosed = "closed"
	StatusPaid   = "paid"
)

// Statement is the stored state of one card statement. The reference month is the month the
// statement is due. A row exists only once the statement was marked paid (or paid and unmarked);
// open and closed statements are computed on the fly.
type Statement struct {
	StatementId          int64  `xorm:"PK"`
	Uid                  int64  `xorm:"NOT NULL"`
	AccountId            int64  `xorm:"NOT NULL"`
	ReferenceYear        int    `xorm:"NOT NULL"`
	ReferenceMonth       int    `xorm:"NOT NULL"`
	ClosingUnixTime      int64  `xorm:"NOT NULL"`
	DueUnixTime          int64  `xorm:"NOT NULL"`
	Status               string `xorm:"VARCHAR(16) NOT NULL"`
	ClosedAmount         int64  `xorm:"NOT NULL"`
	PaidAmount           int64  `xorm:"NOT NULL"`
	PaidUnixTime         int64  `xorm:"NOT NULL"`
	PaymentTransactionId int64  `xorm:"NOT NULL"`
	// PaymentTransferCreated is true when the module created the payment transfer itself, so
	// unmarking the statement deletes it. A transfer linked by the user is never deleted.
	PaymentTransferCreated bool `xorm:"NOT NULL"`
	// DeclaredTotal is the total informed by the user (0: none); DeclaredAmount is the part not
	// detailed, held by the expense DeclaredTransactionId. Only SaveDeclared writes them.
	DeclaredTotal         int64 `xorm:"NOT NULL"`
	DeclaredAmount        int64 `xorm:"NOT NULL"`
	DeclaredTransactionId int64 `xorm:"NOT NULL"`
	CreatedUnixTime       int64
	UpdatedUnixTime       int64
}

// TableName returns the database table name.
func (Statement) TableName() string { return "finance_card_statement" }

type validationError string

func (e validationError) Error() string { return "cards: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }

// ValidateDays checks a closing and due day pair.
func ValidateDays(closingDay, dueDay int) error {
	if closingDay < 1 || closingDay > 31 {
		return errInvalid("closingDay must be between 1 and 31")
	}

	if dueDay < 1 || dueDay > 31 {
		return errInvalid("dueDay must be between 1 and 31")
	}

	if closingDay == dueDay {
		return errInvalid("closingDay and dueDay must differ")
	}

	return nil
}
