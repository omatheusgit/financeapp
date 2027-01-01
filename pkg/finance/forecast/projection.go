package forecast

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/company"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const (
	// DefaultProjectionMonths and MaxProjectionMonths bound the horizon of the projection.
	DefaultProjectionMonths = 6
	MaxProjectionMonths     = 12
	historyMonths           = 3
	adjustmentPageSize      = 1000
)

// MonthTotals is what came in and went out of the default-currency accounts in a month.
type MonthTotals struct {
	Income  int64
	Expense int64
	// Adjustment is the signed sum of balance modifications (opening balances and corrections).
	Adjustment int64
}

// History reads the income and expense totals of past months. Transfers are not counted, except
// the company paying the user.
type History interface {
	// MonthTotals returns the totals of year/month in the user's default currency.
	MonthTotals(ctx context.Context, uid int64, year, month int, currency string, loc *time.Location) (MonthTotals, error)
}

// CardInstallments is implemented by a Cards source that knows the installments that are still
// to be charged on the cards.
type CardInstallments interface {
	// PendingCardInstallments returns what they add to the statements due in year/month.
	PendingCardInstallments(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]Payable, error)
}

// lateStatementMonths is how far back an unpaid statement is looked for.
const lateStatementMonths = 12

// ProjectionMonth is one projected month. Amounts are in centavos. Bills, Statements and
// Installments are what is known to be due; Variable is the estimate for everything else.
type ProjectionMonth struct {
	Year         int   `json:"year"`
	Month        int   `json:"month"`
	Income       int64 `json:"income"`
	Bills        int64 `json:"bills"`
	Statements   int64 `json:"statements"`
	Installments int64 `json:"installments"`
	Variable     int64 `json:"variable"`
	Net          int64 `json:"net"`
	EndBalance   int64 `json:"endBalance"`
}

// Projection is the response of projection.json.
type Projection struct {
	Currency         string            `json:"currency"`
	StartBalance     int64             `json:"startBalance"`
	AverageIncome    int64             `json:"averageIncome"`
	AverageExpense   int64             `json:"averageExpense"`
	VariableEstimate int64             `json:"variableEstimate"`
	HasHistory       bool              `json:"hasHistory"`
	Months           []ProjectionMonth `json:"months"`
	// UnscheduledCardDebt is the part of the first month's statements that comes from cards
	// without closing and due days.
	UnscheduledCardDebt int64    `json:"unscheduledCardDebt"`
	SkippedCurrencies   []string `json:"skippedCurrencies"`
}

// Due is what is known to be due in one future month.
type Due struct {
	Year, Month  int
	Bills        int64
	Statements   int64
	Installments int64
	// Others is the part of Statements and Installments spent for other people.
	Others int64
	// Overdue is what is late from earlier months. It is paid with the month but is not a
	// monthly commitment, so it does not lower the variable estimate.
	Overdue int64
	// UnscheduledCardDebt is owed now on cards without closing and due days; only the current
	// month carries it, inside Statements.
	UnscheduledCardDebt int64
}

// ProjectionInput holds the numbers of BuildProjection, all in centavos.
type ProjectionInput struct {
	Start       int64
	AvgIncome   int64
	AvgExpense  int64
	IncomeSoFar int64 // income already received in the current month
	DaysLeft    int   // today included
	DaysInMonth int
	Dues        []Due // first item is the current month (only what is still unpaid)
	HasHistory  bool
}

// BuildProjection applies the rule. Variable spending is what the last months spent beyond the
// known commitments (average expense minus the average commitments of the projected months,
// never negative). The average leaves third-party spending out, so the commitments do too. In the current month income is what is still expected (average minus what
// came in) and variable spending is prorated by the days left.
func BuildProjection(in ProjectionInput) ([]ProjectionMonth, int64) {
	if len(in.Dues) == 0 {
		return []ProjectionMonth{}, 0
	}

	var commitments int64
	for _, d := range in.Dues {
		commitments += d.Bills + d.Statements + d.Installments - d.Others
	}

	variable := in.AvgExpense - commitments/int64(len(in.Dues))
	if variable < 0 {
		variable = 0
	}

	balance := in.Start
	months := make([]ProjectionMonth, 0, len(in.Dues))
	for i, d := range in.Dues {
		m := ProjectionMonth{Year: d.Year, Month: d.Month, Bills: d.Bills + d.Overdue, Statements: d.Statements, Installments: d.Installments}
		if i == 0 {
			m.Income = in.AvgIncome - in.IncomeSoFar
			if m.Income < 0 {
				m.Income = 0
			}

			if in.DaysInMonth > 0 {
				m.Variable = variable * int64(in.DaysLeft) / int64(in.DaysInMonth)
			}
		} else {
			m.Income = in.AvgIncome
			m.Variable = variable
		}

		m.Net = m.Income - m.Bills - m.Statements - m.Installments - m.Variable
		if i == 0 {
			// what is already owed on a card is paid once, so it stays out of the variable estimate
			m.Statements += d.UnscheduledCardDebt
			m.Net -= d.UnscheduledCardDebt
		}

		balance += m.Net
		m.EndBalance = balance
		months = append(months, m)
	}

	return months, variable
}

