package investments

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
)

// Dividends (proventos, issue #665): what a holding paid, or what the owner expects it to pay. A
// received one with a destination is an income on that account, on its day, in the yield category
// of the savings boxes (ADR-0048); the holding's invested and value do not change. An expected one,
// or one paid outside the app, moves no money.

// Dividend status.
const (
	DividendReceived = "received"
	DividendExpected = "expected"
)

const (
	minDividendYear      = 2000
	maxDividendYearAhead = 10
	dividendMonths       = 12
)

// Dividend is one payment of a holding.
type Dividend struct {
	DividendId int64 `xorm:"PK" json:"id,string"`
	Uid        int64 `xorm:"NOT NULL" json:"-"`
	AccountId  int64 `xorm:"NOT NULL" json:"accountId,string"`
	// HoldingName is the name when the dividend was noted or the holding deleted.
	HoldingName string `xorm:"VARCHAR(64) NOT NULL" json:"holdingName"`
	Currency    string `xorm:"VARCHAR(3) NOT NULL" json:"currency"`
	Amount      int64  `xorm:"NOT NULL" json:"amount"`
	// Date is "YYYY-MM-DD": when it was paid, or when it is due.
	Date string `xorm:"'dividend_date' VARCHAR(10) NOT NULL" json:"date"`
	// ToAccountId is the account that got the money, 0 when it went outside the app.
	ToAccountId int64  `xorm:"NOT NULL" json:"toAccountId,string"`
	Status      string `xorm:"VARCHAR(16) NOT NULL" json:"status"`
	// TransactionId is the income of a received dividend, 0 when no money moved in the app.
	TransactionId   int64 `xorm:"NOT NULL" json:"transactionId,string"`
	CreatedUnixTime int64 `json:"createdUnixTime"`
	UpdatedUnixTime int64 `json:"-"`
}

// TableName returns the database table name.
func (Dividend) TableName() string { return "finance_investment_dividends" }

// DividendView is a dividend with the current state of its holding.
type DividendView struct {
	Dividend
	HoldingDeleted bool `json:"holdingDeleted"`
}

// DividendMonth is what was received in a month.
type DividendMonth struct {
	Year  int   `json:"year"`
	Month int   `json:"month"`
	Total int64 `json:"total"`
}

// Dividends is the response of dividends/list.json. The totals count Currency only.
type Dividends struct {
	Currency  string         `json:"currency"`
	Dividends []DividendView `json:"dividends"`
	// Months are the last 12, oldest first, the current one last.
	Months []DividendMonth `json:"months"`
	// YearTotal is what was received in the current year; YearAverage divides it by the months of
	// the year so far, the current one included, rounded half up.
	YearTotal   int64 `json:"yearTotal"`
	YearAverage int64 `json:"yearAverage"`
	// ExpectedTotal adds every expected dividend, overdue ones included.
	ExpectedTotal     int64    `json:"expectedTotal"`
	SkippedCurrencies []string `json:"skippedCurrencies"`
}

// SummarizeDividends computes the totals of dividends as of now in the client's time zone.
func SummarizeDividends(dividends []DividendView, currency string, now time.Time) *Dividends {
	out := &Dividends{Currency: currency, Dividends: dividends, Months: make([]DividendMonth, dividendMonths), SkippedCurrencies: []string{}}
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	index := map[string]int{}
	for i := range out.Months {
		m := first.AddDate(0, i-dividendMonths+1, 0)
		out.Months[i] = DividendMonth{Year: m.Year(), Month: int(m.Month())}
		index[m.Format(monthLayout)] = i
	}

	year := first.Format("2006")
	for _, d := range dividends {
		if d.Currency != currency {
			if !slices.Contains(out.SkippedCurrencies, d.Currency) {
				out.SkippedCurrencies = append(out.SkippedCurrencies, d.Currency)
			}
			continue
		}
		if d.Status == DividendExpected {
			out.ExpectedTotal += d.Amount
			continue
		}
		month := d.Date[:len(monthLayout)]
		if i, ok := index[month]; ok {
			out.Months[i].Total += d.Amount
		}
		if month[:4] == year && month <= first.Format(monthLayout) {
			out.YearTotal += d.Amount
		}
	}
	months := int64(now.Month())
	out.YearAverage = (out.YearTotal + months/2) / months
	slices.Sort(out.SkippedCurrencies)

	return out
}

