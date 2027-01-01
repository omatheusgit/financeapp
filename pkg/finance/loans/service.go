package loans

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// Terms are the editable fields of a loan.
type Terms struct {
	Person         string `json:"person"`
	Description    string `json:"description"`
	InterestMode   string `json:"interestMode"` // empty means none
	InterestRateBp int    `json:"interestRateBp"`
	TotalAmount    int64  `json:"totalAmount"` // only for the "total" mode: principal plus interest
	Count          int    `json:"count"`       // 0 means 1
	DueDay         int    `json:"dueDay"`      // 0 means no due date
	FirstDueYear   int    `json:"firstDueYear"`
	FirstDueMonth  int    `json:"firstDueMonth"`
}

// AddRequest is the body of add.json. At most one source may be set, and none for a sale.
type AddRequest struct {
	Terms
	Kind            string `json:"kind"`
	PrincipalAmount int64  `json:"principalAmount"` // 0 takes the amount of the linked entry or purchase
	// SourceAccountId books a new expense: the money leaves this account now.
	SourceAccountId int64 `json:"sourceAccountId,string"`
	CategoryId      int64 `json:"categoryId,string"`
	Time            int64 `json:"time"` // of the new expense, unix seconds; 0 means now
	// SourceTransactionId links an expense already in the ledger. An entry posted by an
	// installment plan links the whole purchase.
	SourceTransactionId int64 `json:"sourceTransactionId,string"`
	// SourcePlanId links a card purchase paid in installments.
	SourcePlanId int64 `json:"sourcePlanId,string"`
}

// ModifyRequest is the body of modify.json. It replaces every editable field.
type ModifyRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
	// PrincipalAmount 0 keeps it. It only changes on a loan that has no payment and no ledger entry.
	PrincipalAmount int64 `json:"principalAmount"`
	Terms
}

// PaymentRequest is the body of payments/add.json.
type PaymentRequest struct {
	Id                 int64 `json:"id,string" binding:"required,min=1"`
	Amount             int64 `json:"amount" binding:"required,min=1"`
	AccountId          int64 `json:"accountId,string" binding:"required,min=1"`
	Time               int64 `json:"time"`
	CategoryId         int64 `json:"categoryId,string"`
	InterestCategoryId int64 `json:"interestCategoryId,string"`
}

// InterestRequest is the body of interest/add.json.
type InterestRequest struct {
	Id     int64 `json:"id,string" binding:"required,min=1"`
	Amount int64 `json:"amount" binding:"required,min=1"`
	Time   int64 `json:"time"`
}

// WriteOffRequest is the body of write_off.json.
type WriteOffRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
	// AccountId books the loss; 0 takes the source account. Never a credit card.
	AccountId         int64 `json:"accountId,string"`
	ExpenseCategoryId int64 `json:"expenseCategoryId,string"`
	IncomeCategoryId  int64 `json:"incomeCategoryId,string"`
	Time              int64 `json:"time"`
}

// View is a loan with everything computed for the screen.
type View struct {
	*Loan
	Totals
	State        string        `json:"state"`      // received, written_off, late, due_today or open
	Incomplete   bool          `json:"incomplete"` // saved without the person's name
	Installments []Installment `json:"installments"`
	Events       []*Event      `json:"events"`
}

// Reminder is an installment due today or late.
type Reminder struct {
	LoanId      int64  `json:"loanId,string"`
	Person      string `json:"person"`
	Description string `json:"description"`
	Number      int    `json:"number"`
	Count       int    `json:"count"`
	DueDate     string `json:"dueDate"`
	Amount      int64  `json:"amount"` // still missing on that installment
	State       string `json:"state"`
}

// Unlinked is a tagged expense with no loan record, which the screen can offer to turn into one.
type Unlinked struct {
	thirdparty.Entry
	PlanId int64 `json:"planId,string"` // set for an installment of a purchase
}

// Summary is the response of summary.json.
type Summary struct {
	Currency       string     `json:"currency"`
	TotalRemaining int64      `json:"totalRemaining"`
	Loans          []*View    `json:"loans"`
	Reminders      []Reminder `json:"reminders"`
	Unlinked       []Unlinked `json:"unlinked"`
}

// Change is what a call did, for the audit trail.
type Change struct {
	View     *View
	Replayed bool
	Event    *Event
	Entries  []*models.Transaction // ledger entries created
	Reduced  []reduction           // expenses that lost a part to one of them
}

// Service implements the module on the base ledger.
type Service struct {
	Plans   installments.XormStore
	Pending *thirdparty.Service
}

// Default is the service of the running app.
var Default = &Service{Pending: thirdparty.Default}

