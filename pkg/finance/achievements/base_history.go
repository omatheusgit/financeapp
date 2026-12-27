package achievements

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// BaseMoney reads the months the same way the forecast does.
type BaseMoney struct{}

// FirstMonth implements Money. Any transaction counts, opening balances included.
func (BaseMoney) FirstMonth(ctx context.Context, uid int64, from, to Month, loc *time.Location) (Month, bool, error) {
	start := func(m Month) int64 { return time.Date(m.Year(), time.Month(m.Number()), 1, 0, 0, 0, 0, loc).Unix() }
	has := func(min, end int64) (bool, error) {
		list, err := services.Transactions.GetTransactionsByMaxTime(coreContext(ctx), uid, utils.GetMaxTransactionTimeFromUnixTime(end-1), min,
			0, nil, nil, nil, false, "", "", core.MATCH_MODE_DEFAULT, false, 1, 1, false, false)
		return len(list) > 0, err
	}

	older, err := has(0, start(from))
	if err != nil || older {
		return from, older, err
	}

	for m := from; m <= to; m++ {
		found, err := has(utils.GetMinTransactionTimeFromUnixTime(start(m)), start(m.add(1)))
		if err != nil || found {
			return m, found, err
		}
	}

	return from, false, nil
}

// Totals implements Money.
func (BaseMoney) Totals(ctx context.Context, uid int64, month Month, loc *time.Location) (int64, int64, error) {
	currency, err := BaseLedger{}.DefaultCurrency(ctx, uid)
	if err != nil {
		return 0, 0, err
	}

	totals, err := forecast.BaseHistory{Company: company.Default}.MonthTotals(ctx, uid, month.Year(), month.Number(), currency, loc)

	return totals.Income, totals.Expense, err
}

// Saved implements Money.
func (BaseMoney) Saved(ctx context.Context, uid int64, month Month, loc *time.Location) (int64, error) {
	transfers, err := forecast.TransfersModule{}.MonthTransfers(ctx, uid, month.Year(), month.Number(), loc)
	if err != nil || len(transfers) == 0 {
		return 0, err
	}

	currency, err := BaseLedger{}.DefaultCurrency(ctx, uid)
	if err != nil {
		return 0, err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
	if err != nil {
		return 0, err
	}

	boxes, err := forecast.BoxesModule{Store: savings.XormStore{}}.BoxAccountIds(ctx, uid)
	if err != nil {
		return 0, err
	}

	companyIds, err := company.Default.AccountIds(ctx, uid)
	if err != nil {
		return 0, err
	}

	return forecast.SavedByTransfers(accounts, boxes, companyIds, transfers, currency), nil
}

// BaseDues reads the bills and card statements through their modules.
type BaseDues struct{}

// Dues implements Dues. It reads the bill occurrences already generated and never creates one:
// a past occurrence made now would show up as a late bill the user never saw. What belongs to the
// company is left out.
func (BaseDues) Dues(ctx context.Context, uid int64, months []Month, now time.Time) ([]Due, error) {
	loc := now.Location()

	companyIds, err := company.Default.AccountIds(ctx, uid)
	if err != nil {
		return nil, err
	}
	isCompany := company.ToSet(companyIds)

	list, apiErr := bills.Default.ListBills(ctx, uid)
	if apiErr != nil {
		return nil, apiErr
	}

	registered := make(map[int64]int64, len(list))
	for _, b := range list {
		registered[b.BillId] = b.CreatedUnixTime
	}

	var result []Due
	pairs := make([][2]int, 0, len(months))

	for _, m := range months {
		pairs = append(pairs, [2]int{m.Year(), m.Number()})

		if len(list) == 0 {
			continue
		}

		occurrences, apiErr := bills.Default.ListGenerated(ctx, uid, m.Year(), m.Number(), now, loc)
		if apiErr != nil {
			return nil, apiErr
		}

		for _, o := range occurrences {
			if !isCompany[o.AccountId] {
				result = append(result, Due{Month: m, DueUnixTime: o.DueUnixTime, RegisteredUnixTime: registered[o.BillId],
					Paid: o.Paid, PaidAmount: o.PaidAmount, PaidUnixTime: o.PaidUnixTime})
			}
		}
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
	if err != nil {
		return nil, err
	}

	cardRegistered := map[int64]int64{}
	for _, a := range accounts {
		if a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD && !isCompany[a.AccountId] {
			cardRegistered[a.AccountId] = a.CreatedUnixTime
		}
	}

	if len(cardRegistered) == 0 {
		return result, nil
	}

	statements, apiErr := cards.Default.ListStatements(ctx, uid, 0, pairs, now, loc)
	if apiErr != nil {
		return nil, apiErr
	}

	for _, s := range statements {
		since, ok := cardRegistered[s.AccountId]
		if !ok {
			continue
		}

		result = append(result, Due{Month: Month(s.Year*12 + s.Month - 1), DueUnixTime: s.DueUnixTime, RegisteredUnixTime: since,
			Card: true, Owed: max(s.Amount, s.DeclaredTotal), Paid: s.Status == cards.StatusPaid,
			PaidAmount: s.PaidAmount, PaidUnixTime: s.PaidUnixTime})
	}

	return result, nil
}

// BaseReserve reads the reserve boxes.
type BaseReserve struct{}

// ReserveBalance implements ReserveBalances.
func (BaseReserve) ReserveBalance(ctx context.Context, uid int64, now time.Time) (int64, error) {
	boxes, err := savings.XormStore{}.ListBoxes(ctx, uid)
	if err != nil || len(boxes) == 0 {
		return 0, err
	}

	list, err := goals.Default.ListGoals(ctx, uid, now)
	if err != nil {
		return 0, err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
	if err != nil {
		return 0, err
	}

	companyIds, err := company.Default.AccountIds(ctx, uid)
	if err != nil {
		return 0, err
	}

	currency, err := BaseLedger{}.DefaultCurrency(ctx, uid)
	if err != nil {
		return 0, err
	}

	return reserveBalance(boxes, list, accounts, companyIds, currency), nil
}

// reserveBalance adds the balances of the reserve-class boxes that no existing goal is linked to
// (by the box or by the goal's account), company and other currencies left out.
func reserveBalance(boxes []*savings.Box, list []goals.GoalWithProgress, accounts []*models.Account, companyIds []int64, currency string) int64 {
	goalIds, goalAccounts := map[int64]bool{}, map[int64]bool{}
	for _, g := range list {
		goalIds[g.GoalId] = true
		goalAccounts[g.AccountId] = true
	}

	isCompany := company.ToSet(companyIds)
	byId := make(map[int64]*models.Account, len(accounts))
	for _, a := range accounts {
		byId[a.AccountId] = a
	}

	var total int64
	for _, box := range boxes {
		account := byId[box.AccountId]
		if box.AssetClass != savings.ClassReserve || goalIds[box.GoalId] || goalAccounts[box.AccountId] ||
			account == nil || account.Deleted || account.Currency != currency || isCompany[box.AccountId] {
			continue
		}

		total += account.Balance
	}

	return total
}
