package forecast

import (
	"context"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// UpcomingDays is how far ahead the list of payments looks. Late ones are always in it.
const UpcomingDays = 15

// Kinds of an upcoming payment.
const (
	UpcomingBill        = "bill"
	UpcomingInstallment = "installment"
	UpcomingCard        = "card"
)

// UpcomingItem is one payment still to be made. Amounts are in centavos of Currency.
type UpcomingItem struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	// DueUnixTime is 0 for a card without a due day.
	DueUnixTime int64 `json:"dueUnixTime"`
	// DaysUntil is negative for a late payment; it means nothing when DueUnixTime is 0.
	DaysUntil  int   `json:"daysUntil"`
	CategoryId int64 `json:"categoryId,string"`
	// AccountId is the card of a statement, otherwise the account that pays (0 means none).
	AccountId int64 `json:"accountId,string"`
}

// Upcoming is the response of upcoming.json: late first, then by date, undated cards last.
type Upcoming struct {
	Items []*UpcomingItem `json:"items"`
}

// Upcoming lists the unpaid bills, installments and card statements that are late or due in the
// next UpcomingDays days, whatever the month. A card that owes nothing is never listed, even if
// its statement was not marked as paid; a card that owes and has no due day is listed without a
// date. Company cards are left out; bills paid by a company account are still due, so they stay.
func (s *Service) Upcoming(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*Upcoming, error) {
	currency, err := s.Accounts.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	leftOut, err := s.leftOut(ctx, uid, accounts)
	if err != nil {
		return nil, err
	}

	owed := make(map[int64]*models.Account)
	for _, a := range accounts {
		if !a.Deleted && !a.Hidden && a.Type != models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS &&
			a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD && a.Balance < 0 && !leftOut[a.AccountId] {
			owed[a.AccountId] = a
		}
	}

	local := now.In(loc)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	horizon := today.AddDate(0, 0, UpcomingDays)
	year, month := local.Year(), int(local.Month())

	// the current month and the ones the window reaches
	months := [][2]int{{year, month}}
	if horizon.Month() != local.Month() {
		months = append(months, [2]int{horizon.Year(), int(horizon.Month())})
	}

	result := &Upcoming{Items: make([]*UpcomingItem, 0)}
	add := func(kind string, payables []Payable) {
		for _, p := range payables {
			if p.Paid || p.Amount <= 0 || p.DueUnixTime == 0 {
				continue
			}

			due := time.Unix(p.DueUnixTime, 0).In(loc)
			dueDay := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, loc)

			if dueDay.After(horizon) {
				continue
			}

			item := &UpcomingItem{
				Kind: kind, Name: p.Name, Amount: p.Amount, Currency: p.Currency, DueUnixTime: p.DueUnixTime,
				DaysUntil:  int(dueDay.Sub(today).Round(24*time.Hour) / (24 * time.Hour)),
				CategoryId: p.CategoryId, AccountId: p.AccountId,
			}

			if item.Currency == "" {
				item.Currency = currency
			}

			if kind == UpcomingCard {
				item.AccountId = p.CardAccountId
			}

			result.Items = append(result.Items, item)
		}
	}

	bills, err := s.Bills.OverdueBills(ctx, uid, year, month, now, loc)
	if err != nil {
		return nil, err
	}

	for _, m := range months {
		monthBills, err := s.Bills.MonthBills(ctx, uid, m[0], m[1], now, loc)
		if err != nil {
			return nil, err
		}

		bills = append(bills, monthBills...)
	}

	add(UpcomingBill, bills)

	if s.Installments != nil {
		installments, err := s.Installments.OverdueInstallments(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}

		for _, m := range months {
			monthParts, err := s.Installments.MonthInstallments(ctx, uid, m[0], m[1], now, loc)
			if err != nil {
				return nil, err
			}

			installments = append(installments, monthParts...)
		}

		add(UpcomingInstallment, installments)
	}

	// a statement of last month can still be late
	previous := time.Date(local.Year(), local.Month()-1, 1, 0, 0, 0, 0, loc)
	dated := make(map[int64]bool)
	configured := make(map[int64]bool)

	for _, m := range append([][2]int{{previous.Year(), int(previous.Month())}}, months...) {
		statements, err := s.Cards.MonthStatements(ctx, uid, m[0], m[1], now, loc)
		if err != nil {
			return nil, err
		}

		var owing []Payable
		for _, p := range statements {
			configured[p.CardAccountId] = true

			if owed[p.CardAccountId] != nil {
				owing = append(owing, p)
			}
		}

		before := len(result.Items)
		add(UpcomingCard, owing)

		for _, item := range result.Items[before:] {
			dated[item.AccountId] = true
		}
	}

	for _, a := range accounts {
		if owed[a.AccountId] != nil && !configured[a.AccountId] && !dated[a.AccountId] {
			result.Items = append(result.Items, &UpcomingItem{Kind: UpcomingCard, Name: a.Name, Amount: -a.Balance, Currency: a.Currency, AccountId: a.AccountId})
		}
	}

	sort.SliceStable(result.Items, func(i, j int) bool {
		a, b := result.Items[i], result.Items[j]

		if (a.DueUnixTime == 0) != (b.DueUnixTime == 0) {
			return b.DueUnixTime == 0
		}

		return a.DueUnixTime < b.DueUnixTime
	})

	return result, nil
}
