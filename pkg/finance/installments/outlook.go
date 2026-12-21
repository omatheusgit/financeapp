package installments

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// MaxOutlookMonths bounds the window of the outlook.
const MaxOutlookMonths = 36

// OutlookItem is one pending installment in a month.
type OutlookItem struct {
	PlanId      int64  `json:"planId,string"`
	Description string `json:"description"`
	Number      int    `json:"number"`
	Count       int    `json:"count"`
	Amount      int64  `json:"amount"`
}

// OutlookMonth is the installment load of one month, in centavos.
type OutlookMonth struct {
	Year  int           `json:"year"`
	Month int           `json:"month"`
	Total int64         `json:"total"`
	Items []OutlookItem `json:"items"`
}

// OutlookEnding says when the last installment of a plan falls due.
type OutlookEnding struct {
	PlanId      int64  `json:"planId,string"`
	Description string `json:"description"`
	LastYear    int    `json:"lastYear"`
	LastMonth   int    `json:"lastMonth"`
}

// Outlook is the response of outlook.json (issue #95): pending installments per month for the
// next months, the heaviest month (the bottleneck) and the plans that end inside the window.
type Outlook struct {
	Months []OutlookMonth `json:"months"`
	// Peak is the month with the largest total; nil when nothing is pending.
	Peak *OutlookMonth `json:"peak,omitempty"`
	// TotalPending is the sum of every pending installment of every plan, even past the window.
	TotalPending int64           `json:"totalPending"`
	Endings      []OutlookEnding `json:"endings"`
}

// BuildOutlook lists the installments not yet created as transactions that fall due from
// year/month on, for `months` months. created maps plan id to the numbers already created.
// Plans of any account type count: an installment on a credit card still weighs on the budget.
// The month of a due date is taken in the plan's own time zone, as the generator does.
func BuildOutlook(plans []*Plan, created map[int64][]int, year, month, months int) (*Outlook, error) {
	if months < 1 {
		months = 1
	}

	startKey := year*12 + month - 1
	result := &Outlook{Months: make([]OutlookMonth, months), Endings: []OutlookEnding{}}
	for i := range result.Months {
		key := startKey + i
		result.Months[i] = OutlookMonth{Year: key / 12, Month: key%12 + 1, Items: []OutlookItem{}}
	}

	for _, plan := range plans {
		parts, err := Split(plan.TotalAmount, plan.Count)
		if err != nil {
			return nil, err
		}

		done := make(map[int]bool, len(created[plan.PlanId]))
		for _, n := range created[plan.PlanId] {
			done[n] = true
		}

		lastKey := -1
		for n := plan.AlreadyPaid + 1; n <= plan.Count; n++ {
			if done[n] {
				continue
			}

			due := plan.DueDate(n)
			key := due.Year()*12 + int(due.Month()) - 1
			if key < startKey {
				continue // overdue and not generated yet: the generator will post it, not a future load
			}

			result.TotalPending += parts[n-1]
			lastKey = key

			if key-startKey < months {
				m := &result.Months[key-startKey]
				m.Total += parts[n-1]
				m.Items = append(m.Items, OutlookItem{PlanId: plan.PlanId, Description: plan.Description, Number: n, Count: plan.Count, Amount: parts[n-1]})
			}
		}

		if lastKey >= startKey && lastKey-startKey < months {
			result.Endings = append(result.Endings, OutlookEnding{PlanId: plan.PlanId, Description: plan.Description, LastYear: lastKey / 12, LastMonth: lastKey%12 + 1})
		}
	}

	for i := range result.Months {
		if result.Months[i].Total > 0 && (result.Peak == nil || result.Months[i].Total > result.Peak.Total) {
			m := result.Months[i]
			result.Peak = &m
		}
	}

	sortEndings(result.Endings)

	return result, nil
}

func sortEndings(e []OutlookEnding) {
	for i := 1; i < len(e); i++ {
		for j := i; j > 0 && endingKey(e[j]) < endingKey(e[j-1]); j-- {
			e[j], e[j-1] = e[j-1], e[j]
		}
	}
}

func endingKey(e OutlookEnding) int { return e.LastYear*12 + e.LastMonth }

// OutlookRequest is the query of outlook.json.
type OutlookRequest struct {
	Months int `form:"months" binding:"min=0,max=36"`
}

// PlanFilter keeps the plans that may be added up with each other.
type PlanFilter func(ctx context.Context, uid int64, plans []*Plan) ([]*Plan, error)

// DefaultCurrencyOnly keeps the plans whose account uses the user's default currency, since
// the monthly totals add amounts and the app has no exchange rate conversion here.
func DefaultCurrencyOnly(ctx context.Context, uid int64, plans []*Plan) ([]*Plan, error) {
	c, ok := ctx.(core.Context)
	if !ok {
		c = core.NewNullContext()
	}

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, err
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, err
	}

	currency := make(map[int64]string, len(accounts))
	for _, a := range accounts {
		currency[a.AccountId] = a.Currency
	}

	kept := make([]*Plan, 0, len(plans))
	for _, p := range plans {
		if currency[p.AccountId] == user.DefaultCurrency {
			kept = append(kept, p)
		}
	}

	return kept, nil
}

// LoadOutlook reads the plans of a user and builds the outlook from the month of now in loc.
// filter may be nil.
func LoadOutlook(ctx context.Context, store Store, filter PlanFilter, uid int64, now time.Time, loc *time.Location, months int) (*Outlook, error) {
	plans, err := store.ListActivePlans(ctx, uid)
	if err != nil {
		return nil, err
	}

	if filter != nil {
		if plans, err = filter(ctx, uid, plans); err != nil {
			return nil, err
		}
	}

	created := make(map[int64][]int, len(plans))
	for _, p := range plans {
		numbers, err := store.CreatedNumbers(ctx, p)
		if err != nil {
			return nil, err
		}
		created[p.PlanId] = numbers
	}

	local := now.In(loc)
	return BuildOutlook(plans, created, local.Year(), int(local.Month()), months)
}

// OutlookHandler returns the installment outlook of the current user, 12 months by default.
func OutlookHandler(c *core.WebContext) (any, *errs.Error) {
	var req OutlookRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	if req.Months == 0 {
		req.Months = 12
	}

	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	result, err := LoadOutlook(c, XormStore{}, DefaultCurrencyOnly, c.GetCurrentUid(), time.Now(), loc, req.Months)
	if err != nil {
		log.Errorf(c, "[installments.OutlookHandler] failed to build the outlook, because %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
