package investments

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Store persists holdings and events. Every method is scoped to one user. Get returns (nil, nil)
// when the row does not exist or belongs to another user.
type Store interface {
	List(ctx context.Context, uid int64) ([]*Holding, error)
	Get(ctx context.Context, uid, accountId int64) (*Holding, error)
	// Add inserts a holding with its events under an idempotency key; a replay returns the account
	// id of the first one with replayed=true and inserts nothing.
	Add(ctx context.Context, holding *Holding, events []*Event, key string) (accountId int64, replayed bool, err error)
	// Update replaces the details of a holding.
	Update(ctx context.Context, holding *Holding) error
	// MarkMaturitySeen records the dismissed maturity notice of a holding.
	MarkMaturitySeen(ctx context.Context, uid, accountId int64, seen string) error
	// Delete removes the holding, its events and its expected dividends. Received dividends stay,
	// under name (the one stored when name is ""). The account and its transactions stay.
	Delete(ctx context.Context, uid, accountId int64, name string) error
	// ReplayedAdd and ReplayedEvent return the account id stored for a key.
	ReplayedAdd(ctx context.Context, uid int64, key string) (int64, bool, error)
	ReplayedEvent(ctx context.Context, uid int64, key string) (int64, bool, error)
	ListEvents(ctx context.Context, uid, accountId int64) ([]*Event, error)
	// AddEvent inserts an event under an idempotency key and, when holding is not nil, stores its
	// quantity in the same transaction; replayed=true changes nothing.
	AddEvent(ctx context.Context, event *Event, holding *Holding, key string) (replayed bool, err error)

	ListDividends(ctx context.Context, uid int64) ([]*Dividend, error)
	// GetDividend returns (nil, nil) when there is none.
	GetDividend(ctx context.Context, uid, dividendId int64) (*Dividend, error)
	// AddDividend inserts a dividend under an idempotency key; a replay returns the id of the first
	// one with replayed=true and inserts nothing.
	AddDividend(ctx context.Context, dividend *Dividend, key string) (dividendId int64, replayed bool, err error)
	// UpdateDividend replaces amount, date, destination, status and transaction. key, when not "", records a
	// receipt; replayed=true changes nothing.
	UpdateDividend(ctx context.Context, dividend *Dividend, key string) (replayed bool, err error)
	DeleteDividend(ctx context.Context, uid, dividendId int64) error
	// ReplayedDividend and ReplayedReceipt return the dividend id stored for a key.
	ReplayedDividend(ctx context.Context, uid int64, key string) (int64, bool, error)
	ReplayedReceipt(ctx context.Context, uid int64, key string) (int64, bool, error)
}

// AccountWriter creates and changes the base accounts that hold investments.
type AccountWriter interface {
	// CreateAccount creates an empty account of the investment category.
	CreateAccount(ctx context.Context, uid int64, name, currency string, now time.Time) (int64, error)
	Rename(ctx context.Context, uid, accountId int64, name string, loc *time.Location) error
	DeleteAccount(ctx context.Context, uid, accountId int64) error
	HideAccount(ctx context.Context, uid, accountId int64) error
}

// Adjuster sets the balance of an account through a balance modification, which is neither income
// nor expense. It returns the difference applied, 0 when the balance already was target.
type Adjuster interface {
	SetBalance(ctx context.Context, uid, accountId, target int64, now time.Time) (int64, error)
}

// Service holds the investment rules.
type Service struct {
	Store    Store
	Accounts savings.Accounts
	Opener   AccountWriter
	Ledger   savings.Ledger
	Writer   savings.Writer
	Balances Adjuster

	locks sync.Map
}

