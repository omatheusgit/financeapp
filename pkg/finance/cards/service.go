package cards

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Store persists card settings and statements. The xorm implementation lives in store_xorm.go.
type Store interface {
	ListSettings(ctx context.Context, uid int64) ([]*Settings, error)
	GetSettings(ctx context.Context, uid, accountId int64) (*Settings, error)
	// SaveSettings inserts or updates the settings of one account.
	SaveSettings(ctx context.Context, s *Settings) error
	DeleteSettings(ctx context.Context, uid, accountId int64) error
	// GetStatement returns the stored statement of an account for a reference month, or nil.
	GetStatement(ctx context.Context, uid, accountId int64, year, month int) (*Statement, error)
	// SaveStatement inserts the statement when StatementId is 0, otherwise updates it.
	SaveStatement(ctx context.Context, st *Statement) error
	// SaveStatement never changes PaymentTransferCreated on update: only the two calls below do.
	//
	// ClaimPaymentTransfer sets PaymentTransferCreated and clears PaymentTransactionId on a stored
	// statement only if the flag was false or, when staleTransactionId > 0, the stored id is still
	// staleTransactionId (the user deleted that transfer). It reports whether this call claimed it.
	ClaimPaymentTransfer(ctx context.Context, uid, statementId, staleTransactionId int64) (bool, error)
	// ReleasePaymentTransfer clears PaymentTransferCreated.
	ReleasePaymentTransfer(ctx context.Context, uid, statementId int64) error
	// ListDeclared returns the statements of the account with an informed total.
	ListDeclared(ctx context.Context, uid, accountId int64) ([]*Statement, error)
	// SaveDeclared updates only the informed total fields of a stored statement.
	SaveDeclared(ctx context.Context, st *Statement) error
}

// Accounts reads the base accounts of a user.
type Accounts interface {
	GetAccount(ctx context.Context, uid, accountId int64) (*models.Account, error)
	ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error)
	// SetStatementDate stores the statement date of a card account, 0 for none.
	SetStatementDate(ctx context.Context, account *models.Account, day int) error
}

// maxStatementDate is the last day the account statement date accepts.
const maxStatementDate = 28

// Ledger reads the base transactions of a card account.
type Ledger interface {
	// Transactions returns the non-deleted transactions of one account with start <= time <= end.
	Transactions(ctx context.Context, uid, accountId int64, start, end time.Time) ([]*models.Transaction, error)
	// TransactionExists reports whether the transaction exists and belongs to uid.
	TransactionExists(ctx context.Context, uid, transactionId int64) (bool, error)
	// OpeningBalance returns the opening balance entry of the account, or nil.
	OpeningBalance(ctx context.Context, uid, accountId int64) (*models.Transaction, error)
}

// Service holds the card rules.
type Service struct {
	Store     Store
	Accounts  Accounts
	Ledger    Ledger
	Transfers Transfers
	Declared  DeclaredLedger

	declaredLock sync.Mutex
	// paymentLocks holds one *sync.Mutex per user.
	paymentLocks sync.Map
}

// StatementView is one statement as shown to the user.
type StatementView struct {
	Year                 int    `json:"year"`
	Month                int    `json:"month"`
	PeriodStartUnixTime  int64  `json:"periodStartUnixTime"`
	ClosingUnixTime      int64  `json:"closingUnixTime"`
	DueUnixTime          int64  `json:"dueUnixTime"`
	Amount               int64  `json:"amount"`
	Status               string `json:"status"`
	Overdue              bool   `json:"overdue"`
	PaidAmount           int64  `json:"paidAmount"`
	PaidUnixTime         int64  `json:"paidUnixTime"`
	PaymentTransactionId int64  `json:"paymentTransactionId,string"`
	// PaymentTransferCreated is true when the payment transfer was created by the module.
	PaymentTransferCreated bool `json:"paymentTransferCreated"`
	// DeclaredTotal is the total informed by the user without the purchases, 0 when none.
	DeclaredTotal int64 `json:"declaredTotal"`
	// DeclaredAmount is the part of that total not detailed by purchases.
	DeclaredAmount int64 `json:"-"`
}

// CardView is one credit card account with its settings and the statement of the asked month.
type CardView struct {
	AccountId  int64          `json:"accountId,string"`
	Name       string         `json:"name"`
	Currency   string         `json:"currency"`
	Configured bool           `json:"configured"`
	ClosingDay int            `json:"closingDay"`
	DueDay     int            `json:"dueDay"`
	Statement  *StatementView `json:"statement,omitempty"`
	// OpeningDebt is what the card was created owing, while it still owes something: informing a
	// statement total on top of it would count that debt twice.
	OpeningDebt          int64 `json:"openingDebt"`
	OpeningTransactionId int64 `json:"openingTransactionId,string"`
}

