package bills

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

// Store persists bills and occurrences. The xorm implementation lives in store_xorm.go.
type Store interface {
	// ListBills returns the non-deleted bills of one user.
	ListBills(ctx context.Context, uid int64) ([]*Bill, error)
	// GetBill returns a non-deleted bill of uid, or nil.
	GetBill(ctx context.Context, uid, billId int64) (*Bill, error)
	AddBill(ctx context.Context, bill *Bill) error
	UpdateBill(ctx context.Context, bill *Bill) error
	DeleteBill(ctx context.Context, uid, billId int64) error

	// ListOccurrences returns the occurrences of uid in year/month.
	ListOccurrences(ctx context.Context, uid int64, year, month int) ([]*Occurrence, error)
	// ListUnpaidOccurrences returns the unpaid occurrences of one bill.
	ListUnpaidOccurrences(ctx context.Context, uid, billId int64) ([]*Occurrence, error)
	// ListUnpaidBefore returns the unpaid occurrences of uid in the months before year/month.
	ListUnpaidBefore(ctx context.Context, uid int64, year, month int) ([]*Occurrence, error)
	// GetOccurrence returns an occurrence of uid, or nil.
	GetOccurrence(ctx context.Context, uid, occurrenceId int64) (*Occurrence, error)
	// ClaimOccurrence inserts the occurrence for (bill, month). It returns false, nil when it
	// already exists, so generating twice never creates a duplicate.
	ClaimOccurrence(ctx context.Context, occ *Occurrence) (bool, error)
	// UpdateOccurrence stores the schedule (due date, expected amount) and payment fields.
	UpdateOccurrence(ctx context.Context, occ *Occurrence) error
	// ClaimPayment marks an unpaid occurrence as paid and reports whether this call did it.
	ClaimPayment(ctx context.Context, uid, occurrenceId int64) (bool, error)
	DeleteOccurrence(ctx context.Context, uid, occurrenceId int64) error
}

// References checks that an account and a category belong to the user and can be used by a bill.
type References interface {
	CheckAccount(ctx context.Context, uid, accountId int64) *errs.Error
	CheckCategory(ctx context.Context, uid, categoryId int64) *errs.Error
}

// Service holds the bill rules.
type Service struct {
	Store      Store
	References References
	Expenses   Expenses
}

// BillInput is what the user sends to add or edit a bill. Account and category are optional (0).
type BillInput struct {
	Name           string
	ExpectedAmount int64
	DueDay         int
	AccountId      int64
	CategoryId     int64
	StartYear      int
	StartMonth     int
	EndYear        int
	EndMonth       int
	Active         bool
}

// OccurrenceView is one bill in the asked month.
type OccurrenceView struct {
	OccurrenceId   int64  `json:"id,string"`
	BillId         int64  `json:"billId,string"`
	Name           string `json:"name"`
	AccountId      int64  `json:"accountId,string"`
	CategoryId     int64  `json:"categoryId,string"`
	Year           int    `json:"year"`
	Month          int    `json:"month"`
	DueUnixTime    int64  `json:"dueUnixTime"`
	ExpectedAmount int64  `json:"expectedAmount"`
	Paid           bool   `json:"paid"`
	PaidAmount     int64  `json:"paidAmount"`
	PaidUnixTime   int64  `json:"paidUnixTime"`
	// HasExpense tells that paying created an entry, which unmarking deletes.
	HasExpense bool `json:"hasExpense"`
	Overdue    bool `json:"overdue"`
}

var errBillNotFound = errInvalid("bill not found")
var errOccurrenceNotFound = errInvalid("occurrence not found")

func (in BillInput) apply(b *Bill) {
	b.Name = in.Name
	b.ExpectedAmount = in.ExpectedAmount
	b.DueDay = in.DueDay
	b.AccountId = in.AccountId
	b.CategoryId = in.CategoryId
	b.StartYear = in.StartYear
	b.StartMonth = in.StartMonth
	b.EndYear = in.EndYear
	b.EndMonth = in.EndMonth
	b.Active = in.Active
}

