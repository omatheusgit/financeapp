package statementcheck

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Line kinds.
const (
	// KindPurchase is a charge or, with a negative Amount, a credit or refund.
	KindPurchase = "purchase"
	// KindPayment is a payment of a previous statement. It is never compared with entries.
	KindPayment = "payment"
)

const dayLayout = "2006-01-02"

// Line is one transaction line read from a statement. Amount is in centavos: positive is a
// charge, negative is a credit (refund, chargeback, reversal).
type Line struct {
	Date        time.Time `json:"-"`
	Day         string    `json:"date"`
	Description string    `json:"description"`
	Amount      int64     `json:"amount"`
	Kind        string    `json:"kind"`
	// InstallmentNo and InstallmentTotal are 0 when the line is not an installment.
	InstallmentNo    int `json:"installmentNo"`
	InstallmentTotal int `json:"installmentTotal"`
	// YearInferred is true when the statement line had no year and the caller's year was used.
	YearInferred bool `json:"-"`
}

var months = map[string]time.Month{
	"JAN": time.January, "FEV": time.February, "MAR": time.March, "ABR": time.April,
	"MAI": time.May, "JUN": time.June, "JUL": time.July, "AGO": time.August,
	"SET": time.September, "OUT": time.October, "NOV": time.November, "DEZ": time.December,
}