func init() {
	installments.PlanShare = Default.PlanShare
	installments.PlanOthers = Default.PlanOthers
	installments.CheckLoweredTotal = Default.CheckPurchaseTotal
}

// planLoan returns the loan that splits the installments of a purchase. A deleted loan stops doing
// it only when nothing had happened to it (it was a mistake).
func planLoan(ctx context.Context, uid, planId int64) (*Loan, error) {
	loans, err := loansOfPlan(ctx, uid, planId)
	if err != nil {
		return nil, err
	}

	slices.SortStableFunc(loans, func(a, b *Loan) int {
		if a.Deleted == b.Deleted {
			return 0
		}
		if a.Deleted {
			return 1
		}
		return -1
	})

	for _, loan := range loans {
		splits, err := stillSplits(ctx, loan)
		if err != nil {
			return nil, err
		}
		if splits {
			return loan, nil
		}
	}

	return nil, nil
}

// stillSplits reports whether the loan still marks the installments of its purchase as lent.
func stillSplits(ctx context.Context, loan *Loan) (bool, error) {
	if !loan.Deleted || loan.Status == StatusWrittenOff {
		return true, nil
	}

	events, err := listEvents(ctx, loan.Uid, loan.LoanId)
	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(events, func(e *Event) bool { return e.Kind == EventPayment }), nil
}

// PlanOthers is what someone else pays back of an installment, without writing anything.
func (s *Service) PlanOthers(ctx context.Context, plan *installments.Plan, number int, amount int64) (int64, error) {
	_, part, err := s.lentPart(ctx, plan, number)

	return min(part, amount), err
}

// lentPart returns the loan that splits a purchase and its part of one installment; 0 without one.
func (s *Service) lentPart(ctx context.Context, plan *installments.Plan, number int) (*Loan, int64, error) {
	loan, err := planLoan(ctx, plan.Uid, plan.PlanId)
	if err != nil || loan == nil {
		return nil, 0, err
	}

	part, err := InstallmentShare(loan.PrincipalAmount, plan.TotalAmount, plan.Count, number)

	return loan, part, err
}

// PlanShare implements installments.PlanShare for the installments posted after the loan was made.
func (s *Service) PlanShare(ctx context.Context, plan *installments.Plan, number int, amount int64) (installments.Share, error) {
	var share installments.Share

	loan, part, err := s.lentPart(ctx, plan, number)
	if err != nil || part == 0 {
		return share, err
	}

	tagId, err := ensureTag(ctx, plan.Uid)
	if err != nil {
		return share, err
	}

	share.TagId, share.Amount = tagId, min(part, amount)
	share.Record = func(sess datastore.DatabaseSession, ownId, partId int64) error {
		_, err := sess.Insert(&Split{PartTransactionId: partId, Uid: plan.Uid, TransactionId: ownId, LoanId: loan.LoanId,
			CreatedUnixTime: time.Now().Unix()})
		return err
	}

	return share, nil
}

// CheckPurchaseTotal implements installments.CheckLoweredTotal: the amount lent out of a purchase
// cannot be above its total (ADR-0037). The error carries that amount for the screen. Only the
// loan that splits the installments (planLoan) holds the total.
func (s *Service) CheckPurchaseTotal(ctx context.Context, uid, planId, total int64) error {
	loan, err := planLoan(ctx, uid, planId)
	if err != nil || loan == nil {
		return err
	}

	if total < loan.PrincipalAmount {
		return errs.NewErrorWithContext(ErrPurchaseBelowLent, map[string]any{"lentAmount": loan.PrincipalAmount})
	}

	return nil
}

// apply validates the terms and copies them into the loan.
func (t Terms) apply(loan *Loan) error {
	loan.Person = strings.TrimSpace(t.Person)
	loan.Description = strings.TrimSpace(t.Description)

	if len([]rune(loan.Person)) > MaxPersonLength || len([]rune(loan.Description)) > MaxDescriptionLength {
		return ErrLoanValues
	}

	loan.InstallmentCount = max(t.Count, 1)
	if t.Count < 0 || t.DueDay < 0 || t.DueDay > 31 {
		return ErrLoanValues
	}

	loan.DueDay, loan.FirstDueYear, loan.FirstDueMonth = t.DueDay, 0, 0
	if t.DueDay > 0 {
		if t.FirstDueMonth < 1 || t.FirstDueMonth > 12 || t.FirstDueYear < 2000 || t.FirstDueYear > 2200 {
			return ErrLoanValues
		}
		loan.FirstDueYear, loan.FirstDueMonth = t.FirstDueYear, t.FirstDueMonth
	}

	loan.InterestMode = t.InterestMode
	if loan.InterestMode == "" {
		loan.InterestMode = InterestNone
	}

	loan.InterestRateBp = 0
	if loan.InterestMode == InterestMonthly || loan.InterestMode == InterestYearly {
		loan.InterestRateBp = t.InterestRateBp
	}

	interest, err := Interest(loan.InterestMode, loan.PrincipalAmount, loan.InterestRateBp, t.TotalAmount, loan.InstallmentCount)
	if err != nil {
		return err
	}
	loan.InterestAmount = interest

	// every installment needs at least one centavo
	if loan.PrincipalAmount+interest < int64(loan.InstallmentCount) {
		return ErrLoanValues
	}

	return nil
}

