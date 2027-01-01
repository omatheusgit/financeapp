package savings

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Store persists boxes and checks. Every method is scoped to one user (uid). Get methods return
// (nil, nil) when the row does not exist or belongs to another user.
type Store interface {
	ListBoxes(ctx context.Context, uid int64) ([]*Box, error)
	GetBox(ctx context.Context, uid, accountId int64) (*Box, error)
	// SaveBox inserts the box or replaces its settings.
	SaveBox(ctx context.Context, box *Box) error
	// DeleteBox removes the settings and the checks of the box. The account and its
	// transactions stay.
	DeleteBox(ctx context.Context, uid, accountId int64) error
	// AddBoxKeyed inserts a new box under an idempotency key; a replay returns the account id of
	// the first one with replayed=true and inserts nothing.
	AddBoxKeyed(ctx context.Context, box *Box, key string) (accountId int64, replayed bool, err error)
	// ReplayedBox returns the account id stored for a key.
	ReplayedBox(ctx context.Context, uid int64, key string) (int64, bool, error)

	// ListChecks returns the checks of a box, newest first, at most limit rows.
	ListChecks(ctx context.Context, uid, accountId int64, limit int) ([]*Check, error)
	// YieldTransactionIds returns the transactions created as confirmed yields of a box.
	YieldTransactionIds(ctx context.Context, uid, accountId int64) (map[int64]bool, error)
	AddCheck(ctx context.Context, check *Check) error
}

// Accounts reads base accounts.
type Accounts interface {
	GetAccount(ctx context.Context, uid, accountId int64) (*models.Account, error)
}

// AccountWriter creates and changes the base accounts that hold boxes.
type AccountWriter interface {
	// CreateBoxAccount creates an empty account of the savings box category.
	CreateBoxAccount(ctx context.Context, uid int64, name, currency string, now time.Time) (int64, error)
	DeleteAccount(ctx context.Context, uid, accountId int64) error
	HideAccount(ctx context.Context, uid, accountId int64) error
	SetCategory(ctx context.Context, uid, accountId int64, category models.AccountCategory) error
}

// Ledger reads base transactions.
type Ledger interface {
	// AccountTransactions returns every transaction of the account up to now.
	AccountTransactions(ctx context.Context, uid, accountId int64) ([]*models.Transaction, error)
}

// NewTransaction is a base transaction the module creates when a check is confirmed.
type NewTransaction struct {
	Uid               int64
	Kind              string // CheckYield (income), CheckDeposit or CheckWithdrawal (transfers), CheckOpening (balance modification)
	BoxAccountId      int64
	OtherAccountId    int64 // source of a deposit, destination of a withdrawal
	CategoryId        int64
	Amount            int64
	UnixTime          int64
	TimezoneUtcOffset int16
	Comment           string
}

// Writer creates and deletes base transactions, so balances change exactly like manual entries.
type Writer interface {
	// DefaultCategoryId returns the category used for kind (an income category for yields, a
	// transfer category otherwise), or 0 when the user has none.
	DefaultCategoryId(ctx context.Context, uid int64, kind string) (int64, error)
	// Create creates the transaction and returns the id of its row in the box account.
	Create(ctx context.Context, t NewTransaction) (int64, error)
	Delete(ctx context.Context, uid, transactionId int64) error
}

// Estimate is the yield the app expects for a box.
type Estimate struct {
	// Pending is the yield estimated since the last value check (or the first deposit).
	Pending int64
	// Daily is the yield of one business day at the latest rate, on the expected value.
	Daily int64
	// MonthPending is the part of Pending earned from the first day of the current month (an
	// estimate: the owner has not confirmed it).
	MonthPending int64
	// RateDate is the date of the latest rate used (DateLayout of pkg/finance/rates), "" when
	// there is no rate yet.
	RateDate string
}

// Estimator estimates the yield of a box. anchor is the time of the last value check, zero when
// the box was never checked. It returns a zero Estimate when there is no estimate (no yield
// setup, or no rates yet).
type Estimator interface {
	Estimate(ctx context.Context, box *Box, movements []Movement, anchor, now time.Time) (Estimate, error)
	// LotGains returns the estimated yield of each lot (same order), from its deposit to yesterday.
	LotGains(ctx context.Context, box *Box, lots []Lot, now time.Time) ([]int64, error)
}