// lock serializes the money changes of one user. A change reads the balance and sets an absolute
// one, so two at once (a retried request included) would undo each other. The app runs as a single
// server process.
func (s *Service) lock(uid int64) func() {
	m, _ := s.locks.LoadOrStore(uid, &sync.Mutex{})
	mutex := m.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

// NewInput is a new holding. Either Amount (what was invested, at UnixTime, from FromAccountId or
// from outside the app) with an optional CurrentValue, or only CurrentValue (what it is worth
// today).
type NewInput struct {
	Details
	Name          string
	Currency      string
	Amount        int64
	UnixTime      int64
	FromAccountId int64
	CurrentValue  int64
}

// MoveInput is a deposit or a redemption. OtherAccountId 0 means outside the app.
type MoveInput struct {
	AccountId      int64
	OtherAccountId int64
	Amount         int64
	UnixTime       int64
	// QuantityMicro is the quotas bought or sold (FII and ETF), 0 when not informed.
	QuantityMicro int64
}

// View is a holding with its account and computed values.
type View struct {
	*Holding
	Name     string `json:"name"`
	Currency string `json:"currency"`
	// Invested is the principal; Value the balance of the account; Result = Value - Invested.
	Invested int64 `json:"invested"`
	Value    int64 `json:"value"`
	Result   int64 `json:"result"`
	// AveragePrice is Invested per quota in centavos, 0 when unknown.
	AveragePrice int64 `json:"averagePrice"`
	// ValueUnixTime is when the owner last gave the value of the holding.
	ValueUnixTime int64 `json:"valueUnixTime"`
}

// ValueResult is the outcome of a value confirmation. Difference is the yield (positive) or loss.
type ValueResult struct {
	Difference int64 `json:"difference"`
	Holding    *View `json:"holding"`
}

// IsHolding reports whether the account holds an investment.
func (s *Service) IsHolding(ctx context.Context, uid, accountId int64) (bool, error) {
	holding, err := s.Store.Get(ctx, uid, accountId)
	return holding != nil, err
}

// NotWithdrawable returns the accounts of the holdings whose money cannot leave within a day of
// now (see Details.WithdrawableWithinADay).
func (s *Service) NotWithdrawable(ctx context.Context, uid int64, now time.Time) (map[int64]bool, error) {
	holdings, err := s.Store.List(ctx, uid)
	if err != nil {
		return nil, err
	}

	today := now.Format(taxrules.DateLayout)
	accounts := map[int64]bool{}
	for _, holding := range holdings {
		if !holding.WithdrawableWithinADay(today) {
			accounts[holding.AccountId] = true
		}
	}

	return accounts, nil
}

// List returns the holdings in account display order.
func (s *Service) List(ctx context.Context, uid int64) ([]View, error) {
	holdings, err := s.Store.List(ctx, uid)
	if err != nil {
		return nil, err
	}

	views := make([]View, 0, len(holdings))
	order := make(map[int64]int32, len(holdings))
	for _, holding := range holdings {
		account, err := s.Accounts.GetAccount(ctx, uid, holding.AccountId)
		if errors.Is(err, errs.ErrAccountNotFound) || (err == nil && (account == nil || account.Deleted)) {
			continue // the account was deleted; the holding disappears with it
		}
		if err != nil {
			return nil, err
		}

		view, err := s.view(ctx, uid, holding, account)
		if err != nil {
			return nil, err
		}
		order[holding.AccountId] = account.DisplayOrder
		views = append(views, *view)
	}

	slices.SortStableFunc(views, func(a, b View) int { return int(order[a.AccountId] - order[b.AccountId]) })

	return views, nil
}

func (s *Service) view(ctx context.Context, uid int64, holding *Holding, account *models.Account) (*View, error) {
	transactions, err := s.Ledger.AccountTransactions(ctx, uid, holding.AccountId)
	if err != nil {
		return nil, err
	}
	events, err := s.Store.ListEvents(ctx, uid, holding.AccountId)
	if err != nil {
		return nil, err
	}

	invested := Principal(transactions, holding.AccountId, events)
	valueTime := holding.CreatedUnixTime
	for _, e := range events {
		if e.Kind == EventValue || e.Priced {
			valueTime = max(valueTime, e.UnixTime)
		}
	}

	return &View{
		Holding:       holding,
		Name:          account.Name,
		Currency:      account.Currency,
		Invested:      invested,
		Value:         account.Balance,
		Result:        account.Balance - invested,
		AveragePrice:  averagePrice(invested, holding.QuantityMicro),
		ValueUnixTime: valueTime,
	}, nil
}

func (s *Service) load(ctx context.Context, uid, accountId int64) (*Holding, *models.Account, error) {
	holding, err := s.Store.Get(ctx, uid, accountId)
	if err != nil {
		return nil, nil, err
	}
	if holding == nil {
		return nil, nil, ErrHoldingNotFound
	}

	account, err := s.Accounts.GetAccount(ctx, uid, accountId)
	if err != nil || account == nil || account.Uid != uid || account.Deleted {
		return nil, nil, ErrHoldingNotFound
	}

	return holding, account, nil
}

// Get returns one holding.
func (s *Service) Get(ctx context.Context, uid, accountId int64) (*View, error) {
	holding, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	return s.view(ctx, uid, holding, account)
}

// otherAccount returns the account on the other side of a transfer with a holding of currency.
func (s *Service) otherAccount(ctx context.Context, uid int64, currency string, holdingId, otherId int64) (*models.Account, error) {
	if otherId == holdingId {
		return nil, errs.ErrTransactionSourceAndDestinationIdCannotBeEqual
	}

	other, err := s.Accounts.GetAccount(ctx, uid, otherId)
	if err != nil || other == nil || other.Uid != uid || other.Deleted {
		return nil, errs.ErrAccountNotFound
	}
	if other.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return nil, errs.ErrCannotAddTransactionToParentAccount
	}
	if other.Hidden {
		return nil, errs.ErrCannotAddTransactionToHiddenAccount
	}
	if other.Currency != currency {
		return nil, errs.ErrAccountCurrencyInvalid
	}
	// No card, debt or meal voucher money (ADR-0036).
	if !other.Category.IsAsset() || other.Category == models.ACCOUNT_CATEGORY_MEAL_VOUCHER {
		return nil, ErrAccountNotUsable
	}

	return other, nil
}