func eventTime(unix int64, now time.Time) time.Time {
	if unix <= 0 {
		return now
	}

	return time.Unix(unix, 0).In(now.Location())
}

func label(loan *Loan) string {
	for _, text := range []string{loan.Person, loan.Description} {
		if text != "" {
			return " - " + text
		}
	}

	return ""
}

// replayIfStored answers a request that failed with the loan its key already created something for:
// a concurrent copy of it committed first, so this one saw the changed state (already used, nothing
// left, loan changed). It must only be used when this request committed nothing.
func (s *Service) replayIfStored(ctx context.Context, uid int64, scope, key string, now time.Time, change **Change, err *error) {
	loanId, found, lookupErr := lookupKey(coreContext(ctx), uid, scope, key)
	if lookupErr != nil || !found {
		return
	}

	*change, *err = s.replay(ctx, uid, loanId, now)
}

// Add creates a loan. now carries the client's time zone.
func (s *Service) Add(ctx context.Context, uid int64, req AddRequest, key string, now time.Time) (change *Change, err error) {
	committed := false
	defer func() {
		if err != nil && !committed {
			s.replayIfStored(ctx, uid, idempotency.ScopeLoan, key, now, &change, &err)
		}
	}()

	// a replay is answered before validation: the source now belongs to the loan it created
	if loanId, found, err := lookupKey(coreContext(ctx), uid, idempotency.ScopeLoan, key); err != nil {
		return nil, err
	} else if found {
		return s.replay(ctx, uid, loanId, now)
	}

	if req.Kind != KindLoan && req.Kind != KindSale {
		return nil, ErrLoanValues
	}

	sources := 0
	for _, id := range []int64{req.SourceAccountId, req.SourceTransactionId, req.SourcePlanId} {
		if id < 0 {
			return nil, ErrSourceNotAllowed
		}
		if id > 0 {
			sources++
		}
	}
	if sources > 1 || (sources > 0 && req.Kind == KindSale) {
		return nil, ErrSourceNotAllowed
	}

	loanId, err := newId()
	if err != nil {
		return nil, err
	}

	loan := &Loan{LoanId: loanId, Uid: uid, Kind: req.Kind, PrincipalAmount: req.PrincipalAmount, Status: StatusOpen,
		CreatedUnixTime: now.Unix(), UpdatedUnixTime: now.Unix()}

	original, err := s.linkSource(ctx, loan, req)
	if err != nil {
		return nil, err
	}

	if err := req.Terms.apply(loan); err != nil {
		return nil, err
	}

	var transactions []*models.Transaction
	var tagIds map[int][]int64
	var removeTagId int64
	var reduced []reduction

	// only part of the linked entry is someone else's: that part becomes its own tagged entry
	if original != nil {
		part, ids, remove, err := partOf(ctx, original, loan.PrincipalAmount)
		if err != nil {
			return nil, err
		}

		transactions, tagIds, removeTagId = []*models.Transaction{part}, map[int][]int64{0: ids}, remove
		reduced = []reduction{{original.TransactionId, original.Amount, original.Amount - part.Amount}}
	}

	if req.SourceAccountId > 0 {
		source, err := account(ctx, uid, req.SourceAccountId, false)
		if err != nil {
			return nil, err
		}
		// lending is an outflow, and a savings box never goes negative (ADR-0030)
		if err := savings.CheckBoxOutflow(source, loan.PrincipalAmount); err != nil {
			return nil, err
		}

		loan.SourceAccountId = req.SourceAccountId
		transactions, tagIds, err = buildEntries(ctx, uid, eventTime(req.Time, now), []entry{{
			tagged: true, amount: loan.PrincipalAmount, accountId: req.SourceAccountId, categoryId: req.CategoryId,
			comment: "Fiado" + label(loan),
		}})
		if err != nil {
			return nil, err
		}
	}

	storedId, replayed, err := commit(ctx, uid, idempotency.ScopeLoan, key, loan.LoanId, transactions, tagIds, func(sess datastore.DatabaseSession) error {
		if len(transactions) > 0 {
			loan.SourceTransactionId = transactions[0].TransactionId
		}

		if original != nil {
			if err := recordSplit(sess, loan, original, transactions[0], removeTagId); err != nil {
				return err
			}
		}

		_, err := sess.Insert(loan)
		return err
	})
	if err != nil {
		return nil, err
	}
	if replayed {
		return s.replay(ctx, uid, storedId, now)
	}
	committed = true

	parts, lowered, err := s.markSource(ctx, loan)
	if err != nil {
		return nil, err
	}

	view, err := s.view(ctx, loan, now)

	return &Change{View: view, Entries: append(transactions, parts...), Reduced: append(reduced, lowered...)}, err
}