// Service holds the savings box rules.
type Service struct {
	Store     Store
	Accounts  Accounts
	Opener    AccountWriter
	Ledger    Ledger
	Writer    Writer
	Estimator Estimator // optional
	// Months and Rates are optional: with both (and an estimator that can estimate a month),
	// CloseMonths records the closed months.
	Months MonthStore
	Rates  Rates
	Ipca   Ipca // optional: the comparison with the inflation
	// AfterDelete is called after a box is removed (the goals module takes its goals to where the
	// money is now). movedTo is 0 when the money stayed on the account; balance is what it was.
	AfterDelete func(ctx context.Context, uid, accountId, movedTo, balance int64) error
	// Reserved reports an account another module keeps (an investment holding), which cannot
	// become a box.
	Reserved func(ctx context.Context, uid, accountId int64) (bool, error)

	monthJobMu   sync.Mutex
	monthJobLast time.Time
}

// BoxInput is the editable part of a box.
type BoxInput struct {
	AccountId   int64
	YieldKind   string
	YieldRateBp int
	TaxKind     string
	// AssetClass is optional: empty keeps the class of an existing box, or reserve for a new one.
	AssetClass    string
	LiquidityDays int
	GoalId        int64
	// RedeemRule is optional: empty keeps the rule of an existing box, or unknown for a new one.
	// GraceDays goes with grace and MaturityDate with maturity.
	RedeemRule   string
	GraceDays    int
	MaturityDate string
	// InitialBalance is money (centavos) the box already held before the app: it is added to the
	// account as a balance modification transaction, dated InitialUnixTime (0 = now). Only allowed
	// when the box is created.
	InitialBalance  int64
	InitialUnixTime int64
	// ParentAccountId is where the money of a new box came from; ignored when editing.
	ParentAccountId int64
}

// NewBoxInput is a box created with its own account.
type NewBoxInput struct {
	BoxInput
	Name     string
	Currency string
	// FromAccountId is the account Amount leaves, 0 for money that was not in the app (use
	// InitialBalance then).
	FromAccountId int64
	Amount        int64
}

// BoxView is a box with its account and computed values.
type BoxView struct {
	*Box
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Icon     int64  `json:"icon,string"`
	Color    string `json:"color"`
	// Balance is the account balance in the app.
	Balance int64 `json:"balance"`
	// Principal is the money deposited and still in the box (open lots).
	Principal int64 `json:"principal"`
	// PendingYield is the yield estimated since the last check; Expected = Balance + PendingYield.
	PendingYield int64 `json:"pendingYield"`
	Expected     int64 `json:"expected"`
	// DailyYield is the estimated yield of one business day; RateDate is the date of the CDI used.
	DailyYield int64  `json:"dailyYield"`
	RateDate   string `json:"rateDate"`
	// MonthYield is the yield of the current month: confirmed yields dated in the month plus the
	// estimate for the days not confirmed yet. MonthYieldEstimated is the estimated part. Both are
	// information only: nothing is recorded until the owner confirms a value check (ADR-0006).
	MonthYield          int64 `json:"monthYield"`
	MonthYieldEstimated int64 `json:"monthYieldEstimated"`
	OpenLots            int   `json:"openLots"`
	// UnderIof is the money deposited less than 30 days ago in a box that pays IOF; IofFreeDate is
	// when the next part of it stops paying IOF.
	UnderIof    int64  `json:"underIof"`
	IofFreeDate string `json:"iofFreeDate"`
	LastCheck   *Check `json:"lastCheck,omitempty"`
	// Withdrawal is what redeeming today would pay and how much of it is released.
	Withdrawal Withdrawal `json:"withdrawal"`
	// Inflation compares the box with the IPCA (nil when there is no yield or no data yet).
	Inflation *Inflation `json:"inflation,omitempty"`
}

