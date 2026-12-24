package recurring

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const (
	lookbackMonths = 7
	pageCount      = 1000
)

// Result is the response of detect.json. Amounts are in centavos.
type Result struct {
	Currency         string `json:"currency"`
	Items            []Item `json:"items"`
	MonthlyTotal     int64  `json:"monthlyTotal"`
	AnnualTotal      int64  `json:"annualTotal"`
	PriceChangeCount int    `json:"priceChangeCount"`
}

// Source reads the expense entries of the last months, only from accounts in the default currency.
type Source interface {
	Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Entry, string, error)
}

// BaseSource reads entries through the base transaction service.
type BaseSource struct{}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// Expenses implements Source.
func (BaseSource) Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Entry, string, error) {
	c := coreContext(ctx)

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, "", err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, "", err
	}

	inDefault := make(map[int64]bool, len(accounts))
	for _, a := range accounts {
		inDefault[a.AccountId] = a.Currency == user.DefaultCurrency
	}

	exclude, err := thirdparty.ExcludeFilter(ctx, uid)
	if err != nil {
		return nil, "", err
	}

	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(to.Unix()), utils.GetMinTransactionTimeFromUnixTime(from.Unix()),
		models.TRANSACTION_TYPE_EXPENSE, nil, nil, exclude, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return nil, "", err
	}

	entries := make([]Entry, 0, len(transactions))
	for _, t := range transactions {
		// The expense of an informed card statement repeats every month but is not a subscription.
		if !inDefault[t.AccountId] || strings.HasPrefix(t.Comment, cards.DeclaredCommentPrefix) {
			continue
		}

		entries = append(entries, Entry{
			TransactionId: t.TransactionId,
			Time:          utils.GetUnixTimeFromTransactionTime(t.TransactionTime),
			Amount:        t.Amount,
			CategoryId:    t.CategoryId,
			AccountId:     t.AccountId,
			Comment:       t.Comment,
		})
	}

	return entries, user.DefaultCurrency, nil
}

// Service builds the recurring expense list.
type Service struct {
	Source Source
	// Installments is optional: what an installment plan posted ends with the plan, so it is
	// not a subscription.
	Installments Installments
}

// Installments reads the transactions posted by installment plans.
type Installments interface {
	TransactionIds(ctx context.Context, uid int64) ([]int64, error)
}

// Default wires the service to the base.
var Default = &Service{Source: BaseSource{}, Installments: installments.XormStore{}}

// Detect lists the recurring expenses seen in the last months.
func (s *Service) Detect(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*Result, error) {
	entries, currency, err := s.Source.Expenses(ctx, uid, now.In(loc).AddDate(0, -lookbackMonths, 0), now)
	if err != nil {
		return nil, err
	}

	if s.Installments != nil {
		ids, err := s.Installments.TransactionIds(ctx, uid)
		if err != nil {
			return nil, err
		}

		posted := make(map[int64]bool, len(ids))
		for _, id := range ids {
			posted[id] = true
		}

		entries = slices.DeleteFunc(entries, func(e Entry) bool { return posted[e.TransactionId] })
	}

	result := &Result{Currency: currency, Items: Detect(entries, now, loc)}
	for _, item := range result.Items {
		result.MonthlyTotal += item.MonthlyCost
		result.AnnualTotal += item.AnnualCost
		if item.PriceChanged && item.Status == StatusActive {
			result.PriceChangeCount++
		}
	}

	return result, nil
}

// DetectHandler returns the recurring expenses of the current user.
func DetectHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Detect(c, c.GetCurrentUid(), time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[recurring.DetectHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