// CheckCardAccount returns an error when the account cannot have card settings:
// not found or not owned (nil), deleted, not a credit card, a parent account or hidden.
func CheckCardAccount(account *models.Account, uid int64) *errs.Error {
	if account == nil || account.Uid != uid || account.Deleted {
		return errs.ErrAccountNotFound
	}
	if account.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return errs.ErrCannotAddTransactionToParentAccount
	}
	if account.Hidden {
		return errs.ErrCannotAddTransactionToHiddenAccount
	}
	if account.Category != models.ACCOUNT_CATEGORY_CREDIT_CARD {
		return errs.ErrAccountCategoryInvalid
	}

	return nil
}

// SumStatement returns expenses minus refunds (income on the card). Transfers, such as the
// statement payment, and balance adjustments are not purchases and are ignored.
func SumStatement(transactions []*models.Transaction) int64 {
	var total int64

	for _, t := range transactions {
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_EXPENSE:
			total += t.Amount
		case models.TRANSACTION_DB_TYPE_INCOME:
			total -= t.Amount
		}
	}

	return total
}

func (s *Service) cardAccount(ctx context.Context, uid, accountId int64) (*models.Account, *errs.Error) {
	account, err := s.Accounts.GetAccount(ctx, uid, accountId)
	if err != nil {
		account = nil
	}

	if e := CheckCardAccount(account, uid); e != nil {
		return nil, e
	}

	return account, nil
}

// SaveSettings validates and stores the closing and due day of a card account of uid.
func (s *Service) SaveSettings(ctx context.Context, uid, accountId int64, closingDay, dueDay int) (*Settings, *errs.Error) {
	if err := ValidateDays(closingDay, dueDay); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	account, e := s.cardAccount(ctx, uid, accountId)
	if e != nil {
		return nil, e
	}

	settings := &Settings{AccountId: accountId, Uid: uid, ClosingDay: closingDay, DueDay: dueDay}
	if err := s.Store.SaveSettings(ctx, settings); err != nil {
		return nil, errs.ErrOperationFailed
	}

	// The billing-cycle filter of the entries list follows the closing day. Sub-accounts have none.
	if account.ParentAccountId == models.LevelOneAccountParentId {
		day := closingDay
		if day > maxStatementDate {
			day = 0
		}

		if err := s.Accounts.SetStatementDate(ctx, account, day); err != nil {
			return nil, errs.ErrOperationFailed
		}
	}

	// Other days may move the expense of an informed total out of its statement.
	if err := s.Reconcile(ctx, uid, []int64{accountId}, time.Now()); err != nil {
		return nil, errs.ErrOperationFailed
	}

	return settings, nil
}

// DeleteSettings removes the settings of a card account of uid. Stored statements are kept.
func (s *Service) DeleteSettings(ctx context.Context, uid, accountId int64) *errs.Error {
	settings, err := s.Store.GetSettings(ctx, uid, accountId)
	if err != nil {
		return errs.ErrOperationFailed
	}
	if settings == nil {
		return errs.ErrAccountNotFound
	}

	if err := s.Store.DeleteSettings(ctx, uid, accountId); err != nil {
		return errs.ErrOperationFailed
	}

	return nil
}

// statementView computes the statement of a configured card for the reference month.
func (s *Service) statementView(ctx context.Context, uid int64, settings *Settings, year, month int, now time.Time, loc *time.Location) (*StatementView, *Statement, Period, error) {
	period := StatementPeriod(settings.ClosingDay, settings.DueDay, year, time.Month(month), loc)

	transactions, err := s.Ledger.Transactions(ctx, uid, settings.AccountId, period.Start, period.End)
	if err != nil {
		return nil, nil, period, err
	}

	stored, err := s.Store.GetStatement(ctx, uid, settings.AccountId, year, month)
	if err != nil {
		return nil, nil, period, err
	}

	if err := s.forgetDeletedPayment(ctx, uid, stored, period, now); err != nil {
		return nil, nil, period, err
	}

	view := &StatementView{
		Year:                year,
		Month:               month,
		PeriodStartUnixTime: period.Start.Unix(),
		ClosingUnixTime:     period.Closing.Unix(),
		DueUnixTime:         period.Due.Unix(),
		Amount:              SumStatement(transactions),
		Status:              period.StatusAt(now),
	}

	if stored != nil {
		view.DeclaredTotal = stored.DeclaredTotal
		view.DeclaredAmount = stored.DeclaredAmount
	}

	if stored != nil && stored.Status == StatusPaid {
		view.Status = StatusPaid
		view.PaidAmount = stored.PaidAmount
		view.PaidUnixTime = stored.PaidUnixTime
		view.PaymentTransactionId = stored.PaymentTransactionId
		view.PaymentTransferCreated = stored.PaymentTransferCreated
	} else {
		view.Overdue = period.OverdueAt(now) && view.Amount > 0
	}

	return view, stored, period, nil
}