// LotView is an open deposit with its estimated yield and the tax on redeeming it today.
type LotView struct {
	Lot
	Gain int64        `json:"gain"`
	Tax  taxrules.Tax `json:"tax"`
	// Net is what redeeming the lot today would pay: remaining + gain - IOF - income tax.
	Net int64 `json:"net"`
	// UnlockDate is the day the lot can first leave the box, "" when nothing holds it.
	UnlockDate string `json:"unlockDate"`
}

// Redemption adds up the lots: what redeeming everything today would pay, by estimate.
type Redemption struct {
	Gain int64 `json:"gain"`
	Iof  int64 `json:"iof"`
	Ir   int64 `json:"ir"`
	Net  int64 `json:"net"`
}

// BoxDetail is a box with its open deposits and recent checks.
type BoxDetail struct {
	BoxView
	Lots       []LotView  `json:"lots"`
	Redemption Redemption `json:"redemption"`
	Checks     []*Check   `json:"checks"`
}

// ConfirmInput is a confirmed check.
type ConfirmInput struct {
	AccountId int64
	// TypedValue is the value the bank shows; RecordedBalance is the balance the owner saw when
	// checking. A different balance now means something changed and the check must be redone.
	TypedValue      int64
	RecordedBalance int64
	Kind            string
	CategoryId      int64
	OtherAccountId  int64
	UnixTime        int64
}

const recentChecks = 20

// maxNameLength is the limit of the name of a base account.
const maxNameLength = 64

// ListBoxes returns the user's boxes in account display order.
func (s *Service) ListBoxes(ctx context.Context, uid int64, now time.Time) ([]BoxView, error) {
	boxes, err := s.Store.ListBoxes(ctx, uid)
	if err != nil {
		return nil, err
	}

	views := make([]BoxView, 0, len(boxes))
	order := make(map[int64]int32, len(boxes))
	for _, box := range boxes {
		account, err := s.Accounts.GetAccount(ctx, uid, box.AccountId)
		if err != nil || account == nil || account.Deleted {
			continue // the account was deleted; the box disappears with it
		}

		view, _, err := s.view(ctx, uid, box, account, now)
		if err != nil {
			return nil, err
		}
		order[box.AccountId] = account.DisplayOrder
		views = append(views, view)
	}

	sort.SliceStable(views, func(i, j int) bool {
		return order[views[i].AccountId] < order[views[j].AccountId]
	})

	return views, nil
}

