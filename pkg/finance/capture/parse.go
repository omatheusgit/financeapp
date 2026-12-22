package capture

import (
	"regexp"
	"strconv"
	"strings"
)

// Parsed is what Parse finds in the text of a bank or wallet notification.
type Parsed struct {
	Amount   int64  // centavos, always positive
	Income   bool   // true for money received
	Merchant string // who the money went to or came from; may be empty
}

var (
	amountPattern = regexp.MustCompile(`(?i)R\$\s*((?:\d{1,3}(?:\.\d{3})+|\d+)(?:,\d{1,2})?)`)
	spacePattern  = regexp.MustCompile(`\s+`)
	cutPattern    = regexp.MustCompile(`(?i)\s+(?:às|as|no valor|com final|via|usando|ref\.?|referente)\s.*$`)

	incomeWords = []string{"recebeu", "recebido", "recebida", "você recebeu", "voce recebeu", "depósito", "deposito", "estorno", "reembolso", "cashback", "crédito em conta", "credito em conta"}

	expensePrepositions = []string{"em", "no", "na", "para", "pra", "ao", "a"}
	incomePrepositions  = []string{"de", "do", "da"}
)

// ParseAmount reads the first "R$ 1.234,56" style amount of text, in centavos.
func ParseAmount(text string) (int64, bool) {
	m := amountPattern.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}

	number := strings.ReplaceAll(m[1], ".", "")
	whole, frac, _ := strings.Cut(number, ",")

	reais, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, false
	}

	var cents int64
	if frac != "" {
		if len(frac) == 1 {
			frac += "0"
		}

		cents, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, false
		}
	}

	total := reais*100 + cents
	if total <= 0 || reais > 99999999 {
		return 0, false
	}

	return total, true
}

// IsIncome tells whether the text talks about money received.
func IsIncome(text string) bool {
	lower := strings.ToLower(text)

	for _, w := range incomeWords {
		if strings.Contains(lower, w) {
			return true
		}
	}

	return false
}

// Parse reads amount, direction and merchant from text. ok is false without an amount.
func Parse(text string) (p Parsed, ok bool) {
	amount, found := ParseAmount(text)
	if !found {
		return Parsed{}, false
	}

	p.Amount = amount
	p.Income = IsIncome(text)
	p.Merchant = findMerchant(text, p.Income)

	return p, true
}

func findMerchant(text string, income bool) string {
	prepositions := expensePrepositions
	if income {
		prepositions = incomePrepositions
	}

	flat := spacePattern.ReplaceAllString(strings.TrimSpace(text), " ")

	for _, prep := range prepositions {
		re := regexp.MustCompile(`(?i)(?:^|\s)` + prep + `\s+([^.,;:!?\n]+)`)

		for _, m := range re.FindAllStringSubmatch(flat, -1) {
			candidate := cutPattern.ReplaceAllString(strings.TrimSpace(m[1]), "")
			candidate = strings.TrimSpace(candidate)
			lower := strings.ToLower(candidate)

			if candidate == "" || strings.HasPrefix(lower, "r$") || (candidate[0] >= '0' && candidate[0] <= '9') {
				continue
			}

			if len([]rune(candidate)) > 60 {
				candidate = string([]rune(candidate)[:60])
			}

			return strings.TrimSpace(candidate)
		}
	}

	return ""
}
