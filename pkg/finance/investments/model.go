// Package investments keeps what the owner bought (CDB, Tesouro, fund, FII and so on): each holding
// is a base account of the investment category plus its details. The owner notes it by hand; the
// app never ranks or recommends products (ADR-0041).
package investments

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// Holding types.
const (
	TypeCdb      = "cdb"
	TypeTreasury = "treasury"
	TypeLciLca   = "lci_lca"
	TypeFund     = "fund"
	TypeFii      = "fii"
	TypeEtf      = "etf"
	TypeOther    = "other"
)

// Indexers. RateBp is in basis points: 10000 = 100% of the CDI (cdi_percent); 100 = 1% a year
// over the IPCA (ipca_plus), over the Selic (selic) or in total (fixed).
const (
	IndexerNone       = "none"
	IndexerCdiPercent = "cdi_percent"
	IndexerIpcaPlus   = "ipca_plus"
	IndexerFixed      = "fixed"
	IndexerSelic      = "selic"
)

// Liquidity says when the money can leave.
const (
	LiquidityDaily      = "daily"
	LiquidityAtMaturity = "at_maturity"
	LiquidityUnknown    = "unknown"
)

// Event kinds.
const (
	EventOpening = "opening"
	EventDeposit = "deposit"
	EventRedeem  = "redeem"
	EventValue   = "value"
)

// Limits.
const (
	MaxRateBp = 100000
	// QuantityScale is the fixed point of Holding.QuantityMicro.
	QuantityScale    int64 = 1_000_000
	MaxQuantityMicro int64 = 1_000_000_000 * QuantityScale
	MaxAmount              = savings.MaxAmount
	// maxNameLength is the limit of the name of a base account.
	maxNameLength        = 64
	maxInstitutionLength = 64
	// keepQuantity is the quantity of a modification that does not send one.
	keepQuantity int64 = -1
)

// Details are the fields of a holding the owner can edit, besides its name.
type Details struct {
	Type        string `xorm:"'holding_type' VARCHAR(16) NOT NULL" json:"type"`
	Institution string `xorm:"VARCHAR(64) NOT NULL" json:"institution"`
	Indexer     string `xorm:"VARCHAR(16) NOT NULL" json:"indexer"`
	RateBp      int    `xorm:"NOT NULL" json:"rateBp"`
	// MaturityDate is "YYYY-MM-DD", "" when there is none.
	MaturityDate string `xorm:"VARCHAR(10) NOT NULL" json:"maturityDate"`
	Liquidity    string `xorm:"VARCHAR(16) NOT NULL" json:"liquidity"`
	// QuantityMicro is the number of quotas a FII or ETF holds now in millionths, 0 when not
	// informed (or when everything was sold).
	QuantityMicro int64 `xorm:"NOT NULL" json:"quantityMicro"`
}

// Holding is the metadata of a base account that holds an investment.
type Holding struct {
	AccountId int64 `xorm:"PK" json:"accountId,string"`
	Uid       int64 `xorm:"NOT NULL" json:"-"`
	Details   `xorm:"extends"`
	// InvestedKnown is false when the holding was noted with only its value of that day: what was
	// invested and the result then count from that day.
	InvestedKnown bool `xorm:"NOT NULL" json:"investedKnown"`
	// MaturitySeen is the dismissed maturity notice (see noticeKey).
	MaturitySeen    string `xorm:"VARCHAR(16) NOT NULL" json:"-"`
	CreatedUnixTime int64  `json:"createdUnixTime"`
	UpdatedUnixTime int64  `json:"-"`
}

// TableName returns the database table name.
func (Holding) TableName() string { return "finance_investment_holdings" }

