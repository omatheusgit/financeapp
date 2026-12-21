package limits

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ReferenceSource says where the reference shares come from. Shown to the user next to the numbers.
// The survey percentages are over household consumption expenses (about 81% of total spending:
// taxes, debts and investments are outside that base), while the app's share is over every
// expense of the month, so the comparison is approximate. Numbers confirmed from a press report
// on the POF (canalrural.com.br, 2020), not from the IBGE tables themselves.
const (
	ReferenceSource = "IBGE, POF 2017-2018 (despesas de consumo das famílias)"
	ReferenceDate   = "2020-10-21"
)

// ReferenceGroup is the share of the household budget that the reference survey attributes to
// one kind of expense. Percent has one decimal, stored in tenths of a point (366 = 36.6%).
type ReferenceGroup struct {
	Key           string
	PercentTenths int
	// Keywords are matched against the normalized name of a primary category.
	Keywords []string
}

// ReferenceGroups lists the groups we can compare. A change here is a change in what the
// owner sees: keep source and date above in step with the numbers.
var ReferenceGroups = []ReferenceGroup{
	{Key: "housing", PercentTenths: 366, Keywords: []string{"moradia", "habitacao", "casa", "aluguel", "lar"}},
	{Key: "transport", PercentTenths: 181, Keywords: []string{"transporte", "carro", "veiculo", "mobilidade"}},
	{Key: "food", PercentTenths: 175, Keywords: []string{"alimentacao", "mercado", "supermercado", "comida", "restaurante"}},
	{Key: "health", PercentTenths: 80, Keywords: []string{"saude", "farmacia", "medic"}},
}

var accentStripper = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

func normalizeName(name string) string {
	out, _, err := transform.String(accentStripper, strings.ToLower(strings.TrimSpace(name)))
	if err != nil {
		return strings.ToLower(name)
	}
	return out
}

// MatchReference returns the reference group of a category name, or nil when none fits.
// The first group with a keyword contained in the name wins.
func MatchReference(categoryName string) *ReferenceGroup {
	n := normalizeName(categoryName)
	if n == "" {
		return nil
	}
	for i := range ReferenceGroups {
		for _, k := range ReferenceGroups[i].Keywords {
			if strings.Contains(n, k) {
				return &ReferenceGroups[i]
			}
		}
	}
	return nil
}

// ComputeShareTenths returns spent/total in tenths of a percent, rounded down. Zero when total is zero.
func ComputeShareTenths(spent, total int64) int {
	if total <= 0 || spent <= 0 {
		return 0
	}
	return int(spent * 1000 / total)
}

// ComparisonText classifies the share against the reference with a 1 point tolerance.
type Comparison string

const (
	ComparisonAbove   Comparison = "above"
	ComparisonBelow   Comparison = "below"
	ComparisonAligned Comparison = "aligned"
)

// Compare says whether the share is above, below or within one point of the reference.
func Compare(shareTenths, referenceTenths int) Comparison {
	d := shareTenths - referenceTenths
	switch {
	case d > 10:
		return ComparisonAbove
	case d < -10:
		return ComparisonBelow
	default:
		return ComparisonAligned
	}
}