// checkBill validates b. keptAccountId and keptCategoryId are the links the bill already had:
// hiding an account or category later must not block editing the rest of the bill.
func (s *Service) checkBill(ctx context.Context, b *Bill, keptAccountId, keptCategoryId int64) *errs.Error {
	if err := b.Validate(); err != nil {
		return errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if b.AccountId != 0 && b.AccountId != keptAccountId {
		if e := s.References.CheckAccount(ctx, b.Uid, b.AccountId); e != nil {
			return e
		}
	}

	if b.CategoryId != 0 && b.CategoryId != keptCategoryId {
		if e := s.References.CheckCategory(ctx, b.Uid, b.CategoryId); e != nil {
			return e
		}
	}

	return nil
}

// ListBills returns the bills of uid.
func (s *Service) ListBills(ctx context.Context, uid int64) ([]*Bill, *errs.Error) {
	bills, err := s.Store.ListBills(ctx, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	if bills == nil {
		bills = []*Bill{}
	}

	return bills, nil
}

// AddBill creates a bill for uid.
func (s *Service) AddBill(ctx context.Context, uid int64, in BillInput) (*Bill, *errs.Error) {
	bill := &Bill{Uid: uid}
	in.apply(bill)

	if e := s.checkBill(ctx, bill, 0, 0); e != nil {
		return nil, e
	}

	if err := s.Store.AddBill(ctx, bill); err != nil {
		return nil, errs.ErrOperationFailed
	}

	return bill, nil
}

// UpdateBill edits a bill of uid. Unpaid occurrences follow the new amount and due day, and
// unpaid occurrences outside the new active months are removed; paid ones are history and stay.
func (s *Service) UpdateBill(ctx context.Context, uid, billId int64, in BillInput, loc *time.Location) (*Bill, *errs.Error) {
	bill, err := s.Store.GetBill(ctx, uid, billId)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	if bill == nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errBillNotFound)
	}

	keptAccountId, keptCategoryId := bill.AccountId, bill.CategoryId
	in.apply(bill)

	if e := s.checkBill(ctx, bill, keptAccountId, keptCategoryId); e != nil {
		return nil, e
	}

	if err := s.Store.UpdateBill(ctx, bill); err != nil {
		return nil, errs.ErrOperationFailed
	}

	unpaid, err := s.Store.ListUnpaidOccurrences(ctx, uid, billId)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	for _, occ := range unpaid {
		if !bill.ActiveIn(occ.ReferenceYear, occ.ReferenceMonth) {
			if err := s.Store.DeleteOccurrence(ctx, uid, occ.OccurrenceId); err != nil {
				return nil, errs.ErrOperationFailed
			}
			continue
		}

		occ.ExpectedAmount = bill.ExpectedAmount
		occ.DueUnixTime = DueDate(occ.ReferenceYear, occ.ReferenceMonth, bill.DueDay, loc).Unix()

		if err := s.Store.UpdateOccurrence(ctx, occ); err != nil {
			return nil, errs.ErrOperationFailed
		}
	}

	return bill, nil
}

// DeleteBill soft-deletes a bill of uid and removes its unpaid occurrences.
func (s *Service) DeleteBill(ctx context.Context, uid, billId int64) *errs.Error {
	bill, err := s.Store.GetBill(ctx, uid, billId)
	if err != nil {
		return errs.ErrOperationFailed
	}
	if bill == nil {
		return errs.NewIncompleteOrIncorrectSubmissionError(errBillNotFound)
	}

	unpaid, err := s.Store.ListUnpaidOccurrences(ctx, uid, billId)
	if err != nil {
		return errs.ErrOperationFailed
	}

	for _, occ := range unpaid {
		if err := s.Store.DeleteOccurrence(ctx, uid, occ.OccurrenceId); err != nil {
			return errs.ErrOperationFailed
		}
	}

	if err := s.Store.DeleteBill(ctx, uid, billId); err != nil {
		return errs.ErrOperationFailed
	}

	return nil
}