// BaseHistory reads month totals through the base statistics service. With Company, the
// company accounts are left out and their transfers to personal accounts are income. Net worth
// uses it without, since company money is still part of the balances it walks back.
type BaseHistory struct {
	Company Company
	// WithThirdParty counts what was spent for other people too: it left the accounts, so net
	// worth needs it to walk back from the balances.
	WithThirdParty bool
}

// MonthTotals implements History.
func (h BaseHistory) MonthTotals(ctx context.Context, uid int64, year, month int, currency string, loc *time.Location) (MonthTotals, error) {
	c := coreContext(ctx)
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0).Unix() - 1

	var exclude []*models.TransactionTagFilter
	if !h.WithThirdParty {
		var err error
		exclude, err = thirdparty.ExcludeFilter(ctx, uid)
		if err != nil {
			return MonthTotals{}, err
		}
	}

	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(c, uid, start.Unix(), end, exclude, false, "", core.MATCH_MODE_DEFAULT, loc, false)
	if err != nil {
		return MonthTotals{}, err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return MonthTotals{}, err
	}

	inCurrency := make(map[int64]bool, len(accounts))
	for _, a := range accounts {
		inCurrency[a.AccountId] = a.Currency == currency
	}

	isCompany := map[int64]bool{}
	if h.Company != nil {
		ids, err := h.Company.AccountIds(ctx, uid)
		if err != nil {
			return MonthTotals{}, err
		}

		isCompany = company.ToSet(ids)
	}

	// Vouchers only buy food: what goes in and out of them is not money (ADR-0036).
	isVoucher := vouchers(accounts)

	var result MonthTotals
	for _, t := range totals {
		if t.Amount == nil || !inCurrency[t.AccountId] || isCompany[t.AccountId] || isVoucher[t.AccountId] {
			continue
		}

		// A transfer to or from a voucher still changes the money.
		if isVoucher[t.RelatedAccountId] {
			switch t.Type {
			case models.TRANSACTION_DB_TYPE_TRANSFER_IN:
				result.Adjustment += t.Amount.Int64()
			case models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
				result.Adjustment -= t.Amount.Int64()
			}
		}

		switch t.Type {
		case models.TRANSACTION_DB_TYPE_INCOME:
			result.Income += t.Amount.Int64()
		case models.TRANSACTION_DB_TYPE_EXPENSE:
			result.Expense += t.Amount.Int64()
		case models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			if company.IsPay(isCompany, t.RelatedAccountId, t.AccountId) {
				result.Income += t.Amount.Int64()
			}
		case models.TRANSACTION_DB_TYPE_MODIFY_BALANCE:
			result.Adjustment += t.Amount.Int64()
		}
	}

	// The statistics query above leaves balance modifications out, so read them apart.
	// RelatedAccountAmount is the signed change of the balance.
	adjustments, err := services.Transactions.GetAllSpecifiedTransactions(c, uid, utils.GetMaxTransactionTimeFromUnixTime(end), utils.GetMinTransactionTimeFromUnixTime(start.Unix()),
		models.TRANSACTION_TYPE_MODIFY_BALANCE, nil, nil, exclude, false, "", "", core.MATCH_MODE_DEFAULT, false, adjustmentPageSize, true)
	if err != nil {
		return MonthTotals{}, err
	}

	for _, t := range adjustments {
		if inCurrency[t.AccountId] && !isCompany[t.AccountId] && !isVoucher[t.AccountId] {
			result.Adjustment += t.RelatedAccountAmount
		}
	}

	return result, nil
}

func vouchers(accounts []*models.Account) map[int64]bool {
	ids := map[int64]bool{}
	for _, a := range accounts {
		if a.Category == models.ACCOUNT_CATEGORY_MEAL_VOUCHER {
			ids[a.AccountId] = true
		}
	}

	return ids
}

