// Package taxrules holds the Brazilian IOF and income tax rules for redeeming savings boxes, as
// versioned data with the norm and the dates each rule applies. Neither the Receita Federal nor
// the Planalto publishes these rules as an API, so they live in the code (ADR-0006). When a law
// changes, add a rule with new dates; never edit or delete an old one, because old deposits keep
// the rule of their time.
package taxrules

import "time"

// Product kinds (the tax_kind of a savings box).
const (
	// Regressive: CDB, RDB, Tesouro Direto and similar.
	Regressive = "ir_regressive"
	// Savings: poupança.
	Savings = "exempt"
	// Lci: LCI and LIG.
	Lci = "lci"
	// Lca: LCA, CRA and CRI.
	Lca = "lca"
)

// DateLayout is the layout of rule dates.
const DateLayout = "2006-01-02"

// IofRule is the regressive IOF table on redemptions before 30 days.
type IofRule struct {
	Norm string
	// ValidFrom and ValidTo bound the redemption date ("" = open).
	ValidFrom, ValidTo string
	// Percent[d-1] is the share of the yield taken as IOF when redeeming on day d (1 to 29).
	// From day 30 on the IOF is zero.
	Percent [29]int
	// Products the table applies to.
	Products []string
}

// IrRule is an income tax rule for a product.
type IrRule struct {
	Norm     string
	Products []string
	// IssuedFrom and IssuedTo bound the issue date of the title ("" = open). The income tax of
	// LCI and LCA depends on when the title was issued (Lei 15.588/2026, art. 38).
	IssuedFrom, IssuedTo string
	// Brackets by days held, in order: the first with MaxDays >= days applies (MaxDays 0 = no limit).
	Brackets []Bracket
}

// Bracket is an income tax rate in basis points (2250 = 22.5%) up to MaxDays days held.
type Bracket struct {
	MaxDays int
	RateBp  int
}

// IofRules: Decreto 6.306/2007 (Regulamento do IOF), art. 32 and its Anexo: 96% of the yield on
// day 1 down to 0% on day 30. Poupança is left out (its yield is credited only on the monthly
// anniversary). LCA, CRA and CRI have a zero rate (art. 32, §2º, V and VI).
var IofRules = []IofRule{
	{
		Norm:      "Decreto 6.306/2007, art. 32 e Anexo",
		ValidFrom: "2008-01-01",
		Percent: [29]int{
			96, 93, 90, 86, 83, 80, 76, 73, 70, 66,
			63, 60, 56, 53, 50, 46, 43, 40, 36, 33,
			30, 26, 23, 20, 16, 13, 10, 6, 3,
		},
		Products: []string{Regressive, Lci},
	},
}

// IrRules are the income tax rules for individuals.
var IrRules = []IrRule{
	{
		Norm:     "Lei 11.033/2004, art. 1º",
		Products: []string{Regressive},
		Brackets: []Bracket{{180, 2250}, {360, 2000}, {720, 1750}, {0, 1500}},
	},
	{
		Norm:     "Lei 8.981/1995, art. 68, III (poupança de pessoa física)",
		Products: []string{Savings},
		Brackets: []Bracket{{0, 0}},
	},
	{
		Norm:     "Lei 11.033/2004, art. 3º, II e IV (títulos emitidos até 31/12/2026, Lei 15.588/2026, art. 38)",
		Products: []string{Lci, Lca},
		IssuedTo: "2026-12-31",
		Brackets: []Bracket{{0, 0}},
	},
	{
		Norm:       "Lei 15.588/2026, arts. 36 e 40, IV (5% para títulos emitidos a partir de 01/01/2027)",
		Products:   []string{Lci, Lca},
		IssuedFrom: "2027-01-01",
		Brackets:   []Bracket{{0, 500}},
	},
}

