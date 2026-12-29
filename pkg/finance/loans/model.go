// Package loans keeps the money other people owe the user ("Fiado" on screen): money lent, a
// purchase made for someone else, or a sale still to be paid.
//
// Ledger rules (owner decision, docs/adr): money lent is an expense tagged thirdparty.TagName and
// what comes back of it is an income with the same tag, so neither counts as the user's spending or
// income. Interest and the payments of a sale are ordinary income. Owed money is never part of
// safe-to-spend or net worth.
package loans

// Kinds of loan.
const (
	KindLoan = "loan"
	KindSale = "sale"
)

// Stored statuses.
const (
	StatusOpen       = "open"
	StatusWrittenOff = "written_off"
)

// How the interest set on a loan was given.
const (
	InterestNone    = "none"
	InterestMonthly = "monthly"
	InterestYearly  = "yearly"
	InterestTotal   = "total"
)

// Kinds of event.
const (
	EventPayment  = "payment"
	EventInterest = "interest"
)

// Limits. MaxAmount is the largest amount of a base transaction.
const (
	MaxAmount            = int64(99999999999)
	MaxCount             = 60
	MaxRateBp            = 100000
	MaxPersonLength      = 64
	MaxDescriptionLength = 200
)

// Loan is one debt someone has with the user. Amounts are in centavos.
type Loan struct {
	LoanId              int64  `xorm:"PK" json:"id,string"`
	Uid                 int64  `xorm:"NOT NULL" json:"-"`
	Deleted             bool   `xorm:"NOT NULL" json:"-"`
	Person              string `xorm:"VARCHAR(64) NOT NULL" json:"person"`
	Description         string `xorm:"VARCHAR(200) NOT NULL" json:"description"`
	Kind                string `xorm:"VARCHAR(8) NOT NULL" json:"kind"`
	PrincipalAmount     int64  `xorm:"NOT NULL" json:"principalAmount"`
	InterestAmount      int64  `xorm:"NOT NULL" json:"interestAmount"`
	InterestMode        string `xorm:"VARCHAR(8) NOT NULL" json:"interestMode"`
	InterestRateBp      int    `xorm:"NOT NULL" json:"interestRateBp"`
	InstallmentCount    int    `xorm:"NOT NULL" json:"count"`
	DueDay              int    `xorm:"NOT NULL" json:"dueDay"`
	FirstDueYear        int    `xorm:"NOT NULL" json:"firstDueYear"`
	FirstDueMonth       int    `xorm:"NOT NULL" json:"firstDueMonth"`
	SourceTransactionId int64  `xorm:"NOT NULL" json:"sourceTransactionId,string"`
	SourcePlanId        int64  `xorm:"NOT NULL" json:"sourcePlanId,string"`
	SourceAccountId     int64  `xorm:"NOT NULL" json:"sourceAccountId,string"`
	Status              string `xorm:"VARCHAR(16) NOT NULL" json:"status"`
	WrittenOffAmount    int64  `xorm:"NOT NULL" json:"writtenOffAmount"`
	WrittenOffUnixTime  int64  `xorm:"NOT NULL" json:"writtenOffUnixTime"`
	Version             int    `xorm:"NOT NULL" json:"-"`
	CreatedUnixTime     int64  `json:"createdUnixTime"`
	UpdatedUnixTime     int64  `json:"-"`
}

// TableName returns the database table name.
func (Loan) TableName() string { return "finance_loan" }

// Event is a payment received or extra interest added to a loan.
type Event struct {
	EventId                int64  `xorm:"PK" json:"id,string"`
	Uid                    int64  `xorm:"NOT NULL" json:"-"`
	LoanId                 int64  `xorm:"NOT NULL" json:"-"`
	Kind                   string `xorm:"VARCHAR(8) NOT NULL" json:"kind"`
	Amount                 int64  `xorm:"NOT NULL" json:"amount"`
	PrincipalPart          int64  `xorm:"NOT NULL" json:"principalPart"`
	InterestPart           int64  `xorm:"NOT NULL" json:"interestPart"`
	AccountId              int64  `xorm:"NOT NULL" json:"accountId,string"`
	EventUnixTime          int64  `xorm:"NOT NULL" json:"time"`
	PrincipalTransactionId int64  `xorm:"NOT NULL" json:"principalTransactionId,string"`
	InterestTransactionId  int64  `xorm:"NOT NULL" json:"interestTransactionId,string"`
	CreatedUnixTime        int64  `json:"-"`
}

// TableName returns the database table name.
func (Event) TableName() string { return "finance_loan_event" }

// Split is the part of an expense that became its own tagged entry, because only that part is
// someone else's. TransactionId keeps the user's share.
type Split struct {
	PartTransactionId int64 `xorm:"PK"`
	Uid               int64 `xorm:"NOT NULL"`
	TransactionId     int64 `xorm:"NOT NULL"`
	LoanId            int64 `xorm:"NOT NULL"`
	CreatedUnixTime   int64
}

// TableName returns the database table name.
func (Split) TableName() string { return "finance_loan_split" }