// Projection projects the balance of the next months (the current one included).
func (s *Service) Projection(ctx context.Context, uid int64, months int, now time.Time, loc *time.Location) (*Projection, error) {
	if months < 1 || months > MaxProjectionMonths {
		months = DefaultProjectionMonths
	}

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

	skipped := map[string]bool{}
	local := now.In(loc)
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)

	dues := make([]Due, 0, months)
	for i := 0; i < months; i++ {
		target := first.AddDate(0, i, 0)
		year, month := target.Year(), int(target.Month())
		due := Due{Year: year, Month: month}

		bills, err := s.Bills.MonthBills(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}

		statements, err := s.Cards.MonthStatements(ctx, uid, year, month, now, loc)
		if err != nil {
			return nil, err
		}

		due.Bills = SumUnpaid(bills, leftOut, currency, skipped)
		due.Statements = SumUnpaid(statements, leftOut, currency, skipped)
		due.Others = SumOthers(statements, leftOut, currency)

		if source, ok := s.Cards.(CardInstallments); ok {
			pending, err := source.PendingCardInstallments(ctx, uid, year, month, now, loc)
			if err != nil {
				return nil, err
			}

			due.Statements += SumUnpaid(pending, leftOut, currency, skipped)
			due.Others += SumOthers(pending, leftOut, currency)
		}

		if s.Installments != nil {
			installments, err := s.Installments.MonthInstallments(ctx, uid, year, month, now, loc)
			if err != nil {
				return nil, err
			}

			due.Installments = SumUnpaid(installments, leftOut, currency, skipped)
			due.Others += SumOthers(installments, leftOut, currency)
		}

		if i == 0 {
			overdue, err := s.Bills.OverdueBills(ctx, uid, year, month, now, loc)
			if err != nil {
				return nil, err
			}

			if s.Installments != nil {
				installments, err := s.Installments.OverdueInstallments(ctx, uid, year, month, now, loc)
				if err != nil {
					return nil, err
				}

				overdue = append(overdue, installments...)
			}

			due.Overdue = SumUnpaid(overdue, leftOut, currency, skipped)
		}

		dues = append(dues, due)
	}

	unscheduled, err := s.unscheduledCardDebt(ctx, uid, accounts, leftOut, currency, skipped, now, loc)
	if err != nil {
		return nil, err
	}

	dues[0].UnscheduledCardDebt = unscheduled

	late, err := s.lateStatements(ctx, uid, accounts, leftOut, currency, first, months, now, loc)
	if err != nil {
		return nil, err
	}

	dues[0].Overdue += late

	in := ProjectionInput{
		Start:       SumAvailable(accounts, leftOut, currency, skipped),
		DaysLeft:    DaysLeft(now, loc),
		DaysInMonth: first.AddDate(0, 1, -1).Day(),
		Dues:        dues,
	}

	past, err := s.pastAverages(ctx, uid, currency, first, loc)
	if err != nil {
		return nil, err
	}

	in.HasHistory = past.hasHistory
	in.AvgIncome = past.income
	in.AvgExpense = past.expense
	in.IncomeSoFar = past.incomeSoFar

	result, variable := BuildProjection(in)

	return &Projection{
		UnscheduledCardDebt: unscheduled,
		Currency:            currency,
		StartBalance:        in.Start,
		AverageIncome:       in.AvgIncome,
		AverageExpense:      in.AvgExpense,
		VariableEstimate:    variable,
		HasHistory:          in.HasHistory,
		Months:              result,
		SkippedCurrencies:   SkippedCurrencies(skipped),
	}, nil
}

// ExpenseAverage is what the user usually spends in a month.
type ExpenseAverage struct {
	Amount int64
	// Confirmed says every one of the closed months behind the average had expenses.
	Confirmed bool
}

// ExpenseAverage returns the same monthly expense the projection uses (company, third parties
// and meal vouchers left out), without reading or creating anything that is due.
func (s *Service) ExpenseAverage(ctx context.Context, uid int64, now time.Time, loc *time.Location) (ExpenseAverage, error) {
	currency, err := s.Accounts.DefaultCurrency(ctx, uid)
	if err != nil {
		return ExpenseAverage{}, err
	}

	local := now.In(loc)
	past, err := s.pastAverages(ctx, uid, currency, time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc), loc)
	if err != nil {
		return ExpenseAverage{}, err
	}

	return ExpenseAverage{Amount: past.expense, Confirmed: past.confirmed}, nil
}