// BoxMovements returns every movement of a box, oldest first.
func (s *Service) BoxMovements(ctx context.Context, uid, accountId int64) ([]Movement, error) {
	transactions, err := s.Ledger.AccountTransactions(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	yieldIds, err := s.Store.YieldTransactionIds(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	return Movements(transactions, accountId, yieldIds), nil
}

// GetBox returns one box with its open deposits and recent checks.
func (s *Service) GetBox(ctx context.Context, uid, accountId int64, now time.Time) (*BoxDetail, error) {
	box, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	view, lots, err := s.view(ctx, uid, box, account, now)
	if err != nil {
		return nil, err
	}

	checks, err := s.Store.ListChecks(ctx, uid, accountId, recentChecks)
	if err != nil {
		return nil, err
	}
	if checks == nil {
		checks = []*Check{}
	}

	w := view.Withdrawal
	redemption := Redemption{Gain: w.Gain, Iof: w.Iof, Ir: w.Ir, Net: w.Net - w.Uncredited}
	return &BoxDetail{BoxView: view, Lots: lots, Redemption: redemption, Checks: checks}, nil
}

// SaveBox turns an account into a box or changes its settings.
func (s *Service) SaveBox(ctx context.Context, uid int64, in BoxInput, now time.Time) (*BoxView, error) {
	account, err := s.Accounts.GetAccount(ctx, uid, in.AccountId)
	if err != nil || account == nil || account.Uid != uid || account.Deleted {
		return nil, errs.ErrAccountNotFound
	}
	if account.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || !account.Category.IsAsset() {
		return nil, ErrAccountNotAllowed
	}

	existing, err := s.Store.GetBox(ctx, uid, in.AccountId)
	if err != nil {
		return nil, err
	}
	if existing == nil && s.Reserved != nil {
		if reserved, err := s.Reserved(ctx, uid, in.AccountId); err != nil {
			return nil, err
		} else if reserved {
			return nil, ErrAccountNotAllowed
		}
	}
	box, err := buildBox(uid, in, existing)
	if err != nil {
		return nil, err
	}

	if in.InitialBalance < 0 || in.InitialBalance > MaxAmount {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("initialBalance is out of range"))
	}
	if in.InitialUnixTime < 0 || in.InitialUnixTime > now.Unix() {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("initialUnixTime is invalid"))
	}

	// Only money put aside becomes a box (ADR-0029); a box that already sits elsewhere stays editable.
	if existing == nil && !isKeepingCategory(account.Category) && account.Category != models.ACCOUNT_CATEGORY_SAVINGS_BOX {
		return nil, ErrAccountNotAllowed
	}

	if existing != nil {
		if in.InitialBalance > 0 {
			return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("initialBalance only applies when the box is created"))
		}
		box.CreatedUnixTime = existing.CreatedUnixTime
		if in.AssetClass == "" && IsValidAssetClass(existing.AssetClass) {
			box.AssetClass = existing.AssetClass
		}
	}

	// The opening is created before the box: the base only accepts it on an account without
	// transactions, so of two racing creations only one gets past here and a loser can never delete
	// the box the winner committed.
	var openingId int64
	if existing == nil && in.InitialBalance > 0 {
		// The base would refuse it too, with a message about a kind of transaction the owner never sees.
		transactions, err := s.Ledger.AccountTransactions(ctx, uid, in.AccountId)
		if err != nil {
			return nil, err
		}
		if len(transactions) > 0 {
			return nil, ErrOpeningNeedsEmpty
		}

		openingId, err = s.createOpening(ctx, uid, account, in, now)
		if err != nil {
			return nil, err
		}
	}

	if existing == nil {
		box.ParentAccountId = in.ParentAccountId
	}
	if err := s.Store.SaveBox(ctx, box); err != nil {
		if openingId != 0 {
			// Do not leave money in the account without a box.
			_ = s.Writer.Delete(ctx, uid, openingId)
		}
		return nil, err
	}

	if s.Opener != nil && isKeepingCategory(account.Category) {
		if err := s.Opener.SetCategory(ctx, uid, in.AccountId, models.ACCOUNT_CATEGORY_SAVINGS_BOX); err != nil {
			return nil, err
		}
	}

	if openingId != 0 {
		if fresh, err := s.Accounts.GetAccount(ctx, uid, in.AccountId); err == nil && fresh != nil {
			account = fresh
		}
	}

	view, _, err := s.view(ctx, uid, box, account, now)
	if err != nil {
		return nil, err
	}

	return &view, nil
}

// buildBox applies the defaults to the settings and validates them. existing is the box being
// edited, nil for a new one.
func buildBox(uid int64, in BoxInput, existing *Box) (*Box, error) {
	box := &Box{
		AccountId:     in.AccountId,
		Uid:           uid,
		YieldKind:     in.YieldKind,
		YieldRateBp:   in.YieldRateBp,
		TaxKind:       in.TaxKind,
		AssetClass:    in.AssetClass,
		LiquidityDays: in.LiquidityDays,
		GoalId:        in.GoalId,
		RedeemRule:    in.RedeemRule,
		GraceDays:     in.GraceDays,
		MaturityDate:  in.MaturityDate,
	}
	if box.YieldKind == "" {
		box.YieldKind = YieldNone
	}
	if box.TaxKind == "" {
		box.TaxKind = TaxIrRegressive
	}
	if box.AssetClass == "" {
		box.AssetClass = ClassReserve
	}
	if box.RedeemRule == "" {
		box.RedeemRule = RedeemUnknown
		if existing != nil && existing.RedeemRule != "" {
			box.RedeemRule, box.GraceDays, box.MaturityDate = existing.RedeemRule, existing.GraceDays, existing.MaturityDate
		}
	}
	if box.RedeemRule != RedeemGrace {
		box.GraceDays = 0
	}
	if box.RedeemRule != RedeemMaturity {
		box.MaturityDate = ""
	}
	if err := box.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if existing != nil {
		box.ParentAccountId = existing.ParentAccountId
	}

	return box, nil
}