// transfer records the base transfer of a deposit or withdrawal and returns its id.
func (s *Service) transfer(ctx context.Context, uid int64, kind string, holding *models.Account, otherId, amount, unixTime int64, loc *time.Location) (int64, error) {
	categoryId, err := s.Writer.DefaultCategoryId(ctx, uid, kind)
	if err != nil {
		return 0, err
	}
	if categoryId == 0 {
		return 0, savings.ErrTransferCategoryMissing
	}

	comment := "Aporte no investimento " + holding.Name
	if kind == savings.CheckWithdrawal {
		comment = "Resgate do investimento " + holding.Name
	}

	return s.Writer.Create(ctx, savings.NewTransaction{
		Uid: uid, Kind: kind, BoxAccountId: holding.AccountId, OtherAccountId: otherId, CategoryId: categoryId,
		Amount: amount, UnixTime: unixTime, TimezoneUtcOffset: utcOffset(unixTime, loc), Comment: comment,
	})
}

func utcOffset(unixTime int64, loc *time.Location) int16 {
	_, offset := time.Unix(unixTime, 0).In(loc).Zone()
	return int16(offset / 60)
}

// Create creates a holding with its own account. Everything is undone when a step fails. A request
// repeated with the same key returns the first holding with replayed=true.
func (s *Service) Create(ctx context.Context, uid int64, in NewInput, key string, now time.Time) (*View, bool, error) {
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, idempotency.ApiError(err)
		}
	}
	defer s.lock(uid)()

	if accountId, found, err := s.Store.ReplayedAdd(ctx, uid, key); err != nil {
		return nil, false, err
	} else if found {
		view, err := s.Get(ctx, uid, accountId)
		return view, true, err
	}

	name := strings.TrimSpace(in.Name)
	details := in.Details.normalize()
	if name == "" || utf8.RuneCountInString(name) > maxNameLength || len(in.Currency) != 3 {
		return nil, false, invalid("name and currency are required")
	}
	if err := details.Validate(); err != nil {
		return nil, false, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}
	if in.Amount < 0 || in.Amount > MaxAmount || in.CurrentValue < 0 || in.CurrentValue > MaxAmount ||
		(in.Amount == 0 && in.CurrentValue == 0) || in.UnixTime < 0 || in.UnixTime > now.Unix() ||
		in.FromAccountId < 0 || (in.FromAccountId > 0 && in.Amount == 0) {
		return nil, false, invalid("amount is invalid")
	}

	unixTime := in.UnixTime
	if unixTime == 0 || in.Amount == 0 {
		unixTime = now.Unix()
	}

	if in.FromAccountId > 0 {
		source, err := s.otherAccount(ctx, uid, in.Currency, 0, in.FromAccountId)
		if err != nil {
			return nil, false, err
		}
		if err := savings.CheckFunds(source, in.Amount); err != nil {
			return nil, false, err
		}
	}

	accountId, err := s.Opener.CreateAccount(ctx, uid, name, in.Currency, now)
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

	amount, known := in.Amount, true
	if amount == 0 {
		amount, known = in.CurrentValue, false
	}
	opening := &Event{Uid: uid, AccountId: accountId, Kind: EventOpening, Amount: amount, External: in.FromAccountId == 0, QuantityMicro: details.QuantityMicro, UnixTime: unixTime}
	events := []*Event{opening}

	account, err := s.Accounts.GetAccount(ctx, uid, accountId)
	if err == nil {
		if in.FromAccountId > 0 {
			transactionId, err = s.transfer(ctx, uid, savings.CheckDeposit, account, in.FromAccountId, amount, unixTime, now.Location())
		} else {
			transactionId, err = s.Writer.Create(ctx, savings.NewTransaction{
				Uid: uid, Kind: savings.CheckOpening, BoxAccountId: accountId, Amount: amount, UnixTime: unixTime,
				TimezoneUtcOffset: utcOffset(unixTime, now.Location()), Comment: "Saldo inicial do investimento " + name,
			})
		}
	}
	if err == nil && in.CurrentValue > 0 && in.CurrentValue != amount {
		var delta int64
		delta, err = s.Balances.SetBalance(ctx, uid, accountId, in.CurrentValue, now)
		events = append(events, &Event{Uid: uid, AccountId: accountId, Kind: EventValue, Amount: delta, UnixTime: now.Unix()})
	}
	if err != nil {
		undo()
		return nil, false, err
	}
	opening.TransactionId = transactionId

	holding := &Holding{AccountId: accountId, Uid: uid, Details: details, InvestedKnown: known}
	stored, replayed, err := s.Store.Add(ctx, holding, events, key)
	if err != nil {
		undo()
		return nil, false, err
	}
	if replayed {
		undo()
		accountId = stored
	}

	view, err := s.Get(ctx, uid, accountId)
	return view, replayed, err
}