type averages struct {
	income, expense, incomeSoFar int64
	hasHistory, confirmed        bool
}

// pastAverages averages the last months before first, the start of the current month.
func (s *Service) pastAverages(ctx context.Context, uid int64, currency string, first time.Time, loc *time.Location) (averages, error) {
	var result averages
	if s.History == nil {
		return result, nil
	}

	var incomeSum, expenseSum int64
	counted, spent := 0, 0
	for i := 1; i <= historyMonths; i++ {
		past := first.AddDate(0, -i, 0)
		totals, err := s.History.MonthTotals(ctx, uid, past.Year(), int(past.Month()), currency, loc)
		if err != nil {
			return result, err
		}

		if totals.Expense > 0 {
			spent++
		}

		if totals.Income == 0 && totals.Expense == 0 {
			continue
		}

		incomeSum += totals.Income
		expenseSum += totals.Expense
		counted++
	}

	result.confirmed = spent == historyMonths

	if counted > 0 {
		result.hasHistory = true
		result.income = incomeSum / int64(counted)
		result.expense = expenseSum / int64(counted)
	}

	current, err := s.History.MonthTotals(ctx, uid, first.Year(), int(first.Month()), currency, loc)
	if err != nil {
		return result, err
	}

	result.incomeSoFar = current.Income

	// Likewise for spending: without any past month, this one stands for the next ones.
	if counted == 0 && current.Expense > 0 {
		result.expense = current.Expense
		result.hasHistory = true
	}

	// A first month of use has no past income: the one already received stands for the
	// monthly income, otherwise every future month would look like it has none.
	if result.income == 0 && current.Income > 0 {
		result.income = current.Income
		result.hasHistory = true
	}

	return result, nil
}

// ProjectionRequest is the query of projection.json.
type ProjectionRequest struct {
	Months int `form:"months"`
}

// ProjectionHandler returns the balance projection of the current user.
func ProjectionHandler(c *core.WebContext) (any, *errs.Error) {
	var req ProjectionRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Projection(c, c.GetCurrentUid(), req.Months, time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[forecast.ProjectionHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}

// unscheduledCardDebt is what is owed on the cards that have no statement to carry it.
func (s *Service) unscheduledCardDebt(ctx context.Context, uid int64, accounts []*models.Account, leftOut map[int64]bool, currency string, skipped map[string]bool, now time.Time, loc *time.Location) (int64, error) {
	source, ok := s.Cards.(UnscheduledCards)
	if !ok {
		return 0, nil
	}

	ids, err := source.UnscheduledCardIds(ctx, uid, now, loc)
	if err != nil {
		return 0, err
	}

	unscheduled := make(map[int64]bool, len(ids))
	for _, id := range ids {
		unscheduled[id] = true
	}

	cards := make([]*models.Account, 0, len(ids))
	for _, a := range accounts {
		if unscheduled[a.AccountId] {
			cards = append(cards, a)
		}
	}

	return SumCardDebt(cards, leftOut, currency, skipped), nil
}

// lateStatements is what is still owed on statements due before the current month. The balance
// bounds it: what the card owes beyond the statements from this month on, at most what the unpaid
// past ones add up to, so a statement paid by a plain transfer is not counted again.
func (s *Service) lateStatements(ctx context.Context, uid int64, accounts []*models.Account, leftOut map[int64]bool, currency string, first time.Time, months int, now time.Time, loc *time.Location) (int64, error) {
	owed := make(map[int64]int64)
	for _, a := range accounts {
		if !a.Deleted && a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD && a.Balance < 0 && a.Currency == currency && !leftOut[a.AccountId] {
			owed[a.AccountId] = -a.Balance
		}
	}

	if len(owed) == 0 {
		return 0, nil
	}

	past := make(map[int64]int64)
	ahead := make(map[int64]int64)

	for i := -lateStatementMonths; i < months; i++ {
		target := first.AddDate(0, i, 0)
		statements, err := s.Cards.MonthStatements(ctx, uid, target.Year(), int(target.Month()), now, loc)
		if err != nil {
			return 0, err
		}

		for _, p := range statements {
			if p.Paid || p.Amount <= 0 {
				continue
			}

			if i < 0 {
				past[p.CardAccountId] += p.Amount
			} else {
				ahead[p.CardAccountId] += p.Amount
			}
		}
	}

	var total int64
	for id, debt := range owed {
		total += max(min(debt-ahead[id], past[id]), 0)
	}

	return total, nil
}
