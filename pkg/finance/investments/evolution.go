package investments

import (
	"context"
	"errors"
	"math/big"
	"slices"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Evolution of the invested money over 12 months, against the CDI and the IPCA (issue #666,
// ADR-0047). It only does arithmetic on stored data: nothing is ranked or recommended (ADR-0041).

const (
	evolutionMonths = 12

	accountHolding = "holding"
	accountBox     = "box"

	missingValue = "value"
	missingCdi   = "cdi"
	missingIpca  = "ipca"

	// maxRateGapDays is the longest run of calendar days without a CDI value that weekends and
	// holidays explain (Carnival, year end). A longer one is missing history.
	maxRateGapDays = 6
	// rateDivisor turns ValueE8 (percent x 10^8) into a fraction.
	rateDivisor = int64(rates.Scale) * 100
)

// EvolutionSources are the other modules the evolution reads.
type EvolutionSources struct {
	Boxes      EvolutionBoxes
	Company    EvolutionCompany
	Currencies EvolutionCurrencies
	Rates      EvolutionRates
}

// EvolutionBoxes reads the savings boxes (the savings module).
type EvolutionBoxes interface {
	ListBoxes(ctx context.Context, uid int64, now time.Time) ([]savings.BoxView, error)
	BoxMovements(ctx context.Context, uid, accountId int64) ([]savings.Movement, error)
}

// EvolutionCompany tells which accounts belong to the company.
type EvolutionCompany interface {
	AccountIds(ctx context.Context, uid int64) ([]int64, error)
}

// EvolutionCurrencies reads the default currency of the user.
type EvolutionCurrencies interface {
	DefaultCurrency(ctx context.Context, uid int64) (string, error)
}

// EvolutionRates reads the stored official rates.
type EvolutionRates interface {
	DailyCdi(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
	MonthlyIpca(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
}

// EvolutionPoint is the position at the end of a month (today for the current one). Money is in
// centavos. A nil number could not be computed and is named in Missing.
type EvolutionPoint struct {
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Date      string `json:"date"`
	Value     *int64 `json:"value"`
	Invested  int64  `json:"invested"`
	CdiValue  *int64 `json:"cdiValue"`
	IpcaValue *int64 `json:"ipcaValue"`
	// IpcaPartial says the IPCA of the month that just ended is not published yet, so the point is
	// corrected only up to the month before.
	IpcaPartial bool     `json:"ipcaPartial"`
	Missing     []string `json:"missing"`
}

// EvolutionAccount is an account counted in the points.
type EvolutionAccount struct {
	AccountId int64  `json:"accountId,string"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	// Since is the day of its first money or balance, "" when it never had any.
	Since string `json:"since"`
	// InvestedKnown is false for a holding noted with only its value: before Since it is in no
	// number, and from then on that value counts as the money put in.
	InvestedKnown bool `json:"investedKnown"`
}

// Evolution is the response of evolution.json.
type Evolution struct {
	Currency string             `json:"currency"`
	Points   []EvolutionPoint   `json:"points"`
	Accounts []EvolutionAccount `json:"accounts"`
	// CdiThrough and IpcaThrough are the newest CDI day and IPCA month used, "" when none.
	CdiThrough        string   `json:"cdiThrough"`
	IpcaThrough       string   `json:"ipcaThrough"`
	SkippedCurrencies []string `json:"skippedCurrencies"`
}

// dated is money on a day ("YYYY-MM-DD" in the client's time zone).
type dated struct {
	day    string
	amount int64
}

// history is what one account did, as far as the app knows.
type history struct {
	// value are the changes of the balance, money the money put in (+) or taken out (-).
	value, money []dated
	// unknownBefore is the first day whose value is known, "" when every day is.
	unknownBefore string
	// invested is the principal at the end of a day.
	invested func(day string) int64
}

func dayOf(unixTime int64, loc *time.Location) string {
	return time.Unix(unixTime, 0).In(loc).Format(rates.DateLayout)
}

func transactionDay(t *models.Transaction, loc *time.Location) string {
	return dayOf(utils.GetUnixTimeFromTransactionTime(t.TransactionTime), loc)
}

// holdingHistory rebuilds a holding. The base keeps every yield and every move from outside the app
// in one balance modification dated before the other entries, so reading past balances from it
// would show later yields in earlier months (#638). Each change the module recorded is put back on
// its own day instead; only what no event explains stays on the date of that row.
func holdingHistory(transactions []*models.Transaction, accountId int64, events []*Event, loc *time.Location) history {
	h := history{}
	var modified, explained int64
	modifiedDay := ""

	for _, t := range transactions {
		if t == nil || t.Deleted || t.AccountId != accountId {
			continue
		}
		day := transactionDay(t, loc)
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_MODIFY_BALANCE:
			modified += t.RelatedAccountAmount
			modifiedDay = day
		case models.TRANSACTION_DB_TYPE_INCOME:
			h.value = append(h.value, dated{day, t.Amount})
		case models.TRANSACTION_DB_TYPE_EXPENSE:
			h.value = append(h.value, dated{day, -t.Amount})
		case models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			h.value = append(h.value, dated{day, t.Amount})
			h.money = append(h.money, dated{day, t.Amount})
		case models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
			h.value = append(h.value, dated{day, -t.Amount})
			h.money = append(h.money, dated{day, -t.Amount})
		}
	}

	adjust := func(day string, amount int64) {
		if amount != 0 {
			h.value = append(h.value, dated{day, amount})
			explained += amount
		}
	}
	for _, e := range events {
		day := dayOf(e.UnixTime, loc)
		if e.Kind == EventValue {
			adjust(day, e.Amount)
			continue
		}
		if e.External {
			amount := e.Amount
			if e.Kind == EventRedeem {
				amount = -amount
			}
			h.money = append(h.money, dated{day, amount})
			adjust(day, amount)
		}
		if e.Priced && e.Kind != EventOpening {
			if e.RevaluedAmount != nil {
				adjust(day, *e.RevaluedAmount)
			} else if day > h.unknownBefore {
				h.unknownBefore = day
			}
		}
	}
	if rest := modified - explained; rest != 0 {
		h.value = append(h.value, dated{modifiedDay, rest})
	}

	h.invested = func(day string) int64 {
		var past []*models.Transaction
		for _, t := range transactions {
			if t != nil && transactionDay(t, loc) <= day {
				past = append(past, t)
			}
		}
		var done []*Event
		for _, e := range events {
			if dayOf(e.UnixTime, loc) <= day {
				done = append(done, e)
			}
		}
		return Principal(past, accountId, done)
	}

	return h
}

// boxHistory reads a savings box: its yields are income dated when confirmed, so the ledger is
// already right; every other movement is money put in or taken out (the savings module's rule).
func boxHistory(movements []savings.Movement, loc *time.Location) history {
	h := history{}
	for _, m := range movements {
		day := dayOf(m.UnixTime, loc)
		h.value = append(h.value, dated{day, m.Amount})
		if m.Kind != savings.MovementYield {
			h.money = append(h.money, dated{day, m.Amount})
		}
	}

	h.invested = func(day string) int64 {
		var past []savings.Movement
		for _, m := range movements {
			if dayOf(m.UnixTime, loc) <= day {
				past = append(past, m)
			}
		}
		_, principal := savings.BuildLots(past)
		return principal
	}

	return h
}

// sum adds the amounts dated up to day.
func sum(flows []dated, day string) int64 {
	var total int64
	for _, f := range flows {
		if f.day <= day {
			total += f.amount
		}
	}
	return total
}

// netByDay adds the money of each day, oldest first. A transfer between two counted accounts
// cancels out.
func netByDay(histories []history) []dated {
	byDay := map[string]int64{}
	for _, h := range histories {
		for _, f := range h.money {
			byDay[f.day] += f.amount
		}
	}

	net := make([]dated, 0, len(byDay))
	for day, amount := range byDay {
		if amount != 0 {
			net = append(net, dated{day, amount})
		}
	}
	sort.Slice(net, func(i, j int) bool { return net[i].day < net[j].day })

	return net
}

// Compounding runs on integers: centavos times compoundScale, multiplied by (divisor + rate) and
// divided by the divisor once per period.
var compoundScale = big.NewInt(1_000_000_000_000)

func addMoney(balance *big.Int, amount int64) {
	balance.Add(balance, new(big.Int).Mul(big.NewInt(amount), compoundScale))
	// Taking out more than the comparison holds (a return above it) leaves nothing, never a debt.
	if balance.Sign() < 0 {
		balance.SetInt64(0)
	}
}

func compound(balance *big.Int, rateE8 int64) {
	balance.Mul(balance, big.NewInt(rateDivisor+rateE8))
	balance.Quo(balance, big.NewInt(rateDivisor))
}

func centavos(balance *big.Int) *int64 {
	half := new(big.Int).Quo(compoundScale, big.NewInt(2))
	value := new(big.Int).Add(balance, half)
	out := value.Quo(value, compoundScale).Int64()
	return &out
}

func daysBetween(from, to string) int {
	a, _ := time.Parse(rates.DateLayout, from)
	b, _ := time.Parse(rates.DateLayout, to)
	return int(b.Sub(a).Hours() / 24)
}

// cdiAt is the money at 100% of the CDI at the end of day: money put in on a day earns from that
// day's rate up to the day before the point. cdi is oldest first. nil when the stored history does
// not cover the period.
func cdiAt(flows []dated, cdi []rates.Rate, day string) *int64 {
	balance := new(big.Int)
	next := 0
	apply := func(until string) {
		for next < len(flows) && flows[next].day <= until {
			addMoney(balance, flows[next].amount)
			next++
		}
	}

	if len(flows) == 0 || flows[0].day >= day {
		apply(day)
		return centavos(balance)
	}

	first := flows[0].day
	last := ""
	for _, r := range cdi {
		if r.RateDate >= day {
			break
		}
		if r.RateDate < first {
			last = r.RateDate
			continue
		}
		// The history has to reach back to the first money: a rate before it, or on its day.
		if (last == "" && r.RateDate != first) || (last != "" && daysBetween(last, r.RateDate) > maxRateGapDays) {
			return nil
		}
		last = r.RateDate
		apply(r.RateDate)
		compound(balance, r.ValueE8)
	}
	if last == "" || daysBetween(last, day) > maxRateGapDays {
		return nil
	}
	apply(day)

	return centavos(balance)
}

// ipcaAt is the money corrected by the IPCA at the end of day. Money is corrected by each whole
// month after the one it came in; the current month of today never counts. pending is the month
// that just ended, the only one allowed to be unpublished (then partial is true). nil when an
// older month is missing.
func ipcaAt(flows []dated, ipca map[string]int64, day, currentMonth, pending string) (value *int64, partial bool) {
	balance := new(big.Int)
	if len(flows) == 0 || flows[0].day > day {
		return centavos(balance), false
	}

	next := 0
	start, _ := time.Parse(monthLayout, flows[0].day[:len(monthLayout)])
	for m := start; m.Format(monthLayout) <= day[:len(monthLayout)]; m = m.AddDate(0, 1, 0) {
		month := m.Format(monthLayout)
		if balance.Sign() > 0 && month < currentMonth {
			rate, ok := ipca[month]
			switch {
			case ok:
				compound(balance, rate)
			case month == pending:
				partial = true
			default:
				return nil, false
			}
		}
		for next < len(flows) && flows[next].day <= day && flows[next].day[:len(monthLayout)] == month {
			addMoney(balance, flows[next].amount)
			next++
		}
	}

	return centavos(balance), partial
}

const monthLayout = "2006-01"

// pointDays are the ends of the 11 months before the current one, then today.
func pointDays(now time.Time) []time.Time {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	days := make([]time.Time, 0, evolutionMonths)
	for i := evolutionMonths - 2; i >= 0; i-- {
		days = append(days, first.AddDate(0, -i, -1))
	}

	return append(days, time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC))
}

// evolve computes the points from the histories and the stored rates.
func evolve(histories []history, cdi, ipca []rates.Rate, now time.Time) []EvolutionPoint {
	flows := netByDay(histories)
	byMonth := make(map[string]int64, len(ipca))
	for _, r := range ipca {
		byMonth[r.RateDate[:len(monthLayout)]] = r.ValueE8
	}
	currentMonth := now.Format(monthLayout)
	pending := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, time.UTC).Format(monthLayout)

	points := make([]EvolutionPoint, 0, evolutionMonths)
	for _, d := range pointDays(now) {
		day := d.Format(rates.DateLayout)
		point := EvolutionPoint{Year: d.Year(), Month: int(d.Month()), Date: day, Missing: []string{}}

		var value int64
		known := true
		for _, h := range histories {
			point.Invested += h.invested(day)
			known = known && day >= h.unknownBefore
			value += max(0, sum(h.value, day))
		}
		if known {
			point.Value = &value
		} else {
			point.Missing = append(point.Missing, missingValue)
		}

		if point.CdiValue = cdiAt(flows, cdi, day); point.CdiValue == nil {
			point.Missing = append(point.Missing, missingCdi)
		}
		point.IpcaValue, point.IpcaPartial = ipcaAt(flows, byMonth, day, currentMonth, pending)
		if point.IpcaValue == nil {
			point.Missing = append(point.Missing, missingIpca)
		}

		points = append(points, point)
	}

	return points
}

// firstDay is the oldest day with money or balance, "" when there is none.
func firstDay(h history) string {
	first := ""
	for _, f := range slices.Concat(h.value, h.money) {
		if first == "" || f.day < first {
			first = f.day
		}
	}
	return first
}

// Evolution returns the last 12 months of the holdings and of the savings boxes of the reserve and
// fixed income classes, in the default currency, without company accounts, as of now in the
// client's time zone. The set is today's: a deleted holding or box leaves every month.
func (s *Service) Evolution(ctx context.Context, sources EvolutionSources, uid int64, now time.Time) (*Evolution, error) {
	loc := now.Location()
	currency, err := sources.Currencies.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}
	companyIds, err := sources.Company.AccountIds(ctx, uid)
	if err != nil {
		return nil, err
	}
	isCompany := company.ToSet(companyIds)

	result := &Evolution{Currency: currency, Points: []EvolutionPoint{}, Accounts: []EvolutionAccount{}, SkippedCurrencies: []string{}}
	var histories []history
	seen, skipped := map[int64]bool{}, map[string]bool{}

	// include says the account is counted, once.
	include := func(accountId int64, accountCurrency string) bool {
		if seen[accountId] || isCompany[accountId] {
			return false
		}
		seen[accountId] = true
		if accountCurrency != currency {
			skipped[accountCurrency] = true
			return false
		}
		return true
	}
	// paid are the dividends received from each holding.
	paid := map[int64][]dated{}
	add := func(account EvolutionAccount, h history) {
		account.Since = firstDay(h)
		// For the comparisons a dividend is money taken out, so a holding that pays them is not
		// beaten by the CDI for having paid. It is not a redemption: invested stays. Into a counted
		// box the same money comes in as a deposit, so the two cancel. Before the holding counts
		// there is nothing to take it from.
		for _, d := range paid[account.AccountId] {
			if account.Since != "" && d.day >= account.Since {
				h.money = append(h.money, dated{d.day, -d.amount})
			}
		}
		result.Accounts = append(result.Accounts, account)
		histories = append(histories, h)
	}

	holdings, err := s.Store.List(ctx, uid)
	if err != nil {
		return nil, err
	}
	if len(holdings) > 0 {
		dividends, err := s.Store.ListDividends(ctx, uid)
		if err != nil {
			return nil, err
		}
		for _, d := range dividends {
			if d.Status == DividendReceived {
				paid[d.AccountId] = append(paid[d.AccountId], dated{d.Date, d.Amount})
			}
		}
	}
	for _, holding := range holdings {
		account, err := s.Accounts.GetAccount(ctx, uid, holding.AccountId)
		if errors.Is(err, errs.ErrAccountNotFound) || (err == nil && (account == nil || account.Deleted)) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !include(holding.AccountId, account.Currency) {
			continue
		}

		transactions, err := s.Ledger.AccountTransactions(ctx, uid, holding.AccountId)
		if err != nil {
			return nil, err
		}
		events, err := s.Store.ListEvents(ctx, uid, holding.AccountId)
		if err != nil {
			return nil, err
		}
		add(EvolutionAccount{AccountId: holding.AccountId, Name: account.Name, Kind: accountHolding, InvestedKnown: holding.InvestedKnown},
			holdingHistory(transactions, holding.AccountId, events, loc))
	}

	boxes, err := sources.Boxes.ListBoxes(ctx, uid, now)
	if err != nil {
		return nil, err
	}
	for _, box := range boxes {
		if (box.AssetClass != savings.ClassReserve && box.AssetClass != savings.ClassFixedIncome) || !include(box.AccountId, box.Currency) {
			continue
		}
		movements, err := sources.Boxes.BoxMovements(ctx, uid, box.AccountId)
		if err != nil {
			return nil, err
		}
		add(EvolutionAccount{AccountId: box.AccountId, Name: box.Name, Kind: accountBox, InvestedKnown: true}, boxHistory(movements, loc))
	}

	for c := range skipped {
		result.SkippedCurrencies = append(result.SkippedCurrencies, c)
	}
	sort.Strings(result.SkippedCurrencies)
	if len(histories) == 0 {
		return result, nil
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	from := today
	if flows := netByDay(histories); len(flows) > 0 && flows[0].day < today.Format(rates.DateLayout) {
		from, _ = time.Parse(rates.DateLayout, flows[0].day)
	}
	// A few days earlier, so money put in on a holiday finds the rate before it.
	cdi, err := sources.Rates.DailyCdi(ctx, from.AddDate(0, 0, -2*maxRateGapDays), today)
	if err != nil {
		return nil, err
	}
	ipca, err := sources.Rates.MonthlyIpca(ctx, time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC), today)
	if err != nil {
		return nil, err
	}
	if len(cdi) > 0 {
		result.CdiThrough = cdi[len(cdi)-1].RateDate
	}
	if len(ipca) > 0 {
		result.IpcaThrough = ipca[len(ipca)-1].RateDate[:len(monthLayout)]
	}
	result.Points = evolve(histories, cdi, ipca, now)

	return result, nil
}

// defaultEvolutionSources wires the evolution to the finance modules.
var defaultEvolutionSources = EvolutionSources{Boxes: savings.Default, Company: company.Default,
	Currencies: forecast.BaseAccounts{}, Rates: rates.Default}

// EvolutionHandler returns the 12-month evolution of the current user.
func EvolutionHandler(c *core.WebContext) (any, *errs.Error) {
	view, err := Default.Evolution(c, defaultEvolutionSources, c.GetCurrentUid(), clientNow(c))
	if err != nil {
		return nil, toApiError(c, "EvolutionHandler", err)
	}

	return view, nil
}