// linkSource fills the source and the default principal of a loan linked to the ledger. It returns
// the entry to split when only part of it is lent.
func (s *Service) linkSource(ctx context.Context, loan *Loan, req AddRequest) (*models.Transaction, error) {
	c := coreContext(ctx)
	planId := req.SourcePlanId
	var original *models.Transaction
	var linkedId int64

	if req.SourceTransactionId > 0 {
		t, err := services.Transactions.GetTransactionByTransactionId(c, loan.Uid, req.SourceTransactionId)
		if errors.Is(err, errs.ErrTransactionNotFound) {
			return nil, ErrSourceNotAllowed
		} else if err != nil {
			return nil, err
		}
		if t.Type != models.TRANSACTION_DB_TYPE_EXPENSE || t.Amount <= 0 {
			return nil, ErrSourceNotAllowed
		}
		if _, err := account(ctx, loan.Uid, t.AccountId, false); err != nil {
			return nil, err
		}

		plans, err := s.Plans.PlanIdsByTransaction(ctx, loan.Uid)
		if err != nil {
			return nil, err
		}

		// a part split off an installment stands for the whole purchase, like the entry it came from
		splits, err := listSplits(ctx, loan.Uid)
		if err != nil {
			return nil, err
		}
		originalId := t.TransactionId
		for _, split := range splits {
			if split.PartTransactionId == t.TransactionId {
				originalId = split.TransactionId
			}
		}

		if id := plans[originalId]; id > 0 {
			active, err := s.activePlan(ctx, loan.Uid, id)
			if err != nil {
				return nil, err
			}
			if active != nil {
				planId = id
			}
		}

		if planId == 0 {
			linkedId, loan.SourceAccountId = t.TransactionId, t.AccountId
			if loan.PrincipalAmount == 0 {
				loan.PrincipalAmount = t.Amount
			}
			if loan.PrincipalAmount > t.Amount {
				return nil, ErrPrincipalAboveExpense
			}
			if loan.PrincipalAmount > 0 && loan.PrincipalAmount < t.Amount {
				original = t // the loan will point to the new part
			} else {
				loan.SourceTransactionId = t.TransactionId
			}
		}
	}

	if planId > 0 {
		plan, err := s.activePlan(ctx, loan.Uid, planId)
		if err != nil {
			return nil, err
		}
		if plan == nil {
			return nil, ErrSourceNotAllowed
		}
		if _, err := account(ctx, loan.Uid, plan.AccountId, false); err != nil {
			return nil, err
		}

		loan.SourcePlanId, loan.SourceAccountId = plan.PlanId, plan.AccountId
		if loan.PrincipalAmount == 0 {
			loan.PrincipalAmount = plan.TotalAmount
		}
		if loan.PrincipalAmount > plan.TotalAmount {
			return nil, ErrPrincipalAboveExpense
		}
	}

	if linkedId == 0 && loan.SourcePlanId == 0 {
		return nil, nil
	}

	existing, err := listLoans(ctx, loan.Uid)
	if err != nil {
		return nil, err
	}

	for _, other := range existing {
		if (loan.SourcePlanId > 0 && other.SourcePlanId == loan.SourcePlanId) ||
			(linkedId > 0 && other.SourceTransactionId == linkedId) {
			return nil, ErrSourceAlreadyUsed
		}
	}

	return original, nil
}

func (s *Service) activePlan(ctx context.Context, uid, planId int64) (*installments.Plan, error) {
	plans, err := s.Plans.ListActivePlans(ctx, uid)
	if err != nil {
		return nil, err
	}

	for _, p := range plans {
		if p.PlanId == planId {
			return p, nil
		}
	}

	return nil, nil
}