// EnsureMonth creates the missing occurrences of uid's active bills for year/month and returns
// how many were created. Running it again creates nothing.
func (s *Service) EnsureMonth(ctx context.Context, uid int64, year, month int, loc *time.Location) (int, error) {
	bills, err := s.Store.ListBills(ctx, uid)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, bill := range bills {
		if !bill.ActiveIn(year, month) {
			continue
		}

		occ := &Occurrence{
			Uid:            uid,
			BillId:         bill.BillId,
			ReferenceYear:  year,
			ReferenceMonth: month,
			DueUnixTime:    DueDate(year, month, bill.DueDay, loc).Unix(),
			ExpectedAmount: bill.ExpectedAmount,
		}

		ok, err := s.Store.ClaimOccurrence(ctx, occ)
		if err != nil {
			return created, err
		}
		if ok {
			created++
		}
	}

	return created, nil
}

// ListMonth generates the missing occurrences of year/month and returns them sorted by due date.
func (s *Service) ListMonth(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*OccurrenceView, *errs.Error) {
	if !validMonth(year, month) {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("month is invalid"))
	}

	if _, err := s.EnsureMonth(ctx, uid, year, month, loc); err != nil {
		return nil, errs.ErrOperationFailed
	}

	return s.ListGenerated(ctx, uid, year, month, now, loc)
}

// ListGenerated returns the occurrences already generated for year/month, sorted by due date. It
// never creates one, so reading a past month cannot bring up bills the screens never showed.
func (s *Service) ListGenerated(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*OccurrenceView, *errs.Error) {
	bills, err := s.Store.ListBills(ctx, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	byId := make(map[int64]*Bill, len(bills))
	for _, b := range bills {
		byId[b.BillId] = b
	}

	occurrences, err := s.Store.ListOccurrences(ctx, uid, year, month)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	result := make([]*OccurrenceView, 0, len(occurrences))
	for _, occ := range occurrences {
		bill, ok := byId[occ.BillId]
		if !ok {
			continue
		}

		if err := s.forgetDeletedExpense(ctx, uid, occ); err != nil {
			return nil, errs.ErrOperationFailed
		}

		result = append(result, view(bill, occ, now, loc))
	}

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].DueUnixTime != result[j].DueUnixTime {
			return result[i].DueUnixTime < result[j].DueUnixTime
		}
		return result[i].Name < result[j].Name
	})

	return result, nil
}

// ListForScreen is what the bills pages show: the month and, on the current one, the unpaid bills
// of the months before it, oldest first, so a late bill does not vanish when the month turns.
// The forecast reads ListMonth and ListUnpaidBefore apart, so nothing is counted twice.
func (s *Service) ListForScreen(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*OccurrenceView, *errs.Error) {
	items, e := s.ListMonth(ctx, uid, year, month, now, loc)
	if local := now.In(loc); e != nil || year != local.Year() || month != int(local.Month()) {
		return items, e
	}

	late, e := s.ListUnpaidBefore(ctx, uid, year, month, now, loc)
	if e != nil {
		return nil, e
	}

	return append(late, items...), nil
}