// lockPayments takes the payment lock of one user and returns its release.
func (s *Service) lockPayments(uid int64) func() {
	value, _ := s.paymentLocks.LoadOrStore(uid, &sync.Mutex{})
	lock := value.(*sync.Mutex)
	lock.Lock()

	return lock.Unlock
}

// forgetDeletedPayment undoes a payment whose transaction was deleted from the ledger, so a
// statement is never shown as paid without the money having left an account.
func (s *Service) forgetDeletedPayment(ctx context.Context, uid int64, stored *Statement, period Period, now time.Time) error {
	if stored == nil || stored.Status != StatusPaid || stored.PaymentTransactionId <= 0 {
		return nil
	}

	exists, err := s.Ledger.TransactionExists(ctx, uid, stored.PaymentTransactionId)
	if err != nil || exists {
		return err
	}

	if stored.PaymentTransferCreated {
		if err := s.Store.ReleasePaymentTransfer(ctx, uid, stored.StatementId); err != nil {
			return err
		}
		stored.PaymentTransferCreated = false
	}

	stored.Status = period.StatusAt(now)
	stored.PaidAmount = 0
	stored.PaidUnixTime = 0
	stored.PaymentTransactionId = 0

	return s.Store.SaveStatement(ctx, stored)
}

// ListCards returns every visible credit card account of uid with the statement due in year/month
// for the configured ones.
func (s *Service) ListCards(ctx context.Context, uid int64, year, month int, now time.Time, loc *time.Location) ([]*CardView, error) {
	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	all, err := s.Store.ListSettings(ctx, uid)
	if err != nil {
		return nil, err
	}

	byAccount := make(map[int64]*Settings, len(all))
	for _, st := range all {
		byAccount[st.AccountId] = st
	}

	result := make([]*CardView, 0)
	for _, account := range accounts {
		if CheckCardAccount(account, uid) != nil {
			continue
		}

		card := &CardView{AccountId: account.AccountId, Name: account.Name, Currency: account.Currency}

		if settings, ok := byAccount[account.AccountId]; ok {
			card.Configured = true
			card.ClosingDay = settings.ClosingDay
			card.DueDay = settings.DueDay

			view, _, _, err := s.statementView(ctx, uid, settings, year, month, now, loc)
			if err != nil {
				return nil, err
			}
			card.Statement = view
		}

		if account.Balance < 0 {
			opening, err := s.Ledger.OpeningBalance(ctx, uid, account.AccountId)
			if err != nil {
				return nil, err
			}
			if opening != nil && opening.Amount < 0 {
				card.OpeningDebt = -opening.Amount
				card.OpeningTransactionId = opening.TransactionId
			}
		}

		result = append(result, card)
	}

	return result, nil
}

// MaxStatementRangeMonths limits how many due months one statements request can cover.
const MaxStatementRangeMonths = 36

// CardStatementView is one statement of one card, for range listings such as reports.
type CardStatementView struct {
	AccountId int64  `json:"accountId,string"`
	Currency  string `json:"currency"`
	*StatementView
}

// MonthsBetween returns every (year, month) from the first to the last pair, inclusive.
// It returns nil when the range is empty, invalid or longer than MaxStatementRangeMonths.
func MonthsBetween(fromYear, fromMonth, toYear, toMonth int) [][2]int {
	if !validMonth(fromYear, fromMonth) || !validMonth(toYear, toMonth) {
		return nil
	}

	start := fromYear*12 + fromMonth - 1
	end := toYear*12 + toMonth - 1

	if end < start || end-start+1 > MaxStatementRangeMonths {
		return nil
	}

	result := make([][2]int, 0, end-start+1)
	for m := start; m <= end; m++ {
		result = append(result, [2]int{m / 12, m%12 + 1})
	}

	return result
}