// CreateBox creates a box with its own account and puts the money in it: a transfer from another
// account, or an initial balance for money that was not in the app. Everything is undone when a
// step fails. A request repeated with the same key returns the first box with replayed=true.
func (s *Service) CreateBox(ctx context.Context, uid int64, in NewBoxInput, key string, now time.Time) (*BoxView, bool, error) {
	// Checked before anything is written.
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, idempotency.ApiError(err)
		}
	}

	if accountId, found, err := s.Store.ReplayedBox(ctx, uid, key); err != nil {
		return nil, false, err
	} else if found {
		view, err := s.boxView(ctx, uid, accountId, now)
		return view, true, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength || len(in.Currency) != 3 {
		return nil, false, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("name and currency are required"))
	}
	if in.Amount < 0 || in.Amount > MaxAmount || in.InitialBalance < 0 || in.InitialBalance > MaxAmount ||
		in.InitialUnixTime < 0 || in.InitialUnixTime > now.Unix() || (in.FromAccountId > 0 && in.InitialBalance > 0) {
		return nil, false, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("amount is invalid"))
	}

	settings := in.BoxInput
	settings.AccountId = 1 // the account does not exist yet; the settings are checked before creating it
	box, err := buildBox(uid, settings, nil)
	if err != nil {
		return nil, false, err
	}

	var from int64
	if in.FromAccountId > 0 {
		if err := s.checkOtherAccount(ctx, uid, &models.Account{Currency: in.Currency}, in.FromAccountId); err != nil {
			return nil, false, err
		}
		source, err := s.Accounts.GetAccount(ctx, uid, in.FromAccountId)
		if err != nil {
			return nil, false, err
		}
		if err := CheckFunds(source, in.Amount); err != nil {
			return nil, false, err
		}
		from = in.FromAccountId
	}

	accountId, err := s.Opener.CreateBoxAccount(ctx, uid, name, in.Currency, now)
	if err != nil {
		return nil, false, err
	}

	var transactionId int64
	undo := func() {
		if transactionId != 0 {
			_ = s.Writer.Delete(ctx, uid, transactionId)
		}
		_ = s.Opener.DeleteAccount(ctx, uid, accountId)
	}

	account, err := s.Accounts.GetAccount(ctx, uid, accountId)
	if err == nil && from != 0 && in.Amount > 0 {
		transactionId, err = s.createTransaction(ctx, uid, account, ConfirmInput{Kind: CheckDeposit, OtherAccountId: from}, in.Amount, now.Unix(), now.Location())
		if errors.Is(err, errs.ErrTransactionCategoryNotFound) {
			err = ErrTransferCategoryMissing
		}
	} else if err == nil && from == 0 && in.InitialBalance > 0 {
		transactionId, err = s.createOpening(ctx, uid, account, in.BoxInput, now)
	}
	if err != nil {
		undo()
		return nil, false, err
	}

	box.AccountId, box.ParentAccountId = accountId, from
	stored, replayed, err := s.Store.AddBoxKeyed(ctx, box, key)
	if err != nil {
		undo()
		return nil, false, err
	}
	if replayed {
		undo()
		accountId = stored
	}

	view, err := s.boxView(ctx, uid, accountId, now)
	return view, replayed, err
}

func (s *Service) boxView(ctx context.Context, uid, accountId int64, now time.Time) (*BoxView, error) {
	box, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	view, _, err := s.view(ctx, uid, box, account, now)
	if err != nil {
		return nil, err
	}

	return &view, nil
}

// createOpening adds the initial balance to the account as a balance modification transaction
// (no source account, no category, not income). It becomes the first deposit lot of the box.
func (s *Service) createOpening(ctx context.Context, uid int64, account *models.Account, in BoxInput, now time.Time) (int64, error) {
	when := in.InitialUnixTime
	if when <= 0 {
		when = now.Unix()
	}
	_, offset := time.Unix(when, 0).In(now.Location()).Zone()

	return s.Writer.Create(ctx, NewTransaction{
		Uid:               uid,
		Kind:              CheckOpening,
		BoxAccountId:      account.AccountId,
		Amount:            in.InitialBalance,
		UnixTime:          when,
		TimezoneUtcOffset: int16(offset / 60),
		Comment:           CheckComment(CheckOpening, account.Name),
	})
}

// DeleteInput says what happens to the money of a box being deleted. The zero value leaves it on
// the account.
type DeleteInput struct {
	// ToAccountId receives the whole recorded balance as a normal transfer.
	ToAccountId int64
	// Balance is the balance the owner saw when choosing to move it.
	Balance int64
}

// DeleteBox removes the box settings and checks. The account stays. It returns the amount moved to
// another account.
func (s *Service) DeleteBox(ctx context.Context, uid, accountId int64, in DeleteInput, now time.Time) (int64, error) {
	box, err := s.Store.GetBox(ctx, uid, accountId)
	if err != nil {
		return 0, err
	}
	if box == nil {
		return 0, ErrBoxNotFound
	}

	// The transfer comes first: if it fails, the box is still there and nothing changed.
	var transferId, moved int64
	if in.ToAccountId != 0 {
		transferId, moved, err = s.moveOut(ctx, uid, accountId, in, now)
		if err != nil {
			return 0, err
		}
	}

	if err := s.Store.DeleteBox(ctx, uid, accountId); err != nil {
		if transferId != 0 {
			_ = s.Writer.Delete(ctx, uid, transferId)
		}
		return 0, err
	}
	balance := moved
	if moved == 0 {
		if account, err := s.Accounts.GetAccount(ctx, uid, accountId); err == nil && account != nil {
			balance = account.Balance
		}
	}
	s.retireAccount(ctx, uid, box)
	if s.AfterDelete != nil {
		return moved, s.AfterDelete(ctx, uid, accountId, in.ToAccountId, balance)
	}

	return moved, nil
}

// retireAccount tidies the account of a deleted box: an emptied account that was created for the
// box is hidden (its history stays), and one that keeps its money goes back to the savings
// accounts. The box is already gone, so a failure here is not reported.
func (s *Service) retireAccount(ctx context.Context, uid int64, box *Box) {
	if s.Opener == nil {
		return
	}

	account, err := s.Accounts.GetAccount(ctx, uid, box.AccountId)
	if err != nil || account == nil {
		return
	}

	if account.Balance == 0 && box.ParentAccountId != 0 {
		_ = s.Opener.HideAccount(ctx, uid, box.AccountId)
	} else if account.Category == models.ACCOUNT_CATEGORY_SAVINGS_BOX {
		_ = s.Opener.SetCategory(ctx, uid, box.AccountId, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT)
	}
}

func isKeepingCategory(category models.AccountCategory) bool {
	return category == models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT || category == models.ACCOUNT_CATEGORY_INVESTMENT ||
		category == models.ACCOUNT_CATEGORY_CERTIFICATE_OF_DEPOSIT
}

// moveOut transfers the whole balance of the box account to another account.
func (s *Service) moveOut(ctx context.Context, uid, accountId int64, in DeleteInput, now time.Time) (int64, int64, error) {
	_, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return 0, 0, err
	}
	if account.Balance != in.Balance || account.Balance <= 0 {
		return 0, 0, ErrBalanceChanged
	}

	// The goals of the box follow the money, and a goal cannot sit on a card, a debt or a voucher.
	if other, err := s.Accounts.GetAccount(ctx, uid, in.ToAccountId); err == nil && other != nil && !canKeepMoney(other.Category) {
		return 0, 0, ErrAccountNotAllowed
	}

	amount := account.Balance
	transactionId, err := s.createTransaction(ctx, uid, account, ConfirmInput{Kind: CheckWithdrawal, OtherAccountId: in.ToAccountId}, amount, now.Unix(), now.Location())
	if errors.Is(err, errs.ErrTransactionCategoryNotFound) {
		err = ErrTransferCategoryMissing
	}

	return transactionId, amount, err
}