// Modify changes the name and the details of a holding. A quantity replaces the quotas held (it
// corrects the position without touching money); keepQuantity leaves them.
func (s *Service) Modify(ctx context.Context, uid, accountId int64, name string, details Details, loc *time.Location) (*View, error) {
	defer s.lock(uid)()

	holding, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	details = details.normalize()
	if details.QuantityMicro == keepQuantity {
		details.QuantityMicro = 0
		if details.holdsQuotas() {
			details.QuantityMicro = holding.QuantityMicro
		}
	}
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return nil, invalid("name is required")
	}
	if err := details.Validate(); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if name != account.Name {
		if err := s.Opener.Rename(ctx, uid, accountId, name, loc); err != nil {
			return nil, err
		}
	}

	holding.Details = details
	if err := s.Store.Update(ctx, holding); err != nil {
		return nil, err
	}

	return s.Get(ctx, uid, accountId)
}

// Deposit puts more money in a holding; Redeem takes money out. Both move money between accounts
// (or from and to outside the app), so neither is income or expense. With the quotas traded on a
// known position, the value becomes the quotas left at the price of the trade (ADR-0046).
func (s *Service) Deposit(ctx context.Context, uid int64, in MoveInput, key string, now time.Time) (*View, bool, error) {
	return s.move(ctx, uid, EventDeposit, in, key, now)
}

// Redeem takes money out of a holding.
func (s *Service) Redeem(ctx context.Context, uid int64, in MoveInput, key string, now time.Time) (*View, bool, error) {
	return s.move(ctx, uid, EventRedeem, in, key, now)
}

