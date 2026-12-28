// Package savings implements savings boxes ("caixinhas"): a base account with yield settings, the
// deposits that went into it (each with its date) and value checks, where the owner types the
// value the bank shows and confirms what the difference was (yield, deposit or withdrawal).
package savings

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// Yield kinds. yield_rate_bp is in basis points: 10000 = 100% of CDI (cdi_percent) or 100% a year
// (fixed_rate).
const (
	YieldNone       = "none"
	YieldCdiPercent = "cdi_percent"
	YieldFixedRate  = "fixed_rate"
)

// Tax kinds. They decide which IOF and income tax rules apply to a redemption.
const (
	// TaxIrRegressive: CDB, RDB, Tesouro Direto and similar (IOF table, IR 22.5% to 15%).
	TaxIrRegressive = "ir_regressive"
	// TaxExempt: poupança (no IOF, no IR for individuals).
	TaxExempt = "exempt"
	// TaxLci: LCI and LIG (IR depends on the issue date, Lei 15.588/2026).
	TaxLci = "lci"
	// TaxLca: LCA, CRA and CRI (IR as LCI; IOF rate zero, Decreto 6.306/2007 art. 32 §2 V and VI).
	TaxLca = "lca"
)

// Asset classes group boxes the way the spreadsheet "Investimento" tab does. The default is reserve.
const (
	ClassReserve        = "reserve"
	ClassFixedIncome    = "fixed_income"
	ClassVariableIncome = "variable_income"
)

// Redeem rules: when the money of a box can leave. Unknown is the default: the app never assumes it.
const (
	RedeemUnknown = "unknown"
	// RedeemDaily: daily liquidity, any deposit can leave at any time.
	RedeemDaily = "daily"
	// RedeemGrace: each deposit can leave GraceDays days after it was made.
	RedeemGrace = "grace"
	// RedeemMaturity: everything leaves only on MaturityDate.
	RedeemMaturity = "maturity"
)

// Check kinds: what the owner said the difference between the typed and the recorded value was.
const (
	CheckNone       = "none"
	CheckYield      = "yield"
	CheckDeposit    = "deposit"
	CheckWithdrawal = "withdrawal"
	// CheckOpening is only a Writer kind (never a valid check kind): the balance modification
	// transaction created with a box that already had money when the owner started using the app.
	CheckOpening = "opening"
)

// Limits of the settings.
const (
	MaxYieldRateBp   = 100000 // 1000% of CDI or 1000% a year
	MaxLiquidityDays = 3650
	// MaxAmount caps typed values (100 billion reais in centavos) so the math cannot overflow.
	MaxAmount int64 = 10_000_000_000_000
)

// Box is the yield setup of a base account used as a savings box.
type Box struct {
	AccountId       int64  `xorm:"PK" json:"accountId,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	YieldKind       string `xorm:"VARCHAR(16) NOT NULL" json:"yieldKind"`
	YieldRateBp     int    `xorm:"NOT NULL" json:"yieldRateBp"`
	TaxKind         string `xorm:"VARCHAR(16) NOT NULL" json:"taxKind"`
	AssetClass      string `xorm:"VARCHAR(16) NOT NULL" json:"assetClass"`
	LiquidityDays   int    `xorm:"NOT NULL" json:"liquidityDays"`
	GoalId          int64  `xorm:"NOT NULL" json:"goalId,string"`
	RedeemRule      string `xorm:"VARCHAR(16) NOT NULL" json:"redeemRule"`
	GraceDays       int    `xorm:"NOT NULL" json:"graceDays"`
	MaturityDate    string `xorm:"VARCHAR(10) NOT NULL" json:"maturityDate"`
	CreatedUnixTime int64  `json:"createdUnixTime"`
	UpdatedUnixTime int64  `json:"-"`
	// ParentAccountId is the account the money of the box came out of and goes back to, 0 when
	// the box has none.
	ParentAccountId int64 `xorm:"NOT NULL" json:"parentAccountId,string"`
}

// TableName returns the database table name.
func (Box) TableName() string { return "finance_savings_box" }

// Check is one value check of a box: the value the owner typed, the balance the app had, the
// value it expected, and what the owner confirmed the difference was. TransactionId is the base
// transaction created for it (0 for CheckNone).
type Check struct {
	CheckId         int64  `xorm:"PK" json:"id,string"`
	Uid             int64  `xorm:"NOT NULL" json:"-"`
	AccountId       int64  `xorm:"NOT NULL" json:"accountId,string"`
	CheckedUnixTime int64  `xorm:"NOT NULL" json:"checkedUnixTime"`
	TypedValue      int64  `xorm:"NOT NULL" json:"typedValue"`
	RecordedBalance int64  `xorm:"NOT NULL" json:"recordedBalance"`
	ExpectedValue   int64  `xorm:"NOT NULL" json:"expectedValue"`
	Kind            string `xorm:"VARCHAR(16) NOT NULL" json:"kind"`
	Amount          int64  `xorm:"NOT NULL" json:"amount"`
	TransactionId   int64  `xorm:"NOT NULL" json:"transactionId,string"`
	CreatedUnixTime int64  `json:"createdUnixTime"`
}

// TableName returns the database table name.
func (Check) TableName() string { return "finance_savings_check" }

// IsValidYieldKind reports whether s is a known yield kind.
func IsValidYieldKind(s string) bool {
	return s == YieldNone || s == YieldCdiPercent || s == YieldFixedRate
}

// IsValidTaxKind reports whether s is a known tax kind.
func IsValidTaxKind(s string) bool {
	return s == TaxIrRegressive || s == TaxExempt || s == TaxLci || s == TaxLca
}

// IsValidAssetClass reports whether s is a known asset class.
func IsValidAssetClass(s string) bool {
	return s == ClassReserve || s == ClassFixedIncome || s == ClassVariableIncome
}

// Validate checks the settings that do not depend on the database.
func (b *Box) Validate() error {
	if !IsValidYieldKind(b.YieldKind) {
		return errInvalid("yieldKind must be none, cdi_percent or fixed_rate")
	}
	if b.YieldRateBp < 0 || b.YieldRateBp > MaxYieldRateBp {
		return errInvalid("yieldRateBp is out of range")
	}
	if b.YieldKind == YieldNone && b.YieldRateBp != 0 {
		return errInvalid("yieldRateBp must be zero when the box does not yield")
	}
	if b.YieldKind != YieldNone && b.YieldRateBp == 0 {
		return errInvalid("yieldRateBp is required")
	}
	if !IsValidTaxKind(b.TaxKind) {
		return errInvalid("taxKind must be ir_regressive, exempt, lci or lca")
	}
	if !IsValidAssetClass(b.AssetClass) {
		return errInvalid("assetClass must be reserve, fixed_income or variable_income")
	}
	if b.LiquidityDays < 0 || b.LiquidityDays > MaxLiquidityDays {
		return errInvalid("liquidityDays is out of range")
	}
	switch b.RedeemRule {
	case "", RedeemUnknown, RedeemDaily:
	case RedeemGrace:
		if b.GraceDays < 1 || b.GraceDays > MaxLiquidityDays {
			return errInvalid("graceDays is out of range")
		}
	case RedeemMaturity:
		if _, err := time.Parse(taxrules.DateLayout, b.MaturityDate); err != nil {
			return errInvalid("maturityDate is required")
		}
	default:
		return errInvalid("redeemRule must be unknown, daily, grace or maturity")
	}
	if b.GoalId < 0 {
		return errInvalid("goalId is invalid")
	}

	return nil
}

type validationError string

func (e validationError) Error() string { return "savings: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }
