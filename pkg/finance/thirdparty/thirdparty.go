// Package thirdparty handles entries that are paid by the user but belong to someone else
// (for example a purchase on the user's card for a relative). The user marks them with a tag
// named TagName. Marked entries stay in accounts and card statements, since the money really
// moved, but they are left out of the user's own spending (limits, month totals used by the
// projection and net worth walk-back, recurring expense detection) and listed as money to
// receive back. No table: the base tags do the marking (issue #181).
package thirdparty

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// TagName is the name of the tag that marks an entry as third-party spending.
const TagName = "De terceiros"

const (
	lookbackMonths = 12
	pageCount      = 1000
)

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

// FindTagId returns the id of the user's third-party tag (case and spaces ignored), if it exists.
func FindTagId(tags []*models.TransactionTag) (int64, bool) {
	for _, t := range tags {
		if !t.Deleted && strings.EqualFold(strings.TrimSpace(t.Name), TagName) {
			return t.TagId, true
		}
	}

	return 0, false
}

// ExcludeFilter returns the tag filter that leaves third-party entries out, or nil when the
// user has no such tag yet.
func ExcludeFilter(ctx context.Context, uid int64) ([]*models.TransactionTagFilter, error) {
	tags, err := services.TransactionTags.GetAllTagsByUid(coreContext(ctx), uid)
	if err != nil {
		return nil, err
	}

	id, ok := FindTagId(tags)
	if !ok {
		return nil, nil
	}

	return []*models.TransactionTagFilter{{TagIds: []int64{id}, Type: models.TRANSACTION_TAG_FILTER_NOT_HAS_ANY}}, nil
}

// AppendExclude adds, when asked, the filter that leaves third-party entries out to the filters
// already chosen. Filters are combined with AND, so the caller's choice still holds.
func AppendExclude(ctx context.Context, uid int64, filters []*models.TransactionTagFilter, asked bool) ([]*models.TransactionTagFilter, error) {
	if !asked {
		return filters, nil
	}

	exclude, err := ExcludeFilter(ctx, uid)
	if err != nil {
		return nil, err
	}

	return append(filters, exclude...), nil
}

// Entry is one third-party expense. Amount is in centavos.
type Entry struct {
	TransactionId int64  `json:"transactionId,string"`
	Time          int64  `json:"time"` // unix seconds
	Amount        int64  `json:"amount"`
	CategoryId    int64  `json:"categoryId"`
	AccountId     int64  `json:"accountId"`
	Comment       string `json:"comment"`
}

// Pending is the response of pending.json.
type Pending struct {
	Currency string  `json:"currency"`
	Total    int64   `json:"total"`
	TagFound bool    `json:"tagFound"`
	TagName  string  `json:"tagName"`
	Entries  []Entry `json:"entries"` // newest first
}

// Source reads the third-party expenses of the last months in the default currency.
type Source interface {
	Expenses(ctx context.Context, uid int64, from, to time.Time) (entries []Entry, currency string, tagFound bool, err error)
}

// BaseSource reads entries through the base services.
type BaseSource struct{}

// Expenses implements Source.
func (BaseSource) Expenses(ctx context.Context, uid int64, from, to time.Time) ([]Entry, string, bool, error) {
	c := coreContext(ctx)

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, "", false, err
	}

	tags, err := services.TransactionTags.GetAllTagsByUid(c, uid)
	if err != nil {
		return nil, "", false, err
	}

	id, found := FindTagId(tags)
	if !found {
		return []Entry{}, user.DefaultCurrency, false, nil
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, "", false, err
	}

	inDefault := make(map[int64]bool, len(accounts))
	for _, a := range accounts {
		inDefault[a.AccountId] = a.Currency == user.DefaultCurrency
	}

	filters := []*models.TransactionTagFilter{{TagIds: []int64{id}, Type: models.TRANSACTION_TAG_FILTER_HAS_ANY}}
	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(to.Unix()), utils.GetMinTransactionTimeFromUnixTime(from.Unix()),
		models.TRANSACTION_TYPE_EXPENSE, nil, nil, filters, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return nil, "", false, err
	}

	entries := make([]Entry, 0, len(transactions))
	for _, t := range transactions {
		if !inDefault[t.AccountId] {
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

	return entries, user.DefaultCurrency, true, nil
}

// AccountTotal is what the tagged expenses of one account add up to between from and to.
func AccountTotal(ctx context.Context, uid, accountId int64, from, to time.Time) (int64, error) {
	c := coreContext(ctx)

	tags, err := services.TransactionTags.GetAllTagsByUid(c, uid)
	if err != nil {
		return 0, err
	}

	id, found := FindTagId(tags)
	if !found {
		return 0, nil
	}

	filters := []*models.TransactionTagFilter{{TagIds: []int64{id}, Type: models.TRANSACTION_TAG_FILTER_HAS_ANY}}
	transactions, err := services.Transactions.GetAllSpecifiedTransactions(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(to.Unix()), utils.GetMinTransactionTimeFromUnixTime(from.Unix()),
		models.TRANSACTION_TYPE_EXPENSE, nil, []int64{accountId}, filters, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, false)
	if err != nil {
		return 0, err
	}

	var total int64
	for _, t := range transactions {
		total += t.Amount
	}

	return total, nil
}

// Service builds the pending list.
type Service struct{ Source Source }

// Default wires the service to the base.
var Default = &Service{Source: BaseSource{}}

// Pending lists the third-party expenses of the last 12 months, newest first, with their sum.
func (s *Service) Pending(ctx context.Context, uid int64, now time.Time, loc *time.Location) (*Pending, error) {
	entries, currency, found, err := s.Source.Expenses(ctx, uid, now.In(loc).AddDate(0, -lookbackMonths, 0), now)
	if err != nil {
		return nil, err
	}

	result := &Pending{Currency: currency, TagFound: found, TagName: TagName, Entries: entries}
	for _, e := range entries {
		result.Total += e.Amount
	}

	sort.Slice(result.Entries, func(a, b int) bool { return result.Entries[a].Time > result.Entries[b].Time })

	return result, nil
}

// PendingHandler returns the third-party expenses of the current user.
func PendingHandler(c *core.WebContext) (any, *errs.Error) {
	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := Default.Pending(c, c.GetCurrentUid(), time.Now(), loc)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[thirdparty.PendingHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