// markSource marks what belongs to the loan in the entries already posted: the linked entry, or the
// share of each installment (later ones are split when they are created, see PlanShare). It is safe
// to run again: a share already split off is not split twice.
func (s *Service) markSource(ctx context.Context, loan *Loan) (parts []*models.Transaction, reduced []reduction, err error) {
	if loan.SourcePlanId == 0 {
		if loan.SourceTransactionId == 0 {
			return nil, nil, nil
		}

		found, err := services.Transactions.GetTransactionsByTransactionIds(coreContext(ctx), loan.Uid, []int64{loan.SourceTransactionId})
		if err != nil || len(found) == 0 {
			return nil, nil, err // deleted from the ledger since
		}

		return nil, nil, tagExisting(ctx, loan.Uid, []int64{loan.SourceTransactionId})
	}

	plan, err := s.Plans.GetPlanByStoredId(ctx, loan.Uid, strconv.FormatInt(loan.SourcePlanId, 10))
	if err != nil {
		return nil, nil, err
	}

	entries, err := s.Plans.PostedEntries(ctx, loan.Uid, loan.SourcePlanId)
	if err != nil {
		return nil, nil, err
	}

	splits, err := listSplits(ctx, loan.Uid)
	if err != nil {
		return nil, nil, err
	}

	var whole []int64

	for _, e := range entries {
		// entries deleted from the ledger since are not returned, so they are skipped
		found, err := services.Transactions.GetTransactionsByTransactionIds(coreContext(ctx), loan.Uid, []int64{e.TransactionId})
		if err != nil {
			return nil, nil, err
		}
		if len(found) == 0 {
			continue
		}
		t := found[0]

		share, err := InstallmentShare(loan.PrincipalAmount, plan.TotalAmount, plan.Count, e.Number)
		if err != nil {
			return nil, nil, err
		}

		// parts split off before (by a loan deleted since) count for this one and are now its own
		for _, split := range splits {
			if split.TransactionId != t.TransactionId {
				continue
			}

			old, err := services.Transactions.GetTransactionsByTransactionIds(coreContext(ctx), loan.Uid, []int64{split.PartTransactionId})
			if err != nil {
				return nil, nil, err
			}
			if len(old) > 0 {
				share -= old[0].Amount
			}
			if split.LoanId != loan.LoanId {
				split.LoanId = loan.LoanId
				if _, err := userDB(loan.Uid).NewSession(coreContext(ctx)).ID(split.PartTransactionId).Cols("loan_id").Update(split); err != nil {
					return nil, nil, err
				}
			}
		}

		switch {
		case share <= 0:
		case share >= t.Amount:
			whole = append(whole, t.TransactionId)
		default:
			part, err := splitPosted(ctx, loan, t, share)
			if err != nil {
				return nil, nil, err
			}
			parts = append(parts, part)
			reduced = append(reduced, reduction{t.TransactionId, t.Amount, t.Amount - share})
		}
	}

	return parts, reduced, tagExisting(ctx, loan.Uid, whole)
}

// replay answers a repeated request with the loan as it is now, finishing the marking in case the
// first attempt failed after saving.
func (s *Service) replay(ctx context.Context, uid, loanId int64, now time.Time) (*Change, error) {
	loan, err := getLoan(ctx, uid, loanId)
	if err != nil {
		return nil, err
	}

	if _, _, err := s.markSource(ctx, loan); err != nil {
		return nil, err
	}

	view, err := s.view(ctx, loan, now)

	return &Change{View: view, Replayed: true}, err
}

func buildView(loan *Loan, events []*Event, now time.Time) (*View, error) {
	totals, list, err := Compute(loan, events, now)
	if err != nil {
		return nil, err
	}

	if events == nil {
		events = []*Event{}
	}

	return &View{Loan: loan, Totals: totals, State: loanState(loan, totals, list), Incomplete: loan.Person == "",
		Installments: list, Events: events}, nil
}

func (s *Service) view(ctx context.Context, loan *Loan, now time.Time) (*View, error) {
	events, err := listEvents(ctx, loan.Uid, loan.LoanId)
	if err != nil {
		return nil, err
	}

	return buildView(loan, events, now)
}

// Get returns one loan with its schedule.
func (s *Service) Get(ctx context.Context, uid, loanId int64, now time.Time) (*View, error) {
	loan, err := getLoan(ctx, uid, loanId)
	if err != nil {
		return nil, err
	}

	return s.view(ctx, loan, now)
}