// Dividends lists every dividend, newest date first, with the totals in currency.
func (s *Service) Dividends(ctx context.Context, uid int64, currency string, now time.Time) (*Dividends, error) {
	stored, err := s.Store.ListDividends(ctx, uid)
	if err != nil {
		return nil, err
	}
	holdings, err := s.Store.List(ctx, uid)
	if err != nil {
		return nil, err
	}

	names := map[int64]string{}
	for _, holding := range holdings {
		account, err := s.Accounts.GetAccount(ctx, uid, holding.AccountId)
		if errors.Is(err, errs.ErrAccountNotFound) || (err == nil && (account == nil || account.Deleted)) {
			continue
		}
		if err != nil {
			return nil, err
		}
		names[holding.AccountId] = account.Name
	}

	views := make([]DividendView, 0, len(stored))
	for _, d := range stored {
		view := DividendView{Dividend: *d}
		if name, ok := names[d.AccountId]; ok {
			view.HoldingName = name
		} else {
			view.HoldingDeleted = true
		}
		views = append(views, view)
	}

	return SummarizeDividends(views, currency, now), nil
}

// DividendInput is what the owner types about a dividend.
type DividendInput struct {
	AccountId   int64
	Amount      int64
	Date        string
	ToAccountId int64
	Status      string
}

func checkDividend(amount int64, date, status string, toAccountId int64, now time.Time) error {
	if amount <= 0 || amount > MaxAmount || toAccountId < 0 {
		return invalid("amount is invalid")
	}
	day, err := time.Parse(rates.DateLayout, date)
	if err != nil || day.Year() < minDividendYear || day.Year() > now.Year()+maxDividendYearAhead ||
		(status == DividendReceived && date > now.Format(rates.DateLayout)) {
		return invalid("date is invalid")
	}

	return nil
}

// destination checks the account that gets a dividend. A holding is refused: its money changes
// only through the module, and an income there would look like a yield of its value. A savings box
// takes it as any other income that is not a confirmed yield: a deposit of that day.
func (s *Service) destination(ctx context.Context, uid int64, currency string, holdingId, toAccountId int64) error {
	if toAccountId == 0 {
		return nil
	}
	if _, err := s.otherAccount(ctx, uid, currency, holdingId, toAccountId); err != nil {
		return err
	}
	holding, err := s.Store.Get(ctx, uid, toAccountId)
	if err != nil {
		return err
	}
	if holding != nil {
		return ErrAccountNotUsable
	}

	return nil
}

// pay records the income of a received dividend, sets its TransactionId and returns how to undo it.
func (s *Service) pay(ctx context.Context, d *Dividend, now time.Time) (func(), error) {
	if d.Status != DividendReceived || d.ToAccountId == 0 {
		return func() {}, nil
	}
	categoryId, err := s.Writer.DefaultCategoryId(ctx, d.Uid, savings.CheckYield)
	if err != nil {
		return nil, err
	}
	if categoryId == 0 {
		return nil, savings.ErrYieldCategoryMissing
	}

	// Noon of its day; today's is now, which is after an account created today.
	unixTime := now.Unix()
	if d.Date != now.Format(rates.DateLayout) {
		day, err := time.ParseInLocation(rates.DateLayout, d.Date, now.Location())
		if err != nil {
			return nil, err
		}
		unixTime = day.Add(12 * time.Hour).Unix()
	}

	d.TransactionId, err = s.Writer.Create(ctx, savings.NewTransaction{
		Uid: d.Uid, Kind: savings.CheckYield, BoxAccountId: d.ToAccountId, CategoryId: categoryId, Amount: d.Amount,
		UnixTime: unixTime, TimezoneUtcOffset: utcOffset(unixTime, now.Location()), Comment: "Provento de " + d.HoldingName,
	})
	if err != nil {
		return nil, err
	}

	return func() { _ = s.Writer.Delete(ctx, d.Uid, d.TransactionId) }, nil
}

// Dividend returns one dividend.
func (s *Service) Dividend(ctx context.Context, uid, dividendId int64) (*Dividend, error) {
	dividend, err := s.Store.GetDividend(ctx, uid, dividendId)
	if err == nil && dividend == nil {
		err = ErrDividendNotFound
	}

	return dividend, err
}

// AddDividend notes a dividend of a holding. A request repeated with the same key returns the
// first one with replayed=true.
func (s *Service) AddDividend(ctx context.Context, uid int64, in DividendInput, key string, now time.Time) (*Dividend, bool, error) {
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, idempotency.ApiError(err)
		}
	}
	defer s.lock(uid)()

	if id, found, err := s.Store.ReplayedDividend(ctx, uid, key); err != nil {
		return nil, false, err
	} else if found {
		dividend, err := s.Dividend(ctx, uid, id)
		return dividend, true, err
	}

	if in.Status != DividendReceived && in.Status != DividendExpected {
		return nil, false, invalid("status must be received or expected")
	}
	if err := checkDividend(in.Amount, in.Date, in.Status, in.ToAccountId, now); err != nil {
		return nil, false, err
	}
	_, account, err := s.load(ctx, uid, in.AccountId)
	if err != nil {
		return nil, false, err
	}
	if err := s.destination(ctx, uid, account.Currency, in.AccountId, in.ToAccountId); err != nil {
		return nil, false, err
	}

	dividend := &Dividend{Uid: uid, AccountId: in.AccountId, HoldingName: account.Name, Currency: account.Currency,
		Amount: in.Amount, Date: in.Date, ToAccountId: in.ToAccountId, Status: in.Status}
	undo, err := s.pay(ctx, dividend, now)
	if err != nil {
		return nil, false, err
	}
	id, replayed, err := s.Store.AddDividend(ctx, dividend, key)
	if err != nil {
		undo()
		return nil, false, err
	}
	if replayed {
		undo()
		dividend, err = s.Dividend(ctx, uid, id)
	}

	return dividend, replayed, err
}