func (s *Service) move(ctx context.Context, uid int64, kind string, in MoveInput, key string, now time.Time) (*View, bool, error) {
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, idempotency.ApiError(err)
		}
	}
	defer s.lock(uid)()

	if accountId, found, err := s.Store.ReplayedEvent(ctx, uid, key); err != nil {
		return nil, false, err
	} else if found {
		view, err := s.Get(ctx, uid, accountId)
		return view, true, err
	}

	if in.Amount <= 0 || in.Amount > MaxAmount || in.UnixTime < 0 || in.UnixTime > now.Unix() || in.OtherAccountId < 0 {
		return nil, false, invalid("amount is invalid")
	}
	if in.QuantityMicro < 0 || in.QuantityMicro > MaxQuantityMicro {
		return nil, false, invalid("quantityMicro is out of range")
	}

	holding, account, err := s.load(ctx, uid, in.AccountId)
	if err != nil {
		return nil, false, err
	}
	if in.QuantityMicro != 0 && !holding.holdsQuotas() {
		return nil, false, invalid("quantityMicro only applies to fii and etf")
	}
	current, err := s.view(ctx, uid, holding, account)
	if err != nil {
		return nil, false, err
	}

	held, quantity := holding.QuantityMicro, in.QuantityMicro
	// Taking the whole value out sells every quota.
	if kind == EventRedeem && quantity == 0 && in.Amount == account.Balance {
		quantity = held
	}
	// The position is unknown when there is money in it and no quantity: a trade cannot tell how
	// many quotas are left, so only the money moves.
	priced := quantity > 0 && (held > 0 || (account.Balance == 0 && current.Invested == 0))
	var after trade
	if priced {
		if after, err = priceTrade(kind, held, quantity, in.Amount); err != nil {
			return nil, false, err
		}
	} else if kind == EventRedeem && account.Balance < in.Amount {
		return nil, false, ErrRedeemTooMuch
	}

	unixTime := in.UnixTime
	if unixTime == 0 {
		unixTime = now.Unix()
	}
	event := &Event{Uid: uid, AccountId: in.AccountId, Kind: kind, Amount: in.Amount, External: in.OtherAccountId == 0,
		QuantityMicro: quantity, Priced: priced, UnixTime: unixTime}
	before := account.Balance
	if priced {
		revalued := after.revalued - before
		event.RevaluedAmount = &revalued
	}
	target := before + in.Amount
	if kind == EventRedeem {
		target = before - in.Amount
	}
	var position *Holding
	if priced {
		target = after.value
		if kind == EventRedeem {
			cost, ok := mulDiv(current.Invested, quantity, held)
			if !ok {
				return nil, false, invalid("amount is invalid")
			}
			event.CostAmount = cost
		}
		holding.QuantityMicro = after.held
		position = holding
	}

	var undo func()
	if in.OtherAccountId > 0 {
		other, err := s.otherAccount(ctx, uid, account.Currency, in.AccountId, in.OtherAccountId)
		if err != nil {
			return nil, false, err
		}
		transferKind := savings.CheckWithdrawal
		if kind == EventDeposit {
			transferKind = savings.CheckDeposit
			if err := savings.CheckFunds(other, in.Amount); err != nil {
				return nil, false, err
			}
		}
		// The previous position takes the price of the trade before the money moves, so the value
		// never goes below zero.
		restore := func() {}
		if priced && after.revalued != before {
			if _, err := s.Balances.SetBalance(ctx, uid, in.AccountId, after.revalued, now); err != nil {
				return nil, false, err
			}
			restore = func() { _, _ = s.Balances.SetBalance(ctx, uid, in.AccountId, before, now) }
		}
		event.TransactionId, err = s.transfer(ctx, uid, transferKind, account, in.OtherAccountId, in.Amount, unixTime, now.Location())
		if err != nil {
			restore()
			return nil, false, err
		}
		undo = func() {
			_ = s.Writer.Delete(ctx, uid, event.TransactionId)
			restore()
		}
	} else {
		if target > MaxAmount {
			return nil, false, invalid("amount is invalid")
		}
		if _, err := s.Balances.SetBalance(ctx, uid, in.AccountId, target, now); err != nil {
			return nil, false, err
		}
		undo = func() { _, _ = s.Balances.SetBalance(ctx, uid, in.AccountId, before, now) }
	}

	replayed, err := s.Store.AddEvent(ctx, event, position, key)
	if err != nil {
		undo()
		return nil, false, err
	}
	if replayed {
		undo()
	}

	view, err := s.Get(ctx, uid, in.AccountId)
	return view, replayed, err
}