// Summary lists the loans, what is still to receive, the reminders and the unlinked entries. now
// carries the client's time zone.
func (s *Service) Summary(ctx context.Context, uid int64, now time.Time) (*Summary, error) {
	loans, err := listLoans(ctx, uid)
	if err != nil {
		return nil, err
	}

	events, err := listEvents(ctx, uid, 0)
	if err != nil {
		return nil, err
	}

	byLoan := map[int64][]*Event{}
	for _, e := range events {
		byLoan[e.LoanId] = append(byLoan[e.LoanId], e)
	}

	pending, err := s.Pending.Pending(ctx, uid, now, now.Location())
	if err != nil {
		return nil, err
	}

	planOf, err := s.Plans.PlanIdsByTransaction(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := &Summary{Currency: pending.Currency, Loans: []*View{}, Reminders: []Reminder{}, Unlinked: []Unlinked{}}
	linkedEntries, linkedPlans := map[int64]bool{}, map[int64]bool{}

	for _, loan := range loans {
		linkedEntries[loan.SourceTransactionId] = true
		linkedPlans[loan.SourcePlanId] = true

		view, err := buildView(loan, byLoan[loan.LoanId], now)
		if err != nil {
			return nil, err
		}

		result.Loans = append(result.Loans, view)
		result.TotalRemaining += view.Remaining

		for _, item := range view.Installments {
			if item.State == StateLate || item.State == StateDueToday {
				result.Reminders = append(result.Reminders, Reminder{LoanId: loan.LoanId, Person: loan.Person, Description: loan.Description,
					Number: item.Number, Count: loan.InstallmentCount, DueDate: item.DueDate, Amount: item.Amount - item.PaidAmount, State: item.State})
			}
		}
	}

	slices.SortStableFunc(result.Reminders, func(a, b Reminder) int { return strings.Compare(a.DueDate, b.DueDate) })

	splits, err := listSplits(ctx, uid)
	if err != nil {
		return nil, err
	}

	active := map[int64]bool{}
	for _, loan := range loans {
		active[loan.LoanId] = true
	}
	for _, split := range splits {
		if active[split.LoanId] {
			linkedEntries[split.PartTransactionId] = true
		}
		if id := planOf[split.TransactionId]; id > 0 {
			planOf[split.PartTransactionId] = id
		}
	}

	for _, e := range pending.Entries {
		planId := planOf[e.TransactionId]
		if linkedEntries[e.TransactionId] || (planId > 0 && linkedPlans[planId]) {
			continue
		}

		result.Unlinked = append(result.Unlinked, Unlinked{Entry: e, PlanId: planId})
	}

	return result, nil
}

// Modify replaces the editable fields. The principal, the kind and the source never change, and the
// total cannot fall below what was received.
func (s *Service) Modify(ctx context.Context, uid int64, req ModifyRequest, now time.Time) (before Loan, change *Change, err error) {
	loan, err := getLoan(ctx, uid, req.Id)
	if err != nil {
		return before, nil, err
	}

	before = *loan

	// given up: only who and what may still be corrected
	if loan.Status == StatusWrittenOff {
		terms := *loan
		if req.PrincipalAmount != 0 {
			terms.PrincipalAmount = req.PrincipalAmount
		}
		if err := req.Terms.apply(&terms); err != nil {
			return before, nil, err
		}

		kept := terms
		kept.Person, kept.Description = loan.Person, loan.Description
		if kept != *loan {
			return before, nil, ErrLoanWrittenOff
		}
	}

	if req.PrincipalAmount != 0 && req.PrincipalAmount != loan.PrincipalAmount {
		// the ledger already holds the old amount, and payments were split between it and interest
		events, err := listEvents(ctx, uid, loan.LoanId)
		if err != nil {
			return before, nil, err
		}
		if loan.SourceTransactionId > 0 || loan.SourcePlanId > 0 ||
			slices.ContainsFunc(events, func(e *Event) bool { return e.Kind == EventPayment }) {
			return before, nil, ErrPrincipalLocked
		}
		loan.PrincipalAmount = req.PrincipalAmount
	}

	if err := req.Terms.apply(loan); err != nil {
		return before, nil, err
	}
	loan.UpdatedUnixTime = now.Unix()

	view, err := s.view(ctx, loan, now)
	if err != nil {
		return before, nil, err
	}

	if view.Total < view.Received || view.Total > MaxAmount {
		return before, nil, ErrTotalBelowReceived
	}

	err = userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		return updateLoan(sess, loan, "person", "description", "principal_amount", "interest_amount", "interest_mode", "interest_rate_bp",
			"installment_count", "due_day", "first_due_year", "first_due_month")
	})

	return before, &Change{View: view}, err
}

// Delete removes the record. It never deletes or changes a ledger entry.
func (s *Service) Delete(ctx context.Context, uid, loanId int64, now time.Time) (*Loan, error) {
	loan, err := getLoan(ctx, uid, loanId)
	if err != nil {
		return nil, err
	}

	err = userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		version := loan.Version
		affected, err := sess.ID(loan.LoanId).Where("uid=? AND version=? AND deleted=?", uid, version, false).
			Cols("deleted", "version", "updated_unix_time").
			Update(&Loan{Deleted: true, Version: version + 1, UpdatedUnixTime: now.Unix()})
		if err != nil {
			return err
		}
		if affected != 1 {
			return ErrLoanChanged
		}

		return nil
	})

	return loan, err
}