// ListStatements returns the statements of the configured cards of uid (or only accountId when it
// is not zero) due in every month of the range, oldest first. The open statement is included with
// the amount so far.
func (s *Service) ListStatements(ctx context.Context, uid, accountId int64, months [][2]int, now time.Time, loc *time.Location) ([]*CardStatementView, *errs.Error) {
	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	all, err := s.Store.ListSettings(ctx, uid)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	byAccount := make(map[int64]*Settings, len(all))
	for _, st := range all {
		byAccount[st.AccountId] = st
	}

	result := make([]*CardStatementView, 0)
	found := accountId == 0

	for _, account := range accounts {
		if accountId != 0 && account.AccountId != accountId {
			continue
		}
		if CheckCardAccount(account, uid) != nil {
			continue
		}
		found = true

		settings, ok := byAccount[account.AccountId]
		if !ok {
			continue
		}

		for _, ym := range months {
			view, _, _, err := s.statementView(ctx, uid, settings, ym[0], ym[1], now, loc)
			if err != nil {
				return nil, errs.ErrOperationFailed
			}
			result = append(result, &CardStatementView{AccountId: account.AccountId, Currency: account.Currency, StatementView: view})
		}
	}

	if !found {
		return nil, errs.ErrAccountNotFound
	}

	return result, nil
}

// MarkPaidRequest marks the statement of a card for a reference month as paid.
// With CreateTransfer the service also creates the payment transfer from SourceAccountId to the
// card (see transfer.go); PaymentTransactionId must then be 0. CategoryId is the transfer
// category; 0 picks the user's default one.
type MarkPaidRequest struct {
	AccountId            int64
	Year                 int
	Month                int
	PaidAmount           int64
	PaidUnixTime         int64
	PaymentTransactionId int64
	CreateTransfer       bool
	SourceAccountId      int64
	CategoryId           int64
}

func validMonth(year, month int) bool {
	return year >= 2000 && year <= 9999 && month >= 1 && month <= 12
}

func (s *Service) configured(ctx context.Context, uid, accountId int64) (*Settings, *errs.Error) {
	if _, e := s.cardAccount(ctx, uid, accountId); e != nil {
		return nil, e
	}

	settings, err := s.Store.GetSettings(ctx, uid, accountId)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}
	if settings == nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("card has no closing and due day"))
	}

	return settings, nil
}

// MarkPaid stores the payment of a statement and, when asked, creates the payment transfer.
// Marking a statement paid again keeps the transfer the module already created.
func (s *Service) MarkPaid(ctx context.Context, uid int64, req MarkPaidRequest, now time.Time, loc *time.Location) (*StatementView, *errs.Error) {
	// A second tap or device waits and then sees the statement already paid.
	defer s.lockPayments(uid)()

	if !validMonth(req.Year, req.Month) {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("reference month is invalid"))
	}
	if req.PaidAmount < 0 || req.PaidUnixTime <= 0 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("paid amount and date are required"))
	}
	if req.CreateTransfer && req.PaymentTransactionId > 0 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("link a transaction or create the transfer, not both"))
	}
	if req.CreateTransfer && req.PaidAmount == 0 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("the payment transfer needs an amount"))
	}

	card, e := s.cardAccount(ctx, uid, req.AccountId)
	if e != nil {
		return nil, e
	}

	settings, e := s.configured(ctx, uid, req.AccountId)
	if e != nil {
		return nil, e
	}

	if req.CreateTransfer {
		if e := s.checkSourceAccount(ctx, uid, card, req.SourceAccountId); e != nil {
			return nil, e
		}
	}

	if req.PaymentTransactionId > 0 {
		exists, err := s.Ledger.TransactionExists(ctx, uid, req.PaymentTransactionId)
		if err != nil {
			return nil, errs.ErrOperationFailed
		}
		if !exists {
			return nil, errs.ErrTransactionNotFound
		}
	}

	view, stored, period, err := s.statementView(ctx, uid, settings, req.Year, req.Month, now, loc)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	if stored != nil && stored.PaymentTransferCreated {
		done, e := s.existingTransfer(ctx, uid, stored)
		if e != nil {
			return nil, e
		}
		if done {
			// Idempotent: the module already created the transfer; never create a second one.
			// Unmark the statement first to change its payment.
			return paidView(view, stored), nil
		}
	}

	if stored == nil {
		// Insert the row first so the transfer can be claimed on it. The unique key
		// (account_id, reference_year, reference_month) refuses a concurrent second row.
		stored = &Statement{Uid: uid, AccountId: req.AccountId, ReferenceYear: req.Year, ReferenceMonth: req.Month,
			ClosingUnixTime: period.Closing.Unix(), DueUnixTime: period.Due.Unix(), Status: period.StatusAt(now), ClosedAmount: view.Amount}
		if err := s.Store.SaveStatement(ctx, stored); err != nil {
			return nil, errs.ErrOperationFailed
		}
	}

	previous := *stored

	if !req.CreateTransfer && stored.PaymentTransferCreated {
		// The module's transfer was deleted by hand: forget it before storing a linked one, so
		// unmarking never deletes a transaction the user linked.
		if err := s.Store.ReleasePaymentTransfer(ctx, uid, stored.StatementId); err != nil {
			return nil, errs.ErrOperationFailed
		}
		stored.PaymentTransferCreated = false
	}

	if req.CreateTransfer {
		claimed, err := s.Store.ClaimPaymentTransfer(ctx, uid, stored.StatementId, stored.PaymentTransactionId)
		if err != nil {
			return nil, errs.ErrOperationFailed
		}
		if !claimed {
			// Another request created, or is creating, the transfer of this statement.
			current, err := s.Store.GetStatement(ctx, uid, req.AccountId, req.Year, req.Month)
			if err == nil && current != nil && current.Status == StatusPaid && current.PaymentTransferCreated && current.PaymentTransactionId > 0 {
				return paidView(view, current), nil
			}
			return nil, errs.ErrOperationFailed
		}
		stored.PaymentTransferCreated = true
	}

	stored.ClosingUnixTime = period.Closing.Unix()
	stored.DueUnixTime = period.Due.Unix()
	stored.Status = StatusPaid
	stored.ClosedAmount = view.Amount
	stored.PaidAmount = req.PaidAmount
	stored.PaidUnixTime = req.PaidUnixTime
	stored.PaymentTransactionId = req.PaymentTransactionId

	if req.CreateTransfer {
		if e := s.createPaymentTransfer(ctx, uid, card, req, stored, &previous, loc); e != nil {
			return nil, e
		}
	} else if err := s.Store.SaveStatement(ctx, stored); err != nil {
		return nil, errs.ErrOperationFailed
	}

	return paidView(view, stored), nil
}

