package investments

import (
	"context"
	"math"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// Official rates and the net yield calculator (issue #629). Both read what the rates job stored,
// never the Central Bank, and only do arithmetic on what the owner typed: no product is ranked or
// recommended (ADR-0041).

// MarketRates reads the stored official rates.
type MarketRates interface {
	LatestCdi(ctx context.Context) (*rates.Rate, error)
	LatestSelic(ctx context.Context) (*rates.Rate, error)
	LatestSavings(ctx context.Context) (*rates.Rate, error)
	LatestIpca(ctx context.Context) (*rates.Rate, error)
	MonthlyIpca(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
}

// Keys and periods of the official rates shown.
const (
	RateSelic   = "selic"   // percent a year
	RateCdi     = "cdi"     // percent a year
	RateIpca    = "ipca12m" // percent in the 12 months ending on the month of Date
	RateSavings = "savings" // percent in the month starting on Date
)

// OfficialRate is one rate with the date it refers to. ValueE8 is percent * 10^8.
type OfficialRate struct {
	Key     string `json:"key"`
	ValueE8 int64  `json:"valueE8"`
	Date    string `json:"date"`
}

// MarketView is the response of market.json. A rate not stored yet is left out.
type MarketView struct {
	Rates []OfficialRate `json:"rates"`
}

const (
	businessDaysPerYear = 252
	calendarDaysPerYear = 365
	ipcaMonths          = 12
)

// Limits of the calculator input.
const (
	maxCompareAmount = int64(10_000_000_000_00)
	maxCompareDays   = 3650
	maxCdiPercentBp  = 30000
)

// yearlyFromDaily compounds a daily CDI into percent a year over 252 business days. Rates are not
// money, so float64 is enough.
func yearlyFromDaily(dailyE8 int64) int64 {
	daily := float64(dailyE8) / rates.Scale / 100
	return int64(math.Round((math.Pow(1+daily, businessDaysPerYear) - 1) * 100 * rates.Scale))
}

// ipcaOfTwelveMonths accumulates the 12 months ending at latest; ok is false with a month missing.
func ipcaOfTwelveMonths(ctx context.Context, source MarketRates, latest *rates.Rate) (int64, bool, error) {
	months, err := source.MonthlyIpca(ctx, latest.Date().AddDate(0, 1-ipcaMonths, 0), latest.Date())
	if err != nil || len(months) != ipcaMonths {
		return 0, false, err
	}

	factor := 1.0
	for _, m := range months {
		factor *= 1 + float64(m.ValueE8)/rates.Scale/100
	}

	return int64(math.Round((factor - 1) * 100 * rates.Scale)), true, nil
}

// Market returns the stored official rates.
func Market(ctx context.Context, source MarketRates) (*MarketView, error) {
	view := &MarketView{Rates: []OfficialRate{}}
	add := func(key string, value int64, date string) {
		view.Rates = append(view.Rates, OfficialRate{Key: key, ValueE8: value, Date: date})
	}

	selic, err := source.LatestSelic(ctx)
	if err != nil {
		return nil, err
	}
	if selic != nil {
		add(RateSelic, selic.ValueE8, selic.RateDate)
	}

	cdi, err := source.LatestCdi(ctx)
	if err != nil {
		return nil, err
	}
	if cdi != nil {
		add(RateCdi, yearlyFromDaily(cdi.ValueE8), cdi.RateDate)
	}

	ipca, err := source.LatestIpca(ctx)
	if err != nil {
		return nil, err
	}
	if ipca != nil {
		value, ok, err := ipcaOfTwelveMonths(ctx, source, ipca)
		if err != nil {
			return nil, err
		}
		if ok {
			add(RateIpca, value, ipca.RateDate)
		}
	}

	savings, err := source.LatestSavings(ctx)
	if err != nil {
		return nil, err
	}
	if savings != nil {
		add(RateSavings, savings.ValueE8, savings.RateDate)
	}

	return view, nil
}

// CompareInput is what the owner typed: money in centavos, days until redemption and the percent
// of the CDI of each offer in basis points (10000 = 100%).
type CompareInput struct {
	Amount int64
	Days   int
	CdbBp  int
	LciBp  int
}

// Offer is what one offer leaves after IOF and income tax, in centavos.
type Offer struct {
	Gross      int64 `json:"gross"`
	Iof        int64 `json:"iof"`
	Ir         int64 `json:"ir"`
	IrRateBp   int   `json:"irRateBp"`
	IofPercent int   `json:"iofPercent"`
	// Yield is the gross yield minus both taxes.
	Yield int64 `json:"yield"`
	Total int64 `json:"total"`
}

// Comparison is the response of compare.json.
type Comparison struct {
	CdiYearE8 int64  `json:"cdiYearE8"`
	CdiDate   string `json:"cdiDate"`
	// IssueDate is the day both titles are taken as bought: the income tax of an LCI depends on it.
	IssueDate string `json:"issueDate"`
	Cdb       Offer  `json:"cdb"`
	Lci       Offer  `json:"lci"`
}

// grossYield is the yield of amount at bp of the daily CDI, compounded over the business days.
func grossYield(amount, dailyE8 int64, bp, businessDays int) int64 {
	const precision = 256
	daily := new(big.Float).SetPrec(precision).SetInt64(dailyE8)
	daily.Mul(daily, new(big.Float).SetPrec(precision).SetInt64(int64(bp)))
	daily.Quo(daily, new(big.Float).SetPrec(precision).SetInt64(rates.Scale*100*10000))
	factor := new(big.Float).SetPrec(precision).SetInt64(1)
	step := daily.Add(daily, factor)
	for range businessDays {
		factor.Mul(factor, step)
	}

	total := factor.Mul(factor, new(big.Float).SetPrec(precision).SetInt64(amount))
	total.Sub(total, new(big.Float).SetPrec(precision).SetInt64(amount))
	total.Add(total, big.NewFloat(0.5))
	gross, _ := total.Int64()
	return gross
}

func offer(product string, in CompareInput, bp int, dailyE8 int64, issue time.Time) Offer {
	// Future holidays are not known: business days are taken in the yearly proportion.
	businessDays := int(math.Round(float64(in.Days) * businessDaysPerYear / calendarDaysPerYear))
	gross := grossYield(in.Amount, dailyE8, bp, businessDays)
	tax := taxrules.Compute(product, issue, issue.AddDate(0, 0, in.Days), gross)
	yield := gross - tax.Iof - tax.Ir
	return Offer{Gross: gross, Iof: tax.Iof, Ir: tax.Ir, IrRateBp: tax.IrRateBp, IofPercent: tax.IofPercent,
		Yield: yield, Total: in.Amount + yield}
}

// Compare computes both offers bought today at the latest stored CDI, as if it did not change.
func Compare(ctx context.Context, source MarketRates, in CompareInput, today time.Time) (*Comparison, error) {
	if in.Amount < 1 || in.Amount > maxCompareAmount || in.Days < 1 || in.Days > maxCompareDays ||
		in.CdbBp < 1 || in.CdbBp > maxCdiPercentBp || in.LciBp < 1 || in.LciBp > maxCdiPercentBp {
		return nil, errs.ErrParameterInvalid
	}

	cdi, err := source.LatestCdi(ctx)
	if err != nil {
		return nil, err
	}
	if cdi == nil {
		return nil, ErrNoRate
	}

	issue := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return &Comparison{
		CdiYearE8: yearlyFromDaily(cdi.ValueE8), CdiDate: cdi.RateDate, IssueDate: issue.Format(taxrules.DateLayout),
		Cdb: offer(taxrules.Regressive, in, in.CdbBp, cdi.ValueE8, issue),
		Lci: offer(taxrules.Lci, in, in.LciBp, cdi.ValueE8, issue),
	}, nil
}

// MarketHandler returns the official rates with their dates.
func MarketHandler(c *core.WebContext) (any, *errs.Error) {
	view, err := Market(c, rates.Default)
	if err != nil {
		return nil, toApiError(c, "MarketHandler", err)
	}

	return view, nil
}

type compareRequest struct {
	Amount int64 `form:"amount" binding:"required,min=1"`
	Days   int   `form:"days" binding:"required,min=1"`
	CdbBp  int   `form:"cdbBp" binding:"required,min=1"`
	LciBp  int   `form:"lciBp" binding:"required,min=1"`
}

// CompareHandler compares a CDB with an LCI/LCA using the numbers typed.
func CompareHandler(c *core.WebContext) (any, *errs.Error) {
	var req compareRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	view, err := Compare(c, rates.Default, CompareInput(req), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "CompareHandler", err)
	}

	return view, nil
}