// Tax is the tax on redeeming one deposit.
type Tax struct {
	DaysHeld int `json:"daysHeld"`
	// IofPercent is the share of the yield taken as IOF (0 from day 30 on).
	IofPercent int    `json:"iofPercent"`
	IofNorm    string `json:"iofNorm"`
	// IofFreeDate is the first day without IOF (deposit date + 30 days), DateLayout.
	IofFreeDate string `json:"iofFreeDate"`
	IrRateBp    int    `json:"irRateBp"`
	IrNorm      string `json:"irNorm"`
	// NextIrRateBp and NextIrDate say when the income tax rate drops next (0 and "" when it does not).
	NextIrRateBp int    `json:"nextIrRateBp"`
	NextIrDate   string `json:"nextIrDate"`
	Iof          int64  `json:"iof"`
	Ir           int64  `json:"ir"`
}

func date(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func within(day time.Time, from, to string) bool {
	d := day.Format(DateLayout)
	return (from == "" || d >= from) && (to == "" || d <= to)
}

func has(products []string, p string) bool {
	for _, x := range products {
		if x == p {
			return true
		}
	}
	return false
}

// DaysHeld returns the calendar days between the deposit date and the redemption date.
func DaysHeld(deposit, redemption time.Time) int {
	return int(date(redemption).Sub(date(deposit)).Hours() / 24)
}

// IofPercent returns the IOF share of the yield for a product redeemed after days and the norm
// of the rule ("" when no IOF rule applies). Day 0 (same day) uses the day-1 row.
func IofPercent(product string, days int, redemption time.Time) (int, string) {
	for _, r := range IofRules {
		if !has(r.Products, product) || !within(date(redemption), r.ValidFrom, r.ValidTo) {
			continue
		}
		if days >= 30 {
			return 0, r.Norm
		}
		if days < 1 {
			days = 1
		}
		return r.Percent[days-1], r.Norm
	}

	return 0, ""
}

// IrRuleFor returns the income tax rule of a product for a title issued on issue, or nil.
func IrRuleFor(product string, issue time.Time) *IrRule {
	for i := range IrRules {
		r := &IrRules[i]
		if has(r.Products, product) && within(date(issue), r.IssuedFrom, r.IssuedTo) {
			return r
		}
	}

	return nil
}

// rate returns the bracket rate for days held and the next lower bracket (rate and first day).
func (r *IrRule) rate(days int) (rateBp, nextBp, nextDay int) {
	for i, b := range r.Brackets {
		if b.MaxDays == 0 || days <= b.MaxDays {
			if i+1 < len(r.Brackets) {
				return b.RateBp, r.Brackets[i+1].RateBp, b.MaxDays + 1
			}
			return b.RateBp, 0, 0
		}
	}

	return 0, 0, 0
}

// roundDiv divides a non-negative numerator, rounding half up.
func roundDiv(num, den int64) int64 {
	if num <= 0 {
		return 0
	}
	return (num + den/2) / den
}

// Compute returns the tax on redeeming, on redemption, a deposit made on deposit (also its issue
// date) whose estimated yield is gain centavos. IOF comes first; income tax is on the yield
// minus IOF.
func Compute(product string, deposit, redemption time.Time, gain int64) Tax {
	days := DaysHeld(deposit, redemption)
	if days < 0 {
		days = 0
	}

	t := Tax{DaysHeld: days}
	t.IofPercent, t.IofNorm = IofPercent(product, days, redemption)
	if t.IofNorm != "" {
		t.IofFreeDate = date(deposit).AddDate(0, 0, 30).Format(DateLayout)
	}

	if rule := IrRuleFor(product, deposit); rule != nil {
		t.IrNorm = rule.Norm
		var nextDay int
		t.IrRateBp, t.NextIrRateBp, nextDay = rule.rate(days)
		if nextDay > 0 {
			t.NextIrDate = date(deposit).AddDate(0, 0, nextDay).Format(DateLayout)
		}
	}

	if gain > 0 {
		t.Iof = roundDiv(gain*int64(t.IofPercent), 100)
		t.Ir = roundDiv((gain-t.Iof)*int64(t.IrRateBp), 10000)
	}

	return t
}
