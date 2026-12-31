// Package rates keeps official interest rates from the Central Bank of Brazil (SGS API) in the
// database. A job fetches new values once a day; screens read only the database, never the API.
// When the API is down, the last stored value keeps being used, with its date.
package rates

import (
	"strings"
	"time"
)

// Series codes of the SGS API (https://dadosabertos.bcb.gov.br).
const (
	// SeriesCdiDaily is the CDI rate of each business day, in percent per day (series 12). It has
	// business days only, so it is also the business day calendar.
	SeriesCdiDaily = 12
	// SeriesIpcaMonthly is the IPCA (consumer inflation, IBGE) of each month, in percent for the
	// month (series 433). It is dated the first day of its month and can be negative.
	SeriesIpcaMonthly = 433
	// SeriesSavings is what a poupança deposit of the rule in force since 04/05/2012 yields in the
	// month that starts on each date, in percent (series 195): TR plus 0.5% a month, or plus 70% of
	// the Selic when it is at 8.5% a year or less (Lei 8.177/1991, art. 12; Lei 12.703/2012).
	SeriesSavings = 195
	// SeriesSelicTarget is the Selic target set by the Copom, in percent a year (series 432). It has
	// a value for every calendar day.
	SeriesSelicTarget = 432
)

// Scale is the fixed-point scale of stored values: ValueE8 = percent * 10^8. CDI daily values
// have 6 to 8 decimals ("0.055131").
const Scale = 100_000_000

// DateLayout is the layout of RateDate.
const DateLayout = "2006-01-02"

// Rate is the value of a series on one date.
type Rate struct {
	Series          int    `xorm:"PK" json:"series"`
	RateDate        string `xorm:"PK VARCHAR(10)" json:"date"`
	ValueE8         int64  `xorm:"NOT NULL" json:"valueE8"`
	FetchedUnixTime int64  `xorm:"NOT NULL" json:"-"`
}

// TableName returns the database table name.
func (Rate) TableName() string { return "finance_rate" }

// Date returns the rate date at midnight UTC.
func (r Rate) Date() time.Time {
	t, _ := time.Parse(DateLayout, r.RateDate)
	return t
}

// ParseValue converts a decimal string from the API ("0.055131", "13,65") to percent * 10^8.
// It rejects negative numbers, more than 8 decimals and anything that is not a plain decimal.
func ParseValue(s string) (int64, bool) {
	s = strings.TrimSpace(strings.Replace(s, ",", ".", 1))
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(whole) > 6 || len(frac) > 8 {
		return 0, false
	}

	var v int64
	for _, ch := range whole + frac + strings.Repeat("0", 8-len(frac)) {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		v = v*10 + int64(ch-'0')
	}

	return v, true
}

// ParseDate converts an API date ("02/01/2025") to RateDate format ("2025-01-02").
func ParseDate(s string) (string, bool) {
	t, err := time.Parse("02/01/2006", strings.TrimSpace(s))
	if err != nil {
		return "", false
	}

	return t.Format(DateLayout), true
}

// ParseSignedValue is ParseValue for series that can be negative (the IPCA of a month with
// deflation is "-0.29"): an optional leading minus, then the same plain decimal.
func ParseSignedValue(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if neg := strings.HasPrefix(s, "-"); neg {
		v, ok := ParseValue(strings.TrimPrefix(s, "-"))
		return -v, ok
	}

	return ParseValue(s)
}