// ConfirmValue records what the holding is worth today. The difference is a yield or a loss, kept
// as a balance modification, never as income or expense. The same value again changes nothing.
func (s *Service) ConfirmValue(ctx context.Context, uid, accountId, value int64, now time.Time) (*ValueResult, error) {
	if value < 0 || value > MaxAmount {
		return nil, invalid("value is out of range")
	}

	defer s.lock(uid)()

	_, account, err := s.load(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	var difference int64
	if value != account.Balance {
		before := account.Balance
		if difference, err = s.Balances.SetBalance(ctx, uid, accountId, value, now); err != nil {
			return nil, err
		}
		if difference != 0 {
			event := &Event{Uid: uid, AccountId: accountId, Kind: EventValue, Amount: difference, UnixTime: now.Unix()}
			if _, err := s.Store.AddEvent(ctx, event, nil, ""); err != nil {
				_, _ = s.Balances.SetBalance(ctx, uid, accountId, before, now)
				return nil, err
			}
		}
	}

	view, err := s.Get(ctx, uid, accountId)
	if err != nil {
		return nil, err
	}

	return &ValueResult{Difference: difference, Holding: view}, nil
}

// DeleteInput says what happens to the money of a holding being deleted. The zero value leaves it
// on the account.
type DeleteInput struct {
	// ToAccountId receives the whole balance as a transfer.
	ToAccountId int64
	// Balance is the balance the owner saw when choosing to move it.
	Balance int64
}

// Delete removes the holding details and events, as deleting a savings box does: the account and
// its transactions stay. An emptied account is hidden and one that never moved money is deleted.
// It returns the amount moved to another account.
func (s *Service) Delete(ctx context.Context, uid, accountId int64, in DeleteInput, now time.Time) (int64, error) {
	defer s.lock(uid)()

	holding, err := s.Store.Get(ctx, uid, accountId)
	if err != nil {
		return 0, err
	}
	if holding == nil {
		return 0, ErrHoldingNotFound
	}

	var transferId, moved int64
	if in.ToAccountId != 0 {
		_, account, err := s.load(ctx, uid, accountId)
		if err != nil {
			return 0, err
		}
		if account.Balance != in.Balance || account.Balance <= 0 {
			return 0, ErrBalanceChanged
		}
		if _, err := s.otherAccount(ctx, uid, account.Currency, accountId, in.ToAccountId); err != nil {
			return 0, err
		}
		moved = account.Balance
		if transferId, err = s.transfer(ctx, uid, savings.CheckWithdrawal, account, in.ToAccountId, moved, now.Unix(), now.Location()); err != nil {
			return 0, err
		}
	}

	// Kept on the received dividends; the account may be gone already.
	name := ""
	if account, err := s.Accounts.GetAccount(ctx, uid, accountId); err == nil && account != nil {
		name = account.Name
	}

	if err := s.Store.Delete(ctx, uid, accountId, name); err != nil {
		if transferId != 0 {
			_ = s.Writer.Delete(ctx, uid, transferId)
		}
		return 0, err
	}

	// The holding is already gone, so a failure while tidying its account is not reported.
	if account, err := s.Accounts.GetAccount(ctx, uid, accountId); err == nil && account != nil && account.Balance == 0 {
		if transactions, err := s.Ledger.AccountTransactions(ctx, uid, accountId); err == nil {
			if len(transactions) == 0 {
				_ = s.Opener.DeleteAccount(ctx, uid, accountId)
			} else {
				_ = s.Opener.HideAccount(ctx, uid, accountId)
			}
		}
	}

	return moved, nil
}

func invalid(msg string) *errs.Error {
	return errs.NewIncompleteOrIncorrectSubmissionError(errInvalid(msg))
}