// ModifyDividend replaces the amount, date and destination of an expected dividend.
func (s *Service) ModifyDividend(ctx context.Context, uid, dividendId int64, in DividendInput, now time.Time) (*Dividend, error) {
	defer s.lock(uid)()

	dividend, err := s.Dividend(ctx, uid, dividendId)
	if err != nil {
		return nil, err
	}
	if dividend.Status != DividendExpected {
		return nil, ErrDividendNotExpected
	}
	if err := checkDividend(in.Amount, in.Date, DividendExpected, in.ToAccountId, now); err != nil {
		return nil, err
	}
	if err := s.destination(ctx, uid, dividend.Currency, dividend.AccountId, in.ToAccountId); err != nil {
		return nil, err
	}

	dividend.Amount, dividend.Date, dividend.ToAccountId = in.Amount, in.Date, in.ToAccountId
	if _, err := s.Store.UpdateDividend(ctx, dividend, ""); err != nil {
		return nil, err
	}

	return dividend, nil
}

// ReceiptInput says what was actually paid. A zero Amount, an empty Date and a nil ToAccountId
// keep what was expected; the date, when in the future, becomes today.
type ReceiptInput struct {
	Amount      int64
	Date        string
	ToAccountId *int64
}

// ReceiveDividend marks an expected dividend as received and moves its money.
func (s *Service) ReceiveDividend(ctx context.Context, uid, dividendId int64, in ReceiptInput, key string, now time.Time) (*Dividend, bool, error) {
	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, idempotency.ApiError(err)
		}
	}
	defer s.lock(uid)()

	if id, found, err := s.Store.ReplayedReceipt(ctx, uid, key); err != nil {
		return nil, false, err
	} else if found {
		dividend, err := s.Dividend(ctx, uid, id)
		return dividend, true, err
	}

	dividend, err := s.Dividend(ctx, uid, dividendId)
	if err != nil {
		return nil, false, err
	}
	if dividend.Status != DividendExpected {
		return nil, false, ErrDividendNotExpected
	}
	if in.Amount != 0 {
		dividend.Amount = in.Amount
	}
	if in.Date != "" {
		dividend.Date = in.Date
	} else {
		dividend.Date = min(dividend.Date, now.Format(rates.DateLayout))
	}
	if in.ToAccountId != nil {
		dividend.ToAccountId = *in.ToAccountId
	}
	dividend.Status = DividendReceived
	if err := checkDividend(dividend.Amount, dividend.Date, dividend.Status, dividend.ToAccountId, now); err != nil {
		return nil, false, err
	}
	if err := s.destination(ctx, uid, dividend.Currency, dividend.AccountId, dividend.ToAccountId); err != nil {
		return nil, false, err
	}

	undo, err := s.pay(ctx, dividend, now)
	if err != nil {
		return nil, false, err
	}
	replayed, err := s.Store.UpdateDividend(ctx, dividend, key)
	if err != nil {
		undo()
		return nil, false, err
	}
	if replayed {
		undo()
		dividend, err = s.Dividend(ctx, uid, dividendId)
	}

	return dividend, replayed, err
}

// DeleteDividend removes a dividend and returns it, deleting its income too, even if edited by
// hand since; one already deleted is fine. The income goes first, so a failure after it is solved
// by deleting again.
func (s *Service) DeleteDividend(ctx context.Context, uid, dividendId int64) (*Dividend, error) {
	defer s.lock(uid)()

	dividend, err := s.Dividend(ctx, uid, dividendId)
	if err != nil {
		return nil, err
	}
	if dividend.TransactionId != 0 {
		if err := s.Writer.Delete(ctx, uid, dividend.TransactionId); err != nil && !errors.Is(err, errs.ErrTransactionNotFound) {
			return nil, err
		}
	}
	if err := s.Store.DeleteDividend(ctx, uid, dividendId); err != nil {
		return nil, err
	}

	return dividend, nil
}