// open returns a loan that can still change, with its view.
func (s *Service) open(ctx context.Context, uid, loanId int64, now time.Time) (*Loan, *View, error) {
	loan, err := getLoan(ctx, uid, loanId)
	if err != nil {
		return nil, nil, err
	}
	if loan.Status == StatusWrittenOff {
		return nil, nil, ErrLoanWrittenOff
	}

	view, err := s.view(ctx, loan, now)

	return loan, view, err
}

// finish reloads the loan after a write, or answers a replay.
func (s *Service) finish(ctx context.Context, uid, loanId int64, replayed bool, event *Event, entries []*models.Transaction, now time.Time) (*Change, error) {
	view, err := s.Get(ctx, uid, loanId, now)
	if err != nil {
		return nil, err
	}

	if replayed {
		return &Change{View: view, Replayed: true}, nil
	}

	return &Change{View: view, Event: event, Entries: entries}, nil
}

// AddPayment records money received. For a loan the principal comes back as a tagged income and
// the interest as an ordinary one; a sale is ordinary income.
func (s *Service) AddPayment(ctx context.Context, uid int64, req PaymentRequest, key string, now time.Time) (change *Change, err error) {
	committed := false
	defer func() {
		if err != nil && !committed {
			s.replayIfStored(ctx, uid, idempotency.ScopeLoanPayment, key, now, &change, &err)
		}
	}()

	if loanId, found, err := lookupKey(coreContext(ctx), uid, idempotency.ScopeLoanPayment, key); err != nil {
		return nil, err
	} else if found {
		return s.finish(ctx, uid, loanId, true, nil, nil, now)
	}

	loan, view, err := s.open(ctx, uid, req.Id, now)
	if err != nil {
		return nil, err
	}
	if req.Amount < 1 || req.Amount > view.Remaining {
		return nil, ErrAmountAboveOwed
	}
	if _, err := account(ctx, uid, req.AccountId, true); err != nil {
		return nil, err
	}

	eventId, err := newId()
	if err != nil {
		return nil, err
	}

	at := eventTime(req.Time, now)
	event := &Event{EventId: eventId, Uid: uid, LoanId: loan.LoanId, Kind: EventPayment, Amount: req.Amount,
		AccountId: req.AccountId, EventUnixTime: at.Unix(), CreatedUnixTime: now.Unix()}

	var entries []entry
	var tagged, ordinary int64

	event.PrincipalPart, event.InterestPart = SplitPayment(loan.PrincipalAmount, view.Received, req.Amount)
	if loan.Kind == KindSale {
		ordinary = req.Amount
	} else {
		tagged, ordinary = event.PrincipalPart, event.InterestPart
	}

	if tagged > 0 {
		entries = append(entries, entry{income: true, tagged: true, amount: tagged, accountId: req.AccountId,
			categoryId: req.CategoryId, comment: "Fiado recebido" + label(loan)})
	}
	if ordinary > 0 {
		categoryId, comment := req.InterestCategoryId, "Juros de fiado"
		if loan.Kind == KindSale {
			categoryId, comment = req.CategoryId, "Fiado recebido"
		}
		entries = append(entries, entry{income: true, amount: ordinary, accountId: req.AccountId,
			categoryId: categoryId, comment: comment + label(loan)})
	}

	transactions, tagIds, err := buildEntries(ctx, uid, at, entries)
	if err != nil {
		return nil, err
	}

	loan.UpdatedUnixTime = now.Unix()
	storedId, replayed, err := commit(ctx, uid, idempotency.ScopeLoanPayment, key, loan.LoanId, transactions, tagIds, func(sess datastore.DatabaseSession) error {
		if err := updateLoan(sess, loan); err != nil {
			return err
		}

		if tagged > 0 {
			event.PrincipalTransactionId = transactions[0].TransactionId
		}
		if ordinary > 0 {
			id := transactions[len(transactions)-1].TransactionId
			if loan.Kind == KindSale {
				event.PrincipalTransactionId = id
			} else {
				event.InterestTransactionId = id
			}
		}

		_, err := sess.Insert(event)
		return err
	})
	if err != nil {
		return nil, err
	}

	committed = true

	return s.finish(ctx, uid, storedId, replayed, event, transactions, now)
}