var (
	reNumericDate = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})(?:/(\d{4}|\d{2}))?(?:\s|$)`)
	reTextDate    = regexp.MustCompile(`(?i)^(\d{1,2})\s*(?:de\s+)?(jan|fev|mar|abr|mai|jun|jul|ago|set|out|nov|dez)[a-zç]*\.?(?:\s+(?:de\s+)?(\d{4}))?(?:\s|$)`)
	// reAmount matches the last BRL amount of a line: 1.234,56 or 12,34, with an optional sign,
	// "R$" prefix, trailing "-" or "CR"/"C".
	reAmount = regexp.MustCompile(`(?i)(-)?(?:R\$\s*)?(-)?(\d{1,3}(?:\.\d{3})+|\d+),(\d{2})(\s*-|\s*CR\b)?\s*$`)

	reInstallWord = regexp.MustCompile(`(?i)\bPARC(?:ELA)?\.?\s*(\d{1,2})\s*(?:/|DE)\s*(\d{1,2})\b`)
	reInstallBare = regexp.MustCompile(`(?:^|\s)(\d{1,2})/(\d{1,2})(?:\s|$)`)
	reSpaces      = regexp.MustCompile(`\s+`)
)

var paymentMarkers = []string{
	"PAGAMENTO RECEBIDO", "PAGAMENTO EFETUADO", "PAGAMENTO DE FATURA", "PAGAMENTO FATURA",
	"PAGAMENTO FAT", "PAGTO", "PGTO", "PAGAMENTO ON LINE", "PAGAMENTO ONLINE", "PAGAMENTO DEBITO",
}

var ignoredPrefixes = []string{
	"TOTAL", "SUBTOTAL", "SALDO", "FATURA ANTERIOR", "PAGAMENTO MINIMO", "LIMITE", "VENCIMENTO",
	"FECHAMENTO", "PROXIMA FATURA", "VALOR DA FATURA",
}

// ParseLines reads transaction lines from statement text. year fills dates written without a
// year (dd/mm or "dd MMM"). Lines without a date at the start, without an amount at the end or
// with a total/header description are ignored; payments are returned with Kind = KindPayment.
func ParseLines(text string, year int) []Line {
	var out []Line

	for _, raw := range strings.Split(text, "\n") {
		if line, ok := parseLine(raw, year); ok {
			out = append(out, line)
		}
	}

	return out
}

func parseLine(raw string, year int) (Line, bool) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\u00a0", " "))
	s = reSpaces.ReplaceAllString(s, " ")
	if s == "" {
		return Line{}, false
	}

	date, inferred, rest, ok := parseDate(s, year)
	if !ok {
		return Line{}, false
	}

	loc := reAmount.FindStringSubmatchIndex(rest)
	if loc == nil {
		return Line{}, false
	}

	amount, ok := parseAmount(rest[loc[0]:])
	if !ok {
		return Line{}, false
	}

	desc := strings.TrimSpace(rest[:loc[0]])
	// A trailing currency marker left in the description ("R$") is not part of it.
	desc = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(desc, "R$"), "r$"))
	desc = strings.TrimSpace(strings.TrimRight(desc, "-"))

	no, total := 0, 0
	desc, no, total = extractInstallment(desc)
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return Line{}, false
	}

	norm := normalize(desc)
	for _, p := range ignoredPrefixes {
		if strings.HasPrefix(norm, p) {
			return Line{}, false
		}
	}

	kind := KindPurchase
	for _, p := range paymentMarkers {
		if strings.Contains(norm, p) {
			kind = KindPayment
			break
		}
	}

	return Line{
		Date: date, Day: date.Format(dayLayout), Description: desc, Amount: amount, Kind: kind,
		InstallmentNo: no, InstallmentTotal: total, YearInferred: inferred,
	}, true
}

// parseDate reads a date at the start of s and returns the remaining text.
func parseDate(s string, year int) (date time.Time, inferred bool, rest string, ok bool) {
	if m := reNumericDate.FindStringSubmatch(s); m != nil {
		day, _ := strconv.Atoi(m[1])
		month, _ := strconv.Atoi(m[2])
		y := year
		inferred = true
		if m[3] != "" {
			y, _ = strconv.Atoi(m[3])
			if len(m[3]) == 2 {
				y += 2000
			}
			inferred = false
		}
		if d, valid := makeDate(y, month, day); valid {
			return d, inferred, strings.TrimSpace(s[len(m[0]):]), true
		}
		return time.Time{}, false, "", false
	}

	if m := reTextDate.FindStringSubmatch(s); m != nil {
		day, _ := strconv.Atoi(m[1])
		month := months[strings.ToUpper(m[2])]
		y := year
		inferred = true
		if m[3] != "" {
			y, _ = strconv.Atoi(m[3])
			inferred = false
		}
		if d, valid := makeDate(y, int(month), day); valid {
			return d, inferred, strings.TrimSpace(s[len(m[0]):]), true
		}
	}

	return time.Time{}, false, "", false
}

func makeDate(year, month, day int) (time.Time, bool) {
	if year < 1990 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if d.Day() != day {
		return time.Time{}, false
	}
	return d, true
}

// parseAmount parses a matched BRL amount into centavos; credit markers make it negative.
func parseAmount(s string) (int64, bool) {
	m := reAmount.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}

	digits := strings.ReplaceAll(m[3], ".", "")
	if len(digits) > 12 {
		return 0, false
	}

	v, err := strconv.ParseInt(digits+m[4], 10, 64)
	if err != nil {
		return 0, false
	}

	if m[1] != "" || m[2] != "" || m[5] != "" {
		v = -v
	}

	return v, true
}

// extractInstallment removes an installment marker ("PARC 03/10", "03/10") from a description.
func extractInstallment(desc string) (string, int, int) {
	if m := reInstallWord.FindStringSubmatchIndex(desc); m != nil {
		no, _ := strconv.Atoi(desc[m[2]:m[3]])
		total, _ := strconv.Atoi(desc[m[4]:m[5]])
		if validInstallment(no, total) {
			return desc[:m[0]] + " " + desc[m[1]:], no, total
		}
	}

	if m := reInstallBare.FindStringSubmatchIndex(desc); m != nil {
		no, _ := strconv.Atoi(desc[m[2]:m[3]])
		total, _ := strconv.Atoi(desc[m[4]:m[5]])
		if validInstallment(no, total) {
			return desc[:m[0]] + " " + desc[m[1]:], no, total
		}
	}

	return desc, 0, 0
}

func validInstallment(no, total int) bool {
	return total >= 2 && total <= 99 && no >= 1 && no <= total
}

var accentFold = strings.NewReplacer(
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A", "É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I", "Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U", "Ç", "C",
)

// normalize upper-cases, removes accents and collapses spaces.
func normalize(s string) string {
	s = accentFold.Replace(strings.ToUpper(s))
	return strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
}

// tokens returns the comparable words of a description: letters and digits, 3+ characters.
func tokens(s string) map[string]bool {
	set := map[string]bool{}
	fields := strings.FieldsFunc(normalize(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for _, f := range fields {
		if len(f) >= 3 {
			set[f] = true
		}
	}
	return set
}

// ResolveYears fixes dates that had no year when the statement crosses New Year: a date more
// than a few days after the closing date cannot belong to this statement, so it is moved to the
// previous year (a statement closing on 5 January lists purchases of December).
func ResolveYears(lines []Line, closing time.Time) []Line {
	limit := closing.AddDate(0, 0, 7)

	for i := range lines {
		l := &lines[i]
		if l.YearInferred && l.Date.After(limit) {
			l.Date = l.Date.AddDate(-1, 0, 0)
			l.Day = l.Date.Format(dayLayout)
		}
	}

	return lines
}