// Check compares a typed value with the box and returns the suggestion. It writes nothing.
func (s *Service) Check(ctx context.Context, uid, accountId, typed int64, now time.Time) (*Suggestion, error) {
	if typed < 0 || typed > MaxAmount {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("value is out of range"))
	}

	box, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	view, _, err := s.view(ctx, uid, box, account, now)
	if err != nil {
		return nil, err
	}

	suggestion := Suggest(view.Balance, view.Expected, typed)
	return &suggestion, nil
}

// Confirm records a check and creates the base transaction for the confirmed kind.
func (s *Service) Confirm(ctx context.Context, uid int64, in ConfirmInput, loc *time.Location, now time.Time) (*Check, error) {
	if in.TypedValue < 0 || in.TypedValue > MaxAmount {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("value is out of range"))
	}

	box, account, err := s.load(ctx, uid, in.AccountId)
	if err != nil {
		return nil, err
	}

	view, _, err := s.view(ctx, uid, box, account, now)
	if err != nil {
		return nil, err
	}
	if view.Balance != in.RecordedBalance {
		return nil, ErrBalanceChanged
	}

	suggestion := Suggest(view.Balance, view.Expected, in.TypedValue)
	if !suggestion.Allows(in.Kind) {
		return nil, ErrCheckKindNotAllowed
	}

	checkTime := in.UnixTime
	if checkTime <= 0 || checkTime > now.Unix() {
		checkTime = now.Unix()
	}

	check := &Check{
		Uid:             uid,
		AccountId:       in.AccountId,
		CheckedUnixTime: checkTime,
		TypedValue:      in.TypedValue,
		RecordedBalance: view.Balance,
		ExpectedValue:   view.Expected,
		Kind:            in.Kind,
		Amount:          suggestion.Amount,
	}

	if in.Kind != CheckNone {
		transactionId, err := s.createTransaction(ctx, uid, account, in, suggestion.Amount, checkTime, loc)
		if err != nil {
			return nil, err
		}
		check.TransactionId = transactionId
	}

	if err := s.Store.AddCheck(ctx, check); err != nil {
		if check.TransactionId != 0 {
			_ = s.Writer.Delete(ctx, uid, check.TransactionId)
		}
		return nil, err
	}

	return check, nil
}

func (s *Service) createTransaction(ctx context.Context, uid int64, box *models.Account, in ConfirmInput, amount, unixTime int64, loc *time.Location) (int64, error) {
	if in.Kind == CheckDeposit || in.Kind == CheckWithdrawal {
		if err := s.checkOtherAccount(ctx, uid, box, in.OtherAccountId); err != nil {
			return 0, err
		}
	}
	categoryId := in.CategoryId
	if categoryId == 0 {
		id, err := s.Writer.DefaultCategoryId(ctx, uid, in.Kind)
		if err != nil {
			return 0, err
		}
		if id == 0 {
			if in.Kind == CheckYield {
				return 0, ErrYieldCategoryMissing
			}
			return 0, errs.ErrTransactionCategoryNotFound
		}
		categoryId = id
	}

	if loc == nil {
		loc = time.UTC
	}
	_, offset := time.Unix(unixTime, 0).In(loc).Zone()

	return s.Writer.Create(ctx, NewTransaction{
		Uid:               uid,
		Kind:              in.Kind,
		BoxAccountId:      box.AccountId,
		OtherAccountId:    in.OtherAccountId,
		CategoryId:        categoryId,
		Amount:            amount,
		UnixTime:          unixTime,
		TimezoneUtcOffset: int16(offset / 60),
		Comment:           CheckComment(in.Kind, box.Name),
	})
}

// checkOtherAccount returns an error unless the account can be the other side of a transfer with
// the box: owned by uid, not deleted, not hidden, not a parent account, not the box itself and in
// the box's currency.
func (s *Service) checkOtherAccount(ctx context.Context, uid int64, box *models.Account, otherId int64) error {
	if otherId <= 0 {
		return ErrCounterpartRequired
	}
	if otherId == box.AccountId {
		return errs.ErrTransactionSourceAndDestinationIdCannotBeEqual
	}

	other, err := s.Accounts.GetAccount(ctx, uid, otherId)
	if err != nil || other == nil || other.Uid != uid || other.Deleted {
		return errs.ErrAccountNotFound
	}
	if other.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return errs.ErrCannotAddTransactionToParentAccount
	}
	if other.Hidden {
		return errs.ErrCannotAddTransactionToHiddenAccount
	}
	if other.Currency != box.Currency {
		return errs.ErrAccountCurrencyInvalid
	}

	return nil
}