// ListUnpaidBefore returns the unpaid occurrences of the months before year/month, oldest first.
// It only reads what was already generated: it never creates occurrences for past months.
func (s *Service) ListUnpaidBefore(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*OccurrenceView, *errs.Error) {
	bills, err := s.Store.ListBills(ctx, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	byId := make(map[int64]*Bill, len(bills))
	for _, b := range bills {
		byId[b.BillId] = b
	}

	occurrences, err := s.Store.ListUnpaidBefore(ctx, uid, year, month)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	result := make([]*OccurrenceView, 0, len(occurrences))
	for _, occ := range occurrences {
		if bill, ok := byId[occ.BillId]; ok {
			result = append(result, view(bill, occ, now, loc))
		}
	}

	sort.SliceStable(result, func(i, j int) bool { return result[i].DueUnixTime < result[j].DueUnixTime })

	return result, nil
}

func view(bill *Bill, occ *Occurrence, now time.Time, loc *time.Location) *OccurrenceView {
	return &OccurrenceView{
		OccurrenceId:   occ.OccurrenceId,
		BillId:         bill.BillId,
		Name:           bill.Name,
		AccountId:      bill.AccountId,
		CategoryId:     bill.CategoryId,
		Year:           occ.ReferenceYear,
		Month:          occ.ReferenceMonth,
		DueUnixTime:    occ.DueUnixTime,
		ExpectedAmount: occ.ExpectedAmount,
		Paid:           occ.Paid,
		PaidAmount:     occ.PaidAmount,
		PaidUnixTime:   occ.PaidUnixTime,
		HasExpense:     occ.TransactionId > 0,
		Overdue:        Overdue(occ.Paid, occ.DueUnixTime, now, loc),
	}
}

// SetPaid marks an occurrence of uid as paid with amount and date, or clears it when paid is false.
func (s *Service) SetPaid(ctx context.Context, uid, occurrenceId int64, paid bool, amount, paidUnixTime int64, now time.Time, loc *time.Location) (*OccurrenceView, *errs.Error) {
	if paid && (amount < 0 || paidUnixTime <= 0) {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("paid amount and date are required"))
	}

	occ, bill, e := s.occurrenceWithBill(ctx, uid, occurrenceId)
	if e != nil {
		return nil, e
	}

	// Unmarking takes back the expense the payment created.
	if !paid && occ.TransactionId > 0 {
		if err := s.Expenses.DeleteExpense(ctx, uid, occ.TransactionId); err != nil && !errors.Is(err, errs.ErrTransactionNotFound) {
			var apiErr *errs.Error
			if errors.As(err, &apiErr) {
				return nil, apiErr
			}
			return nil, errs.ErrOperationFailed
		}
	}

	occ.Paid = paid
	if paid {
		occ.PaidAmount = amount
		occ.PaidUnixTime = paidUnixTime
	} else {
		occ.PaidAmount = 0
		occ.PaidUnixTime = 0
		occ.TransactionId = 0
	}

	if err := s.Store.UpdateOccurrence(ctx, occ); err != nil {
		return nil, errs.ErrOperationFailed
	}

	return view(bill, occ, now, loc), nil
}

func (s *Service) occurrenceWithBill(ctx context.Context, uid, occurrenceId int64) (*Occurrence, *Bill, *errs.Error) {
	occ, err := s.Store.GetOccurrence(ctx, uid, occurrenceId)
	if err != nil {
		return nil, nil, errs.ErrOperationFailed
	}
	if occ == nil {
		return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(errOccurrenceNotFound)
	}

	bill, err := s.Store.GetBill(ctx, uid, occ.BillId)
	if err != nil {
		return nil, nil, errs.ErrOperationFailed
	}
	if bill == nil {
		return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(errBillNotFound)
	}

	return occ, bill, nil
}

// forgetDeletedExpense marks the occurrence unpaid again when the expense of its payment was
// deleted from the ledger, so a bill is never shown as paid without the money having left.
func (s *Service) forgetDeletedExpense(ctx context.Context, uid int64, occ *Occurrence) error {
	if !occ.Paid || occ.TransactionId <= 0 {
		return nil
	}

	exists, err := s.Expenses.ExpenseExists(ctx, uid, occ.TransactionId)
	if err != nil || exists {
		return err
	}

	occ.Paid, occ.PaidAmount, occ.PaidUnixTime, occ.TransactionId = false, 0, 0, 0

	return s.Store.UpdateOccurrence(ctx, occ)
}
