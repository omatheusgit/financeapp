package cards

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

var brt = time.FixedZone("BRT", -3*60*60)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, brt) }

func TestStatementPeriod(t *testing.T) {
	cases := []struct {
		name               string
		closingDay, dueDay int
		year               int
		month              time.Month
		start, closing     time.Time
		due                time.Time
	}{
		{"closes before due, same month", 3, 10, 2027, time.January, date(2026, time.December, 4), date(2027, time.January, 3), date(2027, time.January, 10)},
		{"closing day after due day: due falls next month", 25, 5, 2027, time.January, date(2026, time.November, 26), date(2026, time.December, 25), date(2027, time.January, 5)},
		{"due day 31 in February", 20, 31, 2027, time.February, date(2027, time.January, 21), date(2027, time.February, 20), date(2027, time.February, 28)},
		{"due day 31 in leap February", 20, 31, 2028, time.February, date(2028, time.January, 21), date(2028, time.February, 20), date(2028, time.February, 29)},
		{"due day 31 in April", 20, 31, 2027, time.April, date(2027, time.March, 21), date(2027, time.April, 20), date(2027, time.April, 30)},
		{"closing day 31 clamped in February", 31, 10, 2027, time.March, date(2027, time.February, 1), date(2027, time.February, 28), date(2027, time.March, 10)},
		{"closing 30 due 31 in February keeps months contiguous", 30, 31, 2027, time.February, date(2027, time.January, 31), date(2027, time.February, 28), date(2027, time.February, 28)},
		{"closing 30 due 31 in March", 30, 31, 2027, time.March, date(2027, time.March, 1), date(2027, time.March, 30), date(2027, time.March, 31)},
		{"year boundary", 28, 7, 2027, time.January, date(2026, time.November, 29), date(2026, time.December, 28), date(2027, time.January, 7)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := StatementPeriod(tc.closingDay, tc.dueDay, tc.year, tc.month, brt)
			if !p.Start.Equal(tc.start) {
				t.Errorf("start = %v, want %v", p.Start, tc.start)
			}
			if !p.Closing.Equal(tc.closing) {
				t.Errorf("closing = %v, want %v", p.Closing, tc.closing)
			}
			if want := tc.closing.AddDate(0, 0, 1).Add(-time.Second); !p.End.Equal(want) {
				t.Errorf("end = %v, want %v", p.End, want)
			}
			if !p.Due.Equal(tc.due) {
				t.Errorf("due = %v, want %v", p.Due, tc.due)
			}
		})
	}
}

func TestStatementPeriodsAreContiguous(t *testing.T) {
	cases := []struct{ closingDay, dueDay int }{{3, 10}, {25, 5}, {31, 10}, {30, 31}, {28, 1}, {1, 31}}

	for _, tc := range cases {
		prev := StatementPeriod(tc.closingDay, tc.dueDay, 2026, time.December, brt)
		for i := 1; i <= 36; i++ {
			ref := time.Date(2026, time.December, 1, 0, 0, 0, 0, brt).AddDate(0, i, 0)
			p := StatementPeriod(tc.closingDay, tc.dueDay, ref.Year(), ref.Month(), brt)
			if !p.Start.Equal(prev.End.Add(time.Second)) {
				t.Fatalf("closing %d due %d, %d-%02d: start %v is not right after previous end %v", tc.closingDay, tc.dueDay, ref.Year(), ref.Month(), p.Start, prev.End)
			}
			if p.Due.Before(p.Closing) {
				t.Fatalf("closing %d due %d, %d-%02d: due %v before closing %v", tc.closingDay, tc.dueDay, ref.Year(), ref.Month(), p.Due, p.Closing)
			}
			prev = p
		}
	}
}

func TestStatusAndOverdue(t *testing.T) {
	p := StatementPeriod(3, 10, 2027, time.January, brt)
	cases := []struct {
		name    string
		now     time.Time
		status  string
		overdue bool
	}{
		{"last second of closing day is open", date(2027, time.January, 3).Add(24*time.Hour - time.Second), StatusOpen, false},
		{"day after closing is closed", date(2027, time.January, 4), StatusClosed, false},
		{"due day is not overdue", date(2027, time.January, 10).Add(23 * time.Hour), StatusClosed, false},
		{"day after due is overdue", date(2027, time.January, 11), StatusClosed, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.StatusAt(tc.now); got != tc.status {
				t.Errorf("status = %s, want %s", got, tc.status)
			}
			if got := p.OverdueAt(tc.now); got != tc.overdue {
				t.Errorf("overdue = %v, want %v", got, tc.overdue)
			}
		})
	}
}