// Event is one thing the owner did with a holding through the module.
type Event struct {
	EventId   int64  `xorm:"PK" json:"id,string"`
	Uid       int64  `xorm:"NOT NULL" json:"-"`
	AccountId int64  `xorm:"NOT NULL" json:"accountId,string"`
	Kind      string `xorm:"VARCHAR(16) NOT NULL" json:"kind"`
	// Amount is positive for openings, deposits and redemptions; for a value confirmation it is the
	// signed yield (or loss).
	Amount int64 `xorm:"NOT NULL" json:"amount"`
	// External is money that did not move between two accounts of the app, so the ledger has no
	// transfer for it and the invested principal reads it from here.
	External bool `xorm:"NOT NULL" json:"external"`
	// QuantityMicro is the quotas bought or sold, 0 when not informed.
	QuantityMicro int64 `xorm:"NOT NULL" json:"quantityMicro"`
	// Priced says the trade moved a known quantity, so it set the value from its price and, on a
	// sale, removed CostAmount from the invested principal instead of Amount (ADR-0046).
	Priced     bool  `xorm:"NOT NULL" json:"priced"`
	CostAmount int64 `xorm:"NOT NULL" json:"costAmount"`
	// RevaluedAmount is what a priced trade changed the value of the position before the money
	// moved. It is set on priced trades only; nil on one recorded before the column existed.
	RevaluedAmount  *int64 `json:"-"`
	TransactionId   int64  `xorm:"NOT NULL" json:"transactionId,string"`
	UnixTime        int64  `xorm:"NOT NULL" json:"unixTime"`
	CreatedUnixTime int64  `json:"createdUnixTime"`
}

// TableName returns the database table name.
func (Event) TableName() string { return "finance_investment_events" }

// normalize applies the defaults and trims the texts.
func (d Details) normalize() Details {
	d.Institution = strings.TrimSpace(d.Institution)
	if d.Indexer == "" {
		d.Indexer = IndexerNone
	}
	if d.Liquidity == "" {
		d.Liquidity = LiquidityUnknown
	}

	return d
}

// Validate checks the details.
func (d Details) Validate() error {
	switch d.Type {
	case TypeCdb, TypeTreasury, TypeLciLca, TypeFund, TypeFii, TypeEtf, TypeOther:
	default:
		return errInvalid("type must be cdb, treasury, lci_lca, fund, fii, etf or other")
	}
	if utf8.RuneCountInString(d.Institution) > maxInstitutionLength {
		return errInvalid("institution is too long")
	}
	if d.RateBp < 0 || d.RateBp > MaxRateBp {
		return errInvalid("rateBp is out of range")
	}
	switch d.Indexer {
	case IndexerNone:
		if d.RateBp != 0 {
			return errInvalid("rateBp must be zero without an indexer")
		}
	case IndexerCdiPercent, IndexerFixed:
		if d.RateBp == 0 {
			return errInvalid("rateBp is required")
		}
	case IndexerIpcaPlus, IndexerSelic:
	default:
		return errInvalid("indexer must be none, cdi_percent, ipca_plus, fixed or selic")
	}
	if d.MaturityDate != "" {
		if _, err := time.Parse(taxrules.DateLayout, d.MaturityDate); err != nil {
			return errInvalid("maturityDate is invalid")
		}
	}
	switch d.Liquidity {
	case LiquidityDaily, LiquidityAtMaturity, LiquidityUnknown:
	default:
		return errInvalid("liquidity must be daily, at_maturity or unknown")
	}
	if d.QuantityMicro < 0 || d.QuantityMicro > MaxQuantityMicro {
		return errInvalid("quantityMicro is out of range")
	}
	if d.QuantityMicro != 0 && !d.holdsQuotas() {
		return errInvalid("quantityMicro only applies to fii and etf")
	}

	return nil
}

// holdsQuotas says the holding is counted in quotas, so it may have a quantity.
func (d Details) holdsQuotas() bool { return d.Type == TypeFii || d.Type == TypeEtf }

// WithdrawableWithinADay says the money of the holding can leave by today ("YYYY-MM-DD") plus one
// day. A FII or ETF never counts: its price changes until it is sold. Without daily liquidity only
// a maturity date already reached frees the money.
func (d Details) WithdrawableWithinADay(today string) bool {
	if d.holdsQuotas() {
		return false
	}

	return d.Liquidity == LiquidityDaily || (d.MaturityDate != "" && d.MaturityDate <= today)
}

type validationError string

func (e validationError) Error() string { return "investments: " + string(e) }

func errInvalid(msg string) error { return validationError(msg) }