// CheckComment is the comment of the transaction created by a check (UI text, pt-BR).
func CheckComment(kind, boxName string) string {
	switch kind {
	case CheckYield:
		return fmt.Sprintf("Rendimento da caixinha %s", boxName)
	case CheckDeposit:
		return fmt.Sprintf("Aporte na caixinha %s", boxName)
	case CheckWithdrawal:
		return fmt.Sprintf("Retirada da caixinha %s", boxName)
	case CheckOpening:
		return fmt.Sprintf("Saldo inicial da caixinha %s", boxName)
	default:
		return ""
	}
}

func (s *Service) load(ctx context.Context, uid, accountId int64) (*Box, *models.Account, error) {
	box, err := s.Store.GetBox(ctx, uid, accountId)
	if err != nil {
		return nil, nil, err
	}
	if box == nil {
		return nil, nil, ErrBoxNotFound
	}

	account, err := s.Accounts.GetAccount(ctx, uid, accountId)
	if err != nil || account == nil || account.Uid != uid || account.Deleted {
		return nil, nil, ErrBoxNotFound
	}

	return box, account, nil
}

func (s *Service) view(ctx context.Context, uid int64, box *Box, account *models.Account, now time.Time) (BoxView, []LotView, error) {
	transactions, err := s.Ledger.AccountTransactions(ctx, uid, box.AccountId)
	if err != nil {
		return BoxView{}, nil, err
	}

	yieldIds, err := s.Store.YieldTransactionIds(ctx, uid, box.AccountId)
	if err != nil {
		return BoxView{}, nil, err
	}

	movements := Movements(transactions, box.AccountId, yieldIds)
	lots, principal := BuildLots(movements)

	var last *Check
	if checks, err := s.Store.ListChecks(ctx, uid, box.AccountId, 1); err != nil {
		return BoxView{}, nil, err
	} else if len(checks) > 0 {
		last = checks[0]
	}

	var estimate Estimate
	if s.Estimator != nil {
		var anchor time.Time
		if last != nil {
			anchor = time.Unix(last.CheckedUnixTime, 0)
		}
		if estimate, err = s.Estimator.Estimate(ctx, box, movements, anchor, now); err != nil {
			return BoxView{}, nil, err
		}
	}

	underIof, iofFreeDate := UnderIof(box, lots, now)
	inflation, err := s.InflationFor(ctx, box)
	if err != nil {
		return BoxView{}, nil, err
	}
	monthConfirmed := ConfirmedYieldInMonth(movements, now)

	open := OpenLots(lots)
	var gains []int64
	if s.Estimator != nil {
		if gains, err = s.Estimator.LotGains(ctx, box, open, now); err != nil {
			return BoxView{}, nil, err
		}
	}
	uncredited, err := s.uncreditedYield(ctx, box, open, gains, now)
	if err != nil {
		return BoxView{}, nil, err
	}
	lotViews, withdrawal := PlanWithdrawal(box, open, gains, account.Balance+estimate.Pending, uncredited, now)
	withdrawal.LockedRecorded = lockedRecorded(box, open, gains, account.Balance, now)

	return BoxView{
		Box:                 box,
		Name:                account.Name,
		Currency:            account.Currency,
		Icon:                account.Icon,
		Color:               account.Color,
		Balance:             account.Balance,
		Principal:           principal,
		PendingYield:        estimate.Pending,
		Expected:            account.Balance + estimate.Pending,
		DailyYield:          estimate.Daily,
		RateDate:            estimate.RateDate,
		MonthYield:          monthConfirmed + estimate.MonthPending,
		MonthYieldEstimated: estimate.MonthPending,
		OpenLots:            len(open),
		Withdrawal:          withdrawal,
		UnderIof:            underIof,
		IofFreeDate:         iofFreeDate,
		LastCheck:           last,
		Inflation:           inflation,
	}, lotViews, nil
}