// AddInterest raises what is owed. It moves no money.
func (s *Service) AddInterest(ctx context.Context, uid int64, req InterestRequest, key string, now time.Time) (change *Change, err error) {
	committed := false
	defer func() {
		if err != nil && !committed {
			s.replayIfStored(ctx, uid, idempotency.ScopeLoanInterest, key, now, &change, &err)
		}
	}()

	if loanId, found, err := lookupKey(coreContext(ctx), uid, idempotency.ScopeLoanInterest, key); err != nil {
		return nil, err
	} else if found {
		return s.finish(ctx, uid, loanId, true, nil, nil, now)
	}

	loan, view, err := s.open(ctx, uid, req.Id, now)
	if err != nil {
		return nil, err
	}
	if req.Amount < 1 || req.Amount > MaxAmount-view.Total {
		return nil, ErrLoanValues
	}

	eventId, err := newId()
	if err != nil {
		return nil, err
	}

	event := &Event{EventId: eventId, Uid: uid, LoanId: loan.LoanId, Kind: EventInterest, Amount: req.Amount,
		InterestPart: req.Amount, EventUnixTime: eventTime(req.Time, now).Unix(), CreatedUnixTime: now.Unix()}

	loan.UpdatedUnixTime = now.Unix()
	storedId, replayed, err := commit(ctx, uid, idempotency.ScopeLoanInterest, key, loan.LoanId, nil, nil, func(sess datastore.DatabaseSession) error {
		if err := updateLoan(sess, loan); err != nil {
			return err
		}

		_, err := sess.Insert(event)
		return err
	})
	if err != nil {
		return nil, err
	}

	committed = true

	return s.finish(ctx, uid, storedId, replayed, event, nil, now)
}

// WriteOff gives up on what is left. When the ledger shows the money leaving (a loan with a linked
// expense or purchase), the unrecovered principal becomes the user's own spending: an ordinary
// expense and a tagged income of the same amount, so no balance changes. Unreceived interest just
// disappears.
func (s *Service) WriteOff(ctx context.Context, uid int64, req WriteOffRequest, key string, now time.Time) (change *Change, err error) {
	committed := false
	defer func() {
		if err != nil && !committed {
			s.replayIfStored(ctx, uid, idempotency.ScopeLoanWriteOff, key, now, &change, &err)
		}
	}()

	if loanId, found, err := lookupKey(coreContext(ctx), uid, idempotency.ScopeLoanWriteOff, key); err != nil {
		return nil, err
	} else if found {
		return s.finish(ctx, uid, loanId, true, nil, nil, now)
	}

	loan, view, err := s.open(ctx, uid, req.Id, now)
	if err != nil {
		return nil, err
	}
	if view.Remaining == 0 {
		return nil, ErrNothingToReceive
	}

	lost := max(loan.PrincipalAmount-view.Received, 0)
	backed, err := s.ledgerBacked(ctx, loan)
	if err != nil {
		return nil, err
	}

	var transactions []*models.Transaction
	var tagIds map[int][]int64

	if backed && lost > 0 {
		accountId := req.AccountId
		if accountId == 0 {
			accountId = loan.SourceAccountId
		}
		if _, err := account(ctx, uid, accountId, true); err != nil {
			return nil, err
		}

		transactions, tagIds, err = buildEntries(ctx, uid, eventTime(req.Time, now), []entry{
			// the income goes first, so a savings box never dips below zero in between
			{income: true, tagged: true, amount: lost, accountId: accountId, categoryId: req.IncomeCategoryId, comment: "Calote" + label(loan)},
			{amount: lost, accountId: accountId, categoryId: req.ExpenseCategoryId, comment: "Calote" + label(loan)},
		})
		if err != nil {
			return nil, err
		}
	}

	loan.Status = StatusWrittenOff
	loan.WrittenOffAmount = view.Remaining
	loan.WrittenOffUnixTime = eventTime(req.Time, now).Unix()
	loan.UpdatedUnixTime = now.Unix()

	storedId, replayed, err := commit(ctx, uid, idempotency.ScopeLoanWriteOff, key, loan.LoanId, transactions, tagIds, func(sess datastore.DatabaseSession) error {
		return updateLoan(sess, loan, "status", "written_off_amount", "written_off_unix_time")
	})
	if err != nil {
		return nil, err
	}

	committed = true

	return s.finish(ctx, uid, storedId, replayed, nil, transactions, now)
}

// ledgerBacked reports whether the lent money left an account the app follows.
func (s *Service) ledgerBacked(ctx context.Context, loan *Loan) (bool, error) {
	if loan.Kind != KindLoan {
		return false, nil
	}

	if loan.SourcePlanId > 0 {
		plan, err := s.activePlan(ctx, loan.Uid, loan.SourcePlanId)
		if err != nil || plan != nil {
			return plan != nil, err
		}

		entries, err := s.Plans.PostedEntries(ctx, loan.Uid, loan.SourcePlanId)
		return len(entries) > 0, err
	}

	if loan.SourceTransactionId == 0 {
		return false, nil
	}

	_, err := services.Transactions.GetTransactionByTransactionId(coreContext(ctx), loan.Uid, loan.SourceTransactionId)
	if errors.Is(err, errs.ErrTransactionNotFound) {
		return false, nil
	}

	return err == nil, err
}