func TestValidateDays(t *testing.T) {
	cases := []struct {
		name               string
		closingDay, dueDay int
		ok                 bool
	}{
		{"valid", 3, 10, true},
		{"closing after due", 25, 5, true},
		{"zero closing", 0, 10, false},
		{"due 32", 3, 32, false},
		{"same day", 10, 10, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateDays(tc.closingDay, tc.dueDay); (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

func TestSumStatement(t *testing.T) {
	txs := []*models.Transaction{
		{Type: models.TRANSACTION_DB_TYPE_EXPENSE, Amount: 15990},
		{Type: models.TRANSACTION_DB_TYPE_EXPENSE, Amount: 4500},
		{Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 2000},       // refund
		{Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, Amount: 50000}, // statement payment
		{Type: models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, Amount: 100},
	}

	if got := SumStatement(txs); got != 18490 {
		t.Fatalf("sum = %d, want 18490", got)
	}
	if got := SumStatement([]*models.Transaction{{Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 300}}); got != -300 {
		t.Fatalf("refund only = %d, want -300", got)
	}
}

func TestCheckCardAccount(t *testing.T) {
	card := func(mod func(a *models.Account)) *models.Account {
		a := &models.Account{AccountId: 10, Uid: 7, Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}
		if mod != nil {
			mod(a)
		}
		return a
	}

	cases := []struct {
		name    string
		account *models.Account
		want    *errs.Error
	}{
		{"own card", card(nil), nil},
		{"missing", nil, errs.ErrAccountNotFound},
		{"other user", card(func(a *models.Account) { a.Uid = 8 }), errs.ErrAccountNotFound},
		{"deleted", card(func(a *models.Account) { a.Deleted = true }), errs.ErrAccountNotFound},
		{"parent", card(func(a *models.Account) { a.Type = models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS }), errs.ErrCannotAddTransactionToParentAccount},
		{"hidden", card(func(a *models.Account) { a.Hidden = true }), errs.ErrCannotAddTransactionToHiddenAccount},
		{"checking account", card(func(a *models.Account) { a.Category = models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT }), errs.ErrAccountCategoryInvalid},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CheckCardAccount(tc.account, 7); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// fakes

type fakeStore struct {
	settings   map[int64]*Settings
	statements []*Statement
	nextId     int64
}

func newFakeStore() *fakeStore { return &fakeStore{settings: map[int64]*Settings{}} }

func (s *fakeStore) ListSettings(_ context.Context, uid int64) ([]*Settings, error) {
	var out []*Settings
	for _, st := range s.settings {
		if st.Uid == uid {
			out = append(out, st)
		}
	}
	return out, nil
}

func (s *fakeStore) GetSettings(_ context.Context, uid, accountId int64) (*Settings, error) {
	if st, ok := s.settings[accountId]; ok && st.Uid == uid {
		c := *st
		return &c, nil
	}
	return nil, nil
}

func (s *fakeStore) SaveSettings(_ context.Context, st *Settings) error {
	c := *st
	s.settings[st.AccountId] = &c
	return nil
}

func (s *fakeStore) DeleteSettings(_ context.Context, uid, accountId int64) error {
	if st, ok := s.settings[accountId]; ok && st.Uid == uid {
		delete(s.settings, accountId)
	}
	return nil
}

func (s *fakeStore) GetStatement(_ context.Context, uid, accountId int64, year, month int) (*Statement, error) {
	for _, st := range s.statements {
		if st.Uid == uid && st.AccountId == accountId && st.ReferenceYear == year && st.ReferenceMonth == month {
			c := *st
			return &c, nil
		}
	}
	return nil, nil
}

func (s *fakeStore) SaveStatement(_ context.Context, st *Statement) error {
	if st.StatementId == 0 {
		for _, e := range s.statements { // unique (account_id, year, month)
			if e.AccountId == st.AccountId && e.ReferenceYear == st.ReferenceYear && e.ReferenceMonth == st.ReferenceMonth {
				return errInvalid("duplicate statement")
			}
		}
		s.nextId++
		st.StatementId = s.nextId
		c := *st
		s.statements = append(s.statements, &c)
		return nil
	}
	for i, e := range s.statements {
		if e.StatementId == st.StatementId {
			c := *st
			c.PaymentTransferCreated = e.PaymentTransferCreated // like XormStore: not updated here
			s.statements[i] = &c
		}
	}
	return nil
}

func (s *fakeStore) ClaimPaymentTransfer(_ context.Context, uid, statementId, staleTransactionId int64) (bool, error) {
	for _, e := range s.statements {
		if e.StatementId == statementId && e.Uid == uid && (!e.PaymentTransferCreated || (staleTransactionId > 0 && e.PaymentTransactionId == staleTransactionId)) {
			e.PaymentTransferCreated = true
			e.PaymentTransactionId = 0
			return true, nil
		}
	}
	return false, nil
}

func (s *fakeStore) ReleasePaymentTransfer(_ context.Context, uid, statementId int64) error {
	for _, e := range s.statements {
		if e.StatementId == statementId && e.Uid == uid {
			e.PaymentTransferCreated = false
		}
	}
	return nil
}

type fakeAccounts struct{ accounts []*models.Account }

func (f fakeAccounts) GetAccount(_ context.Context, uid, accountId int64) (*models.Account, error) {
	for _, a := range f.accounts {
		if a.AccountId == accountId && a.Uid == uid {
			return a, nil
		}
	}
	return nil, errs.ErrAccountNotFound
}

func (f fakeAccounts) ListAccounts(_ context.Context, uid int64) ([]*models.Account, error) {
	var out []*models.Account
	for _, a := range f.accounts {
		if a.Uid == uid {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f fakeAccounts) SetStatementDate(_ context.Context, account *models.Account, day int) error {
	account.Extend = &models.AccountExtend{CreditCardStatementDate: &day}
	return nil
}

type fakeTx struct {
	uid, accountId int64
	at             time.Time
	t              *models.Transaction
}

type fakeLedger struct {
	txs       []fakeTx
	transfers *fakeTransfers
}

func (f fakeLedger) Transactions(_ context.Context, uid, accountId int64, start, end time.Time) ([]*models.Transaction, error) {
	var out []*models.Transaction
	for _, x := range f.txs {
		if x.uid == uid && x.accountId == accountId && !x.at.Before(start) && !x.at.After(end) {
			out = append(out, x.t)
		}
	}
	if f.transfers != nil { // created payment transfers, seen from both accounts
		for _, p := range f.transfers.created {
			at := time.Unix(p.UnixTime, 0)
			if p.Uid != uid || at.Before(start) || at.After(end) {
				continue
			}
			if p.CardAccountId == accountId {
				out = append(out, &models.Transaction{Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, Amount: p.Amount})
			} else if p.SourceAccountId == accountId {
				out = append(out, &models.Transaction{Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, Amount: p.Amount})
			}
		}
	}
	return out, nil
}

func (f fakeLedger) TransactionExists(_ context.Context, uid, transactionId int64) (bool, error) {
	if f.transfers != nil {
		if p, ok := f.transfers.created[transactionId]; ok {
			return p.Uid == uid, nil
		}
	}
	return uid == 7 && transactionId == 900, nil
}

const (
	userA = int64(7)
	userB = int64(8)
	cardA = int64(10)
	cardB = int64(20)
)

func expense(account int64, at time.Time, amount int64) fakeTx {
	return fakeTx{uid: userA, accountId: account, at: at, t: &models.Transaction{Type: models.TRANSACTION_DB_TYPE_EXPENSE, Amount: amount}}
}

func newService() (*Service, *fakeStore) {
	store := newFakeStore()
	accounts := fakeAccounts{accounts: []*models.Account{
		{AccountId: cardA, Uid: userA, Name: "Cartão A", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
		{AccountId: 11, Uid: userA, Name: "Conta", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
		{AccountId: 12, Uid: userA, Name: "Conta em dólar", Currency: "USD", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
		{AccountId: 13, Uid: userA, Name: "Conta oculta", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Hidden: true},
		{AccountId: 14, Uid: userA, Name: "Conta mãe", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS},
		{AccountId: cardB, Uid: userB, Name: "Cartão B", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
		{AccountId: 21, Uid: userB, Name: "Conta B", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
	}}
	// closing 3, due 10: the January 2027 statement covers 2026-12-04 00:00 .. 2027-01-03 23:59:59.
	ledger := fakeLedger{txs: []fakeTx{
		expense(cardA, date(2026, time.December, 4).Add(-time.Second), 1000), // previous statement
		expense(cardA, date(2026, time.December, 4), 2000),
		expense(cardA, date(2027, time.January, 3).Add(24*time.Hour-time.Second), 3000),
		expense(cardA, date(2027, time.January, 4), 4000), // next statement
		{uid: userA, accountId: cardA, at: date(2026, time.December, 20), t: &models.Transaction{Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 500}},
		expense(11, date(2026, time.December, 20), 99999), // other account
	}}

	ledger.transfers = &fakeTransfers{created: map[int64]PaymentTransfer{}, categoryId: 300}

	return &Service{Store: store, Accounts: accounts, Ledger: ledger, Transfers: ledger.transfers}, store
}

func TestSaveSettingsKeepsStatementDateOnClosingDay(t *testing.T) {
	svc, _ := newService()
	// the statement date stops at 28: a later closing day leaves it unset
	for _, c := range []struct{ closing, want int }{{3, 3}, {28, 28}, {30, 0}} {
		if _, e := svc.SaveSettings(context.Background(), userA, cardA, c.closing, 10); e != nil {
			t.Fatal(e)
		}
		account, err := svc.Accounts.GetAccount(context.Background(), userA, cardA)
		if err != nil {
			t.Fatal(err)
		}
		if got := *account.Extend.CreditCardStatementDate; got != c.want {
			t.Errorf("closing %d: statement date = %d, want %d", c.closing, got, c.want)
		}
	}
}

func TestStatementPeriodBoundaries(t *testing.T) {
	svc, _ := newService()
	if _, e := svc.SaveSettings(context.Background(), userA, cardA, 3, 10); e != nil {
		t.Fatal(e)
	}

	cases := []struct {
		year   int
		month  time.Month
		amount int64
	}{
		{2026, time.December, 1000},
		{2027, time.January, 2000 + 3000 - 500},
		{2027, time.February, 4000},
	}

	for _, tc := range cases {
		cards, err := svc.ListCards(context.Background(), userA, tc.year, int(tc.month), date(2027, time.March, 1), brt)
		if err != nil {
			t.Fatal(err)
		}
		if len(cards) != 1 || cards[0].Statement == nil {
			t.Fatalf("%d-%02d: cards = %+v", tc.year, tc.month, cards)
		}
		if got := cards[0].Statement.Amount; got != tc.amount {
			t.Errorf("%d-%02d: amount = %d, want %d", tc.year, tc.month, got, tc.amount)
		}
	}
}

func TestListCardsOnlyOwnCreditCards(t *testing.T) {
	svc, _ := newService()
	cards, err := svc.ListCards(context.Background(), userA, 2027, 1, date(2027, time.January, 1), brt)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].AccountId != cardA || cards[0].Configured || cards[0].Statement != nil {
		t.Fatalf("cards = %+v", cards)
	}
}

func TestSettingsOwnership(t *testing.T) {
	cases := []struct {
		name      string
		uid       int64
		accountId int64
		want      *errs.Error
	}{
		{"own card", userA, cardA, nil},
		{"other user's card", userA, cardB, errs.ErrAccountNotFound},
		{"own checking account", userA, 11, errs.ErrAccountCategoryInvalid},
		{"missing account", userA, 999, errs.ErrAccountNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newService()
			_, e := svc.SaveSettings(context.Background(), tc.uid, tc.accountId, 3, 10)
			if e != tc.want {
				t.Fatalf("err = %v, want %v", e, tc.want)
			}
			if saved := len(store.settings) == 1; saved != (tc.want == nil) {
				t.Fatalf("saved = %v", saved)
			}
		})
	}

	svc, _ := newService()
	if _, e := svc.SaveSettings(context.Background(), userA, cardA, 3, 10); e != nil {
		t.Fatal(e)
	}
	if e := svc.DeleteSettings(context.Background(), userB, cardA); e != errs.ErrAccountNotFound {
		t.Fatalf("delete by other user: %v", e)
	}
}

func TestMarkPaidAndUnmark(t *testing.T) {
	svc, store := newService()
	ctx := context.Background()
	now := date(2027, time.January, 12) // after due: overdue until paid

	if _, e := svc.MarkPaid(ctx, userA, MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 4500, PaidUnixTime: now.Unix()}, now, brt); e == nil {
		t.Fatal("marking a card without settings was accepted")
	}

	if _, e := svc.SaveSettings(ctx, userA, cardA, 3, 10); e != nil {
		t.Fatal(e)
	}

	cards, _ := svc.ListCards(ctx, userA, 2027, 1, now, brt)
	if st := cards[0].Statement; st.Status != StatusClosed || !st.Overdue {
		t.Fatalf("before payment: %+v", st)
	}

	steps := []struct {
		name    string
		paid    bool
		status  string
		overdue bool
		rows    int
	}{
		{"mark paid", true, StatusPaid, false, 1},
		{"mark paid again updates the same row", true, StatusPaid, false, 1},
		{"unmark", false, StatusClosed, true, 1},
		{"mark paid after unmark", true, StatusPaid, false, 1},
	}

	for _, step := range steps {
		var view *StatementView
		var e *errs.Error
		if step.paid {
			view, e = svc.MarkPaid(ctx, userA, MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 4500, PaidUnixTime: now.Unix(), PaymentTransactionId: 900}, now, brt)
		} else {
			view, e = svc.Unmark(ctx, userA, cardA, 2027, 1, now, brt)
		}
		if e != nil {
			t.Fatalf("%s: %v", step.name, e)
		}
		if view.Status != step.status || view.Overdue != step.overdue {
			t.Fatalf("%s: view = %+v", step.name, view)
		}
		if len(store.statements) != step.rows {
			t.Fatalf("%s: rows = %d", step.name, len(store.statements))
		}
		row := store.statements[0]
		if step.paid && (row.PaidAmount != 4500 || row.ClosedAmount != 4500 || row.PaymentTransactionId != 900) {
			t.Fatalf("%s: row = %+v", step.name, row)
		}
		if !step.paid && (row.PaidAmount != 0 || row.PaidUnixTime != 0 || row.Status != StatusClosed) {
			t.Fatalf("%s: row = %+v", step.name, row)
		}

		cards, _ := svc.ListCards(ctx, userA, 2027, 1, now, brt)
		if cards[0].Statement.Status != step.status {
			t.Fatalf("%s: listed status = %s", step.name, cards[0].Statement.Status)
		}
	}
}

func TestMarkPaidRejects(t *testing.T) {
	now := date(2027, time.January, 12)
	cases := []struct {
		name string
		uid  int64
		req  MarkPaidRequest
		want *errs.Error
	}{
		{"other user's card", userB, MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 1, PaidUnixTime: now.Unix()}, errs.ErrAccountNotFound},
		{"unknown payment transaction", userA, MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 1, PaidUnixTime: now.Unix(), PaymentTransactionId: 901}, errs.ErrTransactionNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newService()
			if _, e := svc.SaveSettings(context.Background(), userA, cardA, 3, 10); e != nil {
				t.Fatal(e)
			}
			if _, e := svc.MarkPaid(context.Background(), tc.uid, tc.req, now, brt); e != tc.want {
				t.Fatalf("err = %v, want %v", e, tc.want)
			}
			if len(store.statements) != 0 {
				t.Fatal("statement stored")
			}
		})
	}

	svc, _ := newService()
	_, _ = svc.SaveSettings(context.Background(), userA, cardA, 3, 10)
	for _, req := range []MarkPaidRequest{
		{AccountId: cardA, Year: 2027, Month: 13, PaidAmount: 1, PaidUnixTime: 1},
		{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: -1, PaidUnixTime: 1},
		{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 1, PaidUnixTime: 0},
	} {
		if _, e := svc.MarkPaid(context.Background(), userA, req, now, brt); e == nil {
			t.Fatalf("invalid request accepted: %+v", req)
		}
	}
}

func TestMonthsBetween(t *testing.T) {
	cases := []struct {
		name                   string
		fromY, fromM, toY, toM int
		wantLen                int
		wantFirst, wantLast    [2]int
	}{
		{"one month", 2027, 1, 2027, 1, 1, [2]int{2027, 1}, [2]int{2027, 1}},
		{"across year", 2026, 11, 2027, 2, 4, [2]int{2026, 11}, [2]int{2027, 2}},
		{"max range", 2025, 1, 2027, 12, 36, [2]int{2025, 1}, [2]int{2027, 12}},
		{"too long", 2025, 1, 2028, 1, 0, [2]int{}, [2]int{}},
		{"reversed", 2027, 2, 2027, 1, 0, [2]int{}, [2]int{}},
		{"invalid month", 2027, 13, 2027, 12, 0, [2]int{}, [2]int{}},
	}

	for _, tc := range cases {
		got := MonthsBetween(tc.fromY, tc.fromM, tc.toY, tc.toM)
		if len(got) != tc.wantLen {
			t.Errorf("%s: len = %d, want %d", tc.name, len(got), tc.wantLen)
			continue
		}
		if tc.wantLen > 0 && (got[0] != tc.wantFirst || got[len(got)-1] != tc.wantLast) {
			t.Errorf("%s: first %v last %v", tc.name, got[0], got[len(got)-1])
		}
	}
}

func TestListStatementsRange(t *testing.T) {
	svc, _ := newService()
	if _, e := svc.SaveSettings(context.Background(), userA, cardA, 3, 10); e != nil {
		t.Fatal(e)
	}

	months := MonthsBetween(2026, 12, 2027, 2)
	now := date(2027, time.January, 2)

	cases := []struct {
		name      string
		uid       int64
		accountId int64
		wantLen   int
		wantErr   bool
	}{
		{"all cards", userA, 0, 3, false},
		{"one card", userA, cardA, 3, false},
		{"not a card", userA, 11, 0, true},
		{"other user's card", userA, cardB, 0, true},
		{"user without configured cards", userB, 0, 0, false},
	}

	for _, tc := range cases {
		got, e := svc.ListStatements(context.Background(), tc.uid, tc.accountId, months, now, brt)
		if (e != nil) != tc.wantErr {
			t.Fatalf("%s: err = %v", tc.name, e)
		}
		if len(got) != tc.wantLen {
			t.Fatalf("%s: len = %d, want %d", tc.name, len(got), tc.wantLen)
		}
	}

	got, _ := svc.ListStatements(context.Background(), userA, 0, months, now, brt)
	wantAmounts := []int64{1000, 2000 + 3000 - 500, 4000}
	for i, st := range got {
		if st.AccountId != cardA || st.Amount != wantAmounts[i] {
			t.Errorf("statement %d = account %d amount %d, want %d", i, st.AccountId, st.Amount, wantAmounts[i])
		}
	}
	if got[1].Status != StatusOpen {
		t.Errorf("January 2027 statement on 2027-01-02 should be open, got %s", got[1].Status)
	}
}

func (s *fakeStore) ListDeclared(_ context.Context, uid, accountId int64) ([]*Statement, error) {
	var out []*Statement
	for _, st := range s.statements {
		if st.Uid == uid && st.AccountId == accountId && st.DeclaredTotal > 0 {
			c := *st
			out = append(out, &c)
		}
	}
	return out, nil
}

func (s *fakeStore) SaveDeclared(_ context.Context, st *Statement) error {
	for _, e := range s.statements {
		if e.StatementId == st.StatementId && e.Uid == st.Uid {
			e.DeclaredTotal, e.DeclaredAmount, e.DeclaredTransactionId = st.DeclaredTotal, st.DeclaredAmount, st.DeclaredTransactionId
		}
	}
	return nil
}

func (f fakeLedger) OpeningBalance(_ context.Context, _, _ int64) (*models.Transaction, error) {
	return nil, nil
}