// existingTransfer reports whether the transfer the module created for a statement still exists.
// A claim left without a transaction id means another request is still creating it.
func (s *Service) existingTransfer(ctx context.Context, uid int64, stored *Statement) (bool, *errs.Error) {
	if stored.PaymentTransactionId == 0 {
		return false, errs.ErrOperationFailed
	}

	exists, err := s.Ledger.TransactionExists(ctx, uid, stored.PaymentTransactionId)
	if err != nil {
		return false, errs.ErrOperationFailed
	}

	// When the user deleted the transfer by hand, the claim is taken again over the stale id.
	return exists, nil
}

func paidView(view *StatementView, stored *Statement) *StatementView {
	view.Status = StatusPaid
	view.Overdue = false
	view.PaidAmount = stored.PaidAmount
	view.PaidUnixTime = stored.PaidUnixTime
	view.PaymentTransactionId = stored.PaymentTransactionId
	view.PaymentTransferCreated = stored.PaymentTransferCreated

	return view
}

// Unmark clears the payment of a statement; its status goes back to open or closed.
func (s *Service) Unmark(ctx context.Context, uid, accountId int64, year, month int, now time.Time, loc *time.Location) (*StatementView, *errs.Error) {
	defer s.lockPayments(uid)()

	if !validMonth(year, month) {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("reference month is invalid"))
	}

	settings, e := s.configured(ctx, uid, accountId)
	if e != nil {
		return nil, e
	}

	view, stored, period, err := s.statementView(ctx, uid, settings, year, month, now, loc)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	if stored != nil && stored.PaymentTransferCreated {
		if stored.PaymentTransactionId > 0 {
			// Only the transfer the module created is deleted; a linked one is left alone.
			if err := s.Transfers.DeleteTransfer(ctx, uid, stored.PaymentTransactionId); err != nil && !errors.Is(err, errs.ErrTransactionNotFound) {
				return nil, errs.ErrOperationFailed
			}
		}

		// Also frees a claim left behind by a request that stopped before creating the transfer.
		if err := s.Store.ReleasePaymentTransfer(ctx, uid, stored.StatementId); err != nil {
			return nil, errs.ErrOperationFailed
		}
		stored.PaymentTransferCreated = false
	}

	if stored != nil && (stored.Status == StatusPaid || stored.PaymentTransactionId > 0) {
		stored.Status = period.StatusAt(now)
		stored.PaidAmount = 0
		stored.PaidUnixTime = 0
		stored.PaymentTransactionId = 0

		if err := s.Store.SaveStatement(ctx, stored); err != nil {
			return nil, errs.ErrOperationFailed
		}
	}

	view.Status = period.StatusAt(now)
	view.Overdue = period.OverdueAt(now) && view.Amount > 0
	view.PaidAmount = 0
	view.PaidUnixTime = 0
	view.PaymentTransactionId = 0
	view.PaymentTransferCreated = false

	return view, nil
}
