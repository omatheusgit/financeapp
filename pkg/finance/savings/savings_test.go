package savings

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

var brt = time.FixedZone("BRT", -3*3600)

func at(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, brt) }

const (
	alice    int64 = 1
	bob      int64 = 2
	boxId    int64 = 100
	checking int64 = 200
)

func tx(id int64, typ models.TransactionDbType, account int64, amount int64, when time.Time) *models.Transaction {
	t := &models.Transaction{
		TransactionId:   id,
		Uid:             alice,
		Type:            typ,
		AccountId:       account,
		Amount:          amount,
		TransactionTime: utils.GetMinTransactionTimeFromUnixTime(when.Unix()),
	}
	if typ == models.TRANSACTION_DB_TYPE_MODIFY_BALANCE {
		t.RelatedAccountAmount = amount
	}
	return t
}

func TestSuggest(t *testing.T) {
	cases := []struct {
		name                       string
		recorded, expected, typed  int64
		wantKind                   string
		wantAmount, wantFromExpect int64
		wantAllowed                []string
	}{
		{"more than recorded is yield or deposit", 100000, 100050, 100120, CheckYield, 120, 70, []string{CheckYield, CheckDeposit}},
		{"less than recorded is withdrawal", 100000, 100050, 90000, CheckWithdrawal, 10000, -10050, []string{CheckWithdrawal}},
		{"same value needs nothing", 100000, 100000, 100000, CheckNone, 0, 0, []string{CheckNone}},
		{"between recorded and expected is still yield", 100000, 100050, 100030, CheckYield, 30, -20, []string{CheckYield, CheckDeposit}},
		{"empty box typed zero", 0, 0, 0, CheckNone, 0, 0, []string{CheckNone}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := Suggest(tc.recorded, tc.expected, tc.typed)
			if s.Kind != tc.wantKind || s.Amount != tc.wantAmount || s.FromExpected != tc.wantFromExpect {
				t.Fatalf("got %+v", s)
			}
			if len(s.Allowed) != len(tc.wantAllowed) {
				t.Fatalf("allowed %v, want %v", s.Allowed, tc.wantAllowed)
			}
			for _, k := range tc.wantAllowed {
				if !s.Allows(k) {
					t.Fatalf("%s not allowed in %v", k, s.Allowed)
				}
			}
		})
	}
}

func TestMovementsClassifyAndSort(t *testing.T) {
	txs := []*models.Transaction{
		tx(5, models.TRANSACTION_DB_TYPE_TRANSFER_OUT, boxId, 30000, at(2027, 3, 1)),
		tx(1, models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, boxId, 100000, at(2027, 1, 1)),
		tx(2, models.TRANSACTION_DB_TYPE_TRANSFER_IN, boxId, 50000, at(2027, 2, 1)),
		tx(3, models.TRANSACTION_DB_TYPE_INCOME, boxId, 1234, at(2027, 2, 15)),
		tx(4, models.TRANSACTION_DB_TYPE_INCOME, boxId, 20000, at(2027, 2, 20)),
		tx(6, models.TRANSACTION_DB_TYPE_EXPENSE, boxId, 500, at(2027, 3, 2)),
		tx(7, models.TRANSACTION_DB_TYPE_TRANSFER_IN, checking, 999, at(2027, 3, 3)), // other account
	}
	deleted := tx(8, models.TRANSACTION_DB_TYPE_TRANSFER_IN, boxId, 777, at(2027, 3, 4))
	deleted.Deleted = true
	txs = append(txs, deleted)

	got := Movements(txs, boxId, map[int64]bool{3: true})
	want := []Movement{
		{1, at(2027, 1, 1).Unix(), MovementDeposit, 100000},
		{2, at(2027, 2, 1).Unix(), MovementDeposit, 50000},
		{3, at(2027, 2, 15).Unix(), MovementYield, 1234},
		{4, at(2027, 2, 20).Unix(), MovementDeposit, 20000},
		{5, at(2027, 3, 1).Unix(), MovementWithdrawal, -30000},
		{6, at(2027, 3, 2).Unix(), MovementWithdrawal, -500},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d movements: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("movement %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestBuildLotsFirstInFirstOut(t *testing.T) {
	d := func(id int64, amount int64) Movement {
		return Movement{TransactionId: id, Kind: MovementDeposit, Amount: amount, UnixTime: id}
	}
	w := func(id int64, amount int64) Movement {
		return Movement{TransactionId: id, Kind: MovementWithdrawal, Amount: -amount, UnixTime: id}
	}
	y := func(id int64, amount int64) Movement {
		return Movement{TransactionId: id, Kind: MovementYield, Amount: amount, UnixTime: id}
	}

	cases := []struct {
		name          string
		movements     []Movement
		wantRemaining []int64
		wantPrincipal int64
	}{
		{"deposits only", []Movement{d(1, 1000), d(2, 500)}, []int64{1000, 500}, 1500},
		{"withdrawal takes the oldest first", []Movement{d(1, 1000), d(2, 500), w(3, 1200)}, []int64{0, 300}, 300},
		{"withdrawal exactly empties a lot", []Movement{d(1, 1000), d(2, 500), w(3, 1000)}, []int64{0, 500}, 500},
		{"yield does not make a lot", []Movement{d(1, 1000), y(2, 50)}, []int64{1000}, 1000},
		{"withdrawal beyond principal came from yield", []Movement{d(1, 1000), y(2, 50), w(3, 1050)}, []int64{0}, 0},
		{"deposit after emptying", []Movement{d(1, 1000), w(2, 1000), d(3, 200)}, []int64{0, 200}, 200},
		{"two withdrawals", []Movement{d(1, 300), d(2, 300), d(3, 300), w(4, 100), w(5, 400)}, []int64{0, 100, 300}, 400},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lots, principal := BuildLots(tc.movements)
			if principal != tc.wantPrincipal || len(lots) != len(tc.wantRemaining) {
				t.Fatalf("principal=%d lots=%+v", principal, lots)
			}
			for i, r := range tc.wantRemaining {
				if lots[i].Remaining != r {
					t.Fatalf("lot %d remaining %d, want %d", i, lots[i].Remaining, r)
				}
			}
		})
	}
}

func TestBoxValidate(t *testing.T) {
	ok := Box{YieldKind: YieldCdiPercent, YieldRateBp: 10000, TaxKind: TaxIrRegressive, AssetClass: ClassReserve}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}

	bad := []Box{
		{YieldKind: "weird", TaxKind: TaxIrRegressive},
		{YieldKind: YieldNone, YieldRateBp: 100, TaxKind: TaxIrRegressive},
		{YieldKind: YieldCdiPercent, YieldRateBp: 0, TaxKind: TaxIrRegressive},
		{YieldKind: YieldFixedRate, YieldRateBp: MaxYieldRateBp + 1, TaxKind: TaxIrRegressive},
		{YieldKind: YieldNone, TaxKind: "iof"},
		{YieldKind: YieldNone, TaxKind: TaxLca, LiquidityDays: -1},
		{YieldKind: YieldNone, TaxKind: TaxLca, LiquidityDays: MaxLiquidityDays + 1},
	}
	for i, b := range bad {
		if err := b.Validate(); err == nil {
			t.Fatalf("case %d accepted: %+v", i, b)
		}
	}
}

func TestPickCategories(t *testing.T) {
	parentIncome := &models.TransactionCategory{CategoryId: 1, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: models.LevelOneTransactionCategoryParentId}
	hiddenParent := &models.TransactionCategory{CategoryId: 2, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Hidden: true}
	salary := &models.TransactionCategory{CategoryId: 10, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 1, Name: "Salário", Icon: 2000}
	byIcon := &models.TransactionCategory{CategoryId: 11, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 1, Name: "Juros", Icon: 970}
	underHidden := &models.TransactionCategory{CategoryId: 12, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 2, Name: "Rendimentos"}
	byName := &models.TransactionCategory{CategoryId: 13, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 1, Name: "Rendimentos"}

	if got := PickYieldCategory([]*models.TransactionCategory{parentIncome, hiddenParent, salary, byIcon, underHidden, byName}); got != 13 {
		t.Fatalf("by name: got %d", got)
	}
	if got := PickYieldCategory([]*models.TransactionCategory{parentIncome, hiddenParent, salary, byIcon, underHidden}); got != 11 {
		t.Fatalf("by icon: got %d", got)
	}
	if got := PickYieldCategory([]*models.TransactionCategory{parentIncome, salary}); got != 0 {
		t.Fatalf("none: got %d", got)
	}

	parentTransfer := &models.TransactionCategory{CategoryId: 20, Type: models.CATEGORY_TYPE_TRANSFER, ParentCategoryId: models.LevelOneTransactionCategoryParentId}
	transfer := &models.TransactionCategory{CategoryId: 21, Type: models.CATEGORY_TYPE_TRANSFER, ParentCategoryId: 20}
	if got := PickTransferCategory([]*models.TransactionCategory{parentTransfer, transfer}); got != 21 {
		t.Fatalf("transfer: got %d", got)
	}
	if got := PickTransferCategory(nil); got != 0 {
		t.Fatalf("no transfer: got %d", got)
	}
}

// fakes

func (m *memStore) AddBoxKeyed(ctx context.Context, box *Box, key string) (int64, bool, error) {
	if id, found := m.keys[key]; found && key != "" {
		return id, true, nil
	}
	if err := m.SaveBox(ctx, box); err != nil {
		return 0, false, err
	}
	if key != "" {
		m.keys[key] = box.AccountId
	}
	return box.AccountId, false, nil
}

func (m *memStore) ReplayedBox(_ context.Context, _ int64, key string) (int64, bool, error) {
	id, found := m.keys[key]
	return id, found, nil
}

const opened = int64(900)

func (f *fakeBank) CreateBoxAccount(_ context.Context, uid int64, name, currency string, _ time.Time) (int64, error) {
	f.accounts[opened] = &models.Account{AccountId: opened, Uid: uid, Name: name, Currency: currency, Category: models.ACCOUNT_CATEGORY_SAVINGS_BOX, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}
	return opened, nil
}

func (f *fakeBank) DeleteAccount(_ context.Context, _, id int64) error {
	delete(f.accounts, id)
	return nil
}

func (f *fakeBank) HideAccount(_ context.Context, _, id int64) error {
	f.accounts[id].Hidden = true
	return nil
}

func (f *fakeBank) SetCategory(_ context.Context, _, id int64, category models.AccountCategory) error {
	f.accounts[id].Category = category
	return nil
}

type memStore struct {
	boxes       map[int64]*Box
	checks      []*Check
	nextId      int64
	failAdd     bool
	failSaveBox bool
	keys        map[string]int64
}

func newMemStore() *memStore { return &memStore{boxes: map[int64]*Box{}, keys: map[string]int64{}} }

func (m *memStore) ListBoxes(_ context.Context, uid int64) ([]*Box, error) {
	var out []*Box
	for _, b := range m.boxes {
		if b.Uid == uid {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AccountId < out[j].AccountId })
	return out, nil
}

func (m *memStore) GetBox(_ context.Context, uid, accountId int64) (*Box, error) {
	b := m.boxes[accountId]
	if b == nil || b.Uid != uid {
		return nil, nil
	}
	return b, nil
}

func (m *memStore) SaveBox(_ context.Context, box *Box) error {
	if m.failSaveBox {
		return errors.New("save box failed")
	}

	copy := *box
	m.boxes[box.AccountId] = &copy
	return nil
}

func (m *memStore) DeleteBox(_ context.Context, uid, accountId int64) error {
	delete(m.boxes, accountId)
	kept := m.checks[:0]
	for _, c := range m.checks {
		if !(c.Uid == uid && c.AccountId == accountId) {
			kept = append(kept, c)
		}
	}
	m.checks = kept
	return nil
}

func (m *memStore) ListChecks(_ context.Context, uid, accountId int64, limit int) ([]*Check, error) {
	var out []*Check
	for i := len(m.checks) - 1; i >= 0 && len(out) < limit; i-- {
		c := m.checks[i]
		if c.Uid == uid && c.AccountId == accountId {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *memStore) YieldTransactionIds(_ context.Context, uid, accountId int64) (map[int64]bool, error) {
	ids := map[int64]bool{}
	for _, c := range m.checks {
		if c.Uid == uid && c.AccountId == accountId && c.Kind == CheckYield && c.TransactionId != 0 {
			ids[c.TransactionId] = true
		}
	}
	return ids, nil
}

func (m *memStore) AddCheck(_ context.Context, check *Check) error {
	if m.failAdd {
		return errors.New("disk full")
	}
	m.nextId++
	check.CheckId = m.nextId
	m.checks = append(m.checks, check)
	return nil
}

// fakeBank keeps accounts and transactions and applies created transactions to balances.
type fakeBank struct {
	accounts     map[int64]*models.Account
	transactions []*models.Transaction
	nextTx       int64
	yieldCat     int64
	deleted      []int64
	failCreate   bool
	created      []NewTransaction
}

func newFakeBank() *fakeBank {
	return &fakeBank{
		accounts: map[int64]*models.Account{
			boxId:    {AccountId: boxId, Uid: alice, Name: "Reserva", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
			checking: {AccountId: checking, Uid: alice, Name: "Corrente", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
			300:      {AccountId: 300, Uid: alice, Name: "Cartão", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
			400:      {AccountId: 400, Uid: alice, Name: "Dólar", Currency: "USD", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
			500:      {AccountId: 500, Uid: bob, Name: "Bob", Currency: "BRL", Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT},
		},
		nextTx:   1000,
		yieldCat: 77,
	}
}

func (f *fakeBank) GetAccount(_ context.Context, uid, accountId int64) (*models.Account, error) {
	a := f.accounts[accountId]
	if a == nil || a.Uid != uid {
		return nil, errs.ErrAccountNotFound
	}
	return a, nil
}

func (f *fakeBank) AccountTransactions(_ context.Context, uid, accountId int64) ([]*models.Transaction, error) {
	var out []*models.Transaction
	for _, t := range f.transactions {
		if t.Uid == uid && t.AccountId == accountId && !t.Deleted {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeBank) DefaultCategoryId(_ context.Context, _ int64, kind string) (int64, error) {
	if kind == CheckYield {
		return f.yieldCat, nil
	}
	return 88, nil
}

func (f *fakeBank) add(typ models.TransactionDbType, account, amount int64, unixTime int64) int64 {
	f.nextTx++
	t := &models.Transaction{TransactionId: f.nextTx, Uid: alice, Type: typ, AccountId: account, Amount: amount,
		TransactionTime: utils.GetMinTransactionTimeFromUnixTime(unixTime)}
	f.transactions = append(f.transactions, t)
	switch typ {
	case models.TRANSACTION_DB_TYPE_INCOME, models.TRANSACTION_DB_TYPE_TRANSFER_IN:
		f.accounts[account].Balance += amount
	default:
		f.accounts[account].Balance -= amount
	}
	return f.nextTx
}

func (f *fakeBank) deposit(amount int64, when time.Time) {
	f.add(models.TRANSACTION_DB_TYPE_TRANSFER_OUT, checking, amount, when.Unix())
	f.add(models.TRANSACTION_DB_TYPE_TRANSFER_IN, boxId, amount, when.Unix())
}

func (f *fakeBank) Create(_ context.Context, t NewTransaction) (int64, error) {
	if f.failCreate {
		return 0, errors.New("base is down")
	}
	f.created = append(f.created, t)
	switch t.Kind {
	case CheckOpening:
		// Like the base: Amount is the new balance, RelatedAccountAmount the change.
		acc := f.accounts[t.BoxAccountId]
		f.nextTx++
		f.transactions = append(f.transactions, &models.Transaction{TransactionId: f.nextTx, Uid: t.Uid, Type: models.TRANSACTION_DB_TYPE_MODIFY_BALANCE,
			AccountId: t.BoxAccountId, Amount: acc.Balance + t.Amount, RelatedAccountId: t.BoxAccountId, RelatedAccountAmount: t.Amount,
			TransactionTime: utils.GetMinTransactionTimeFromUnixTime(t.UnixTime)})
		acc.Balance += t.Amount
		return f.nextTx, nil
	case CheckYield:
		return f.add(models.TRANSACTION_DB_TYPE_INCOME, t.BoxAccountId, t.Amount, t.UnixTime), nil
	case CheckDeposit:
		f.add(models.TRANSACTION_DB_TYPE_TRANSFER_OUT, t.OtherAccountId, t.Amount, t.UnixTime)
		return f.add(models.TRANSACTION_DB_TYPE_TRANSFER_IN, t.BoxAccountId, t.Amount, t.UnixTime), nil
	case CheckWithdrawal:
		id := f.add(models.TRANSACTION_DB_TYPE_TRANSFER_OUT, t.BoxAccountId, t.Amount, t.UnixTime)
		f.add(models.TRANSACTION_DB_TYPE_TRANSFER_IN, t.OtherAccountId, t.Amount, t.UnixTime)
		return id, nil
	}
	return 0, errors.New("bad kind")
}

func (f *fakeBank) Delete(_ context.Context, _ int64, transactionId int64) error {
	f.deleted = append(f.deleted, transactionId)
	for _, t := range f.transactions {
		if t.TransactionId == transactionId {
			t.Deleted = true
			if t.Type == models.TRANSACTION_DB_TYPE_INCOME {
				f.accounts[t.AccountId].Balance -= t.Amount
			}
		}
	}
	return nil
}

type fixedEstimator int64

func (e fixedEstimator) Estimate(context.Context, *Box, []Movement, time.Time, time.Time) (Estimate, error) {
	return Estimate{Pending: int64(e)}, nil
}

func (e fixedEstimator) LotGains(_ context.Context, _ *Box, lots []Lot, _ time.Time) ([]int64, error) {
	gains := make([]int64, len(lots))
	for i := range gains {
		gains[i] = int64(e)
	}
	return gains, nil
}

func newService() (*Service, *memStore, *fakeBank) {
	store := newMemStore()
	bank := newFakeBank()
	return &Service{Store: store, Accounts: bank, Opener: bank, Ledger: bank, Writer: bank}, store, bank
}

func TestSaveBoxRules(t *testing.T) {
	s, _, _ := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	view, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, YieldKind: YieldCdiPercent, YieldRateBp: 10000}, now)
	if err != nil {
		t.Fatal(err)
	}
	if view.TaxKind != TaxIrRegressive || view.Name != "Reserva" {
		t.Fatalf("defaults: %+v", view)
	}

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: 300}, now); !errors.Is(err, ErrAccountNotAllowed) {
		t.Fatalf("credit card accepted: %v", err)
	}
	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: 500}, now); !errors.Is(err, errs.ErrAccountNotFound) {
		t.Fatalf("other user's account accepted: %v", err)
	}
	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, YieldKind: YieldCdiPercent}, now); err == nil {
		t.Fatal("cdi box without rate accepted")
	}
	if _, err := s.GetBox(ctx, bob, boxId, now); !errors.Is(err, ErrBoxNotFound) {
		t.Fatalf("bob sees alice's box: %v", err)
	}
	if _, err := s.DeleteBox(ctx, bob, boxId, DeleteInput{}, now); !errors.Is(err, ErrBoxNotFound) {
		t.Fatalf("bob deleted alice's box: %v", err)
	}
}

func TestCheckAndConfirmFlow(t *testing.T) {
	s, store, bank := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, YieldKind: YieldCdiPercent, YieldRateBp: 10000}, now); err != nil {
		t.Fatal(err)
	}
	bank.deposit(100000, at(2027, 1, 5))
	bank.deposit(50000, at(2027, 2, 5))

	s.Estimator = fixedEstimator(900)
	sug, err := s.Check(ctx, alice, boxId, 151000, now)
	if err != nil {
		t.Fatal(err)
	}
	if sug.RecordedBalance != 150000 || sug.ExpectedValue != 150900 || sug.Kind != CheckYield || sug.Amount != 1000 || sug.FromExpected != 100 {
		t.Fatalf("suggestion: %+v", sug)
	}

	// Balance changed since the check: refuse.
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 151000, RecordedBalance: 149999, Kind: CheckYield}, brt, now); !errors.Is(err, ErrBalanceChanged) {
		t.Fatalf("stale balance accepted: %v", err)
	}
	// Withdrawal does not fit a positive difference.
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 151000, RecordedBalance: 150000, Kind: CheckWithdrawal}, brt, now); !errors.Is(err, ErrCheckKindNotAllowed) {
		t.Fatalf("withdrawal accepted for more money: %v", err)
	}

	check, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 151000, RecordedBalance: 150000, Kind: CheckYield}, brt, now)
	if err != nil {
		t.Fatal(err)
	}
	if check.Amount != 1000 || check.TransactionId == 0 || check.ExpectedValue != 150900 || bank.accounts[boxId].Balance != 151000 {
		t.Fatalf("yield check: %+v balance=%d", check, bank.accounts[boxId].Balance)
	}

	detail, err := s.GetBox(ctx, alice, boxId, now)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Principal != 150000 || len(detail.Lots) != 2 || detail.Balance != 151000 || detail.LastCheck == nil || len(detail.Checks) != 1 {
		t.Fatalf("detail after yield: %+v", detail)
	}

	// The same value again: nothing to record but the check itself.
	none, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 151000, RecordedBalance: 151000, Kind: CheckNone}, brt, now)
	if err != nil || none.TransactionId != 0 || none.Amount != 0 {
		t.Fatalf("none check: %+v %v", none, err)
	}

	// Less money: withdrawal needs the destination account.
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 41000, RecordedBalance: 151000, Kind: CheckWithdrawal}, brt, now); !errors.Is(err, ErrCounterpartRequired) {
		t.Fatalf("withdrawal without destination: %v", err)
	}
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 41000, RecordedBalance: 151000, Kind: CheckWithdrawal, OtherAccountId: 400}, brt, now); !errors.Is(err, errs.ErrAccountCurrencyInvalid) {
		t.Fatalf("withdrawal to another currency: %v", err)
	}
	w, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 41000, RecordedBalance: 151000, Kind: CheckWithdrawal, OtherAccountId: checking}, brt, now)
	if err != nil || w.Amount != 110000 {
		t.Fatalf("withdrawal: %+v %v", w, err)
	}

	detail, _ = s.GetBox(ctx, alice, boxId, now)
	// 110000 out: the January lot (100000) empties, 10000 comes from February.
	if detail.Principal != 40000 || len(detail.Lots) != 1 || detail.Lots[0].Remaining != 40000 || detail.Balance != 41000 {
		t.Fatalf("detail after withdrawal: principal=%d lots=%+v balance=%d", detail.Principal, detail.Lots, detail.Balance)
	}

	// A deposit that was not recorded.
	dep, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 61000, RecordedBalance: 41000, Kind: CheckDeposit, OtherAccountId: checking}, brt, now)
	if err != nil || dep.Amount != 20000 {
		t.Fatalf("deposit: %+v %v", dep, err)
	}
	detail, _ = s.GetBox(ctx, alice, boxId, now)
	if detail.Principal != 60000 || len(detail.Lots) != 2 {
		t.Fatalf("detail after deposit: %+v", detail)
	}

	if len(store.checks) != 4 {
		t.Fatalf("checks stored: %d", len(store.checks))
	}
}

func TestConfirmRollsBackTransactionWhenCheckFails(t *testing.T) {
	s, store, bank := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId}, now); err != nil {
		t.Fatal(err)
	}
	bank.deposit(1000, at(2027, 1, 5))
	store.failAdd = true

	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 1100, RecordedBalance: 1000, Kind: CheckYield}, brt, now); err == nil {
		t.Fatal("confirm succeeded without storing the check")
	}
	if len(bank.deleted) != 1 || bank.accounts[boxId].Balance != 1000 {
		t.Fatalf("yield transaction not rolled back: deleted=%v balance=%d", bank.deleted, bank.accounts[boxId].Balance)
	}
}

func TestConfirmWithoutYieldCategory(t *testing.T) {
	s, _, bank := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId}, now); err != nil {
		t.Fatal(err)
	}
	bank.yieldCat = 0
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 100, RecordedBalance: 0, Kind: CheckYield}, brt, now); !errors.Is(err, ErrYieldCategoryMissing) {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Confirm(ctx, alice, ConfirmInput{AccountId: boxId, TypedValue: 100, RecordedBalance: 0, Kind: CheckYield, CategoryId: 5}, brt, now); err != nil {
		t.Fatalf("explicit category: %v", err)
	}
}

func TestCheckComment(t *testing.T) {
	if got := CheckComment(CheckYield, "Reserva"); got != "Rendimento da caixinha Reserva" {
		t.Fatal(got)
	}
	if got := CheckComment(CheckNone, "Reserva"); got != "" {
		t.Fatal(got)
	}
}

// TestStructsFitMigratedTables checks the xorm structs against the tables created by the migrations.
func TestStructsFitMigratedTables(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := migrations.Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	box := &Box{AccountId: boxId, Uid: alice, YieldKind: YieldCdiPercent, YieldRateBp: 10200, TaxKind: TaxLca, LiquidityDays: 90}
	if _, err := engine.Insert(box); err != nil {
		t.Fatalf("insert box: %v", err)
	}
	if _, err := engine.Insert(&Box{AccountId: boxId, Uid: alice, YieldKind: YieldNone, TaxKind: TaxExempt}); err == nil {
		t.Fatal("second box for the same account accepted")
	}

	got := &Box{}
	if found, err := engine.Where("uid=? AND account_id=?", alice, boxId).Get(got); err != nil || !found {
		t.Fatalf("get box: %v %v", found, err)
	}
	if got.YieldRateBp != 10200 || got.TaxKind != TaxLca || got.LiquidityDays != 90 {
		t.Fatalf("box read back wrong: %+v", got)
	}

	check := &Check{CheckId: 1, Uid: alice, AccountId: boxId, CheckedUnixTime: 10, TypedValue: 151000, RecordedBalance: 150000,
		ExpectedValue: 150900, Kind: CheckYield, Amount: 1000, TransactionId: 99}
	if _, err := engine.Insert(check); err != nil {
		t.Fatalf("insert check: %v", err)
	}
	var checks []*Check
	if err := engine.Cols("transaction_id").Where("uid=? AND account_id=? AND kind=?", alice, boxId, CheckYield).Find(&checks); err != nil || len(checks) != 1 || checks[0].TransactionId != 99 {
		t.Fatalf("read checks: %+v %v", checks, err)
	}
}

func TestSaveBoxWithInitialBalance(t *testing.T) {
	s, store, bank := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)
	when := at(2027, 1, 5).Unix()

	view, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, InitialBalance: 150000, InitialUnixTime: when}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(bank.created) != 1 || bank.created[0].Kind != CheckOpening || bank.created[0].Amount != 150000 ||
		bank.created[0].UnixTime != when || bank.created[0].Comment != "Saldo inicial da caixinha Reserva" {
		t.Fatalf("opening transactions: %+v", bank.created)
	}
	if view.Balance != 150000 || view.Principal != 150000 || view.OpenLots != 1 {
		t.Fatalf("view: %+v", view)
	}
	if store.boxes[boxId] == nil {
		t.Fatal("box not saved")
	}

	tx, _ := bank.AccountTransactions(ctx, alice, boxId)
	lots, principal := BuildLots(Movements(tx, boxId, nil))
	if len(lots) != 1 || lots[0].Amount != 150000 || lots[0].UnixTime != when || principal != 150000 {
		t.Fatalf("lots: %+v", lots)
	}

	// Editing never adds money again.
	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, InitialBalance: 1}, now); err == nil {
		t.Fatal("initial balance accepted when editing")
	}
	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, TaxKind: TaxExempt}, now); err != nil || len(bank.created) != 1 {
		t.Fatalf("edit: err=%v created=%d", err, len(bank.created))
	}
}

func TestSaveBoxWithoutInitialBalanceCreatesNothing(t *testing.T) {
	s, _, bank := newService()
	if _, err := s.SaveBox(context.Background(), alice, BoxInput{AccountId: boxId}, at(2027, 3, 10)); err != nil {
		t.Fatal(err)
	}
	if len(bank.created) != 0 || len(bank.transactions) != 0 {
		t.Fatalf("unexpected transactions: %+v", bank.created)
	}
}

func TestSaveBoxInitialBalanceRange(t *testing.T) {
	s, store, bank := newService()
	now := at(2027, 3, 10)
	for _, in := range []BoxInput{
		{AccountId: boxId, InitialBalance: -1},
		{AccountId: boxId, InitialBalance: MaxAmount + 1},
		{AccountId: boxId, InitialBalance: 100, InitialUnixTime: now.Unix() + 3600},
	} {
		if _, err := s.SaveBox(context.Background(), alice, in, now); err == nil {
			t.Fatalf("accepted %+v", in)
		}
	}
	if len(store.boxes) != 0 || len(bank.created) != 0 {
		t.Fatal("invalid input left data behind")
	}
}

func TestSaveBoxRollsBackWhenOpeningFails(t *testing.T) {
	s, store, bank := newService()
	bank.failCreate = true
	if _, err := s.SaveBox(context.Background(), alice, BoxInput{AccountId: boxId, InitialBalance: 5000}, at(2027, 3, 10)); err == nil {
		t.Fatal("save succeeded without the opening balance")
	}
	if store.boxes[boxId] != nil {
		t.Fatal("box row not rolled back")
	}
}

// initialBalance means "amount to add": an account that already has a balance keeps it and the
// box gets the typed value on top (the base then needs the account to have no transactions).
func TestSaveBoxInitialBalanceAddsToExistingBalance(t *testing.T) {
	s, _, bank := newService()
	bank.accounts[boxId].Balance = 1000
	view, err := s.SaveBox(context.Background(), alice, BoxInput{AccountId: boxId, InitialBalance: 500}, at(2027, 3, 10))
	if err != nil {
		t.Fatal(err)
	}
	if view.Balance != 1500 {
		t.Fatalf("balance: %d", view.Balance)
	}
}

func TestSaveBoxAssetClass(t *testing.T) {
	s, _, _ := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	view, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId}, now)
	if err != nil {
		t.Fatal(err)
	}
	if view.AssetClass != ClassReserve {
		t.Fatalf("default class %q", view.AssetClass)
	}

	view, err = s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, AssetClass: ClassFixedIncome}, now)
	if err != nil || view.AssetClass != ClassFixedIncome {
		t.Fatalf("class not changed: %+v %v", view, err)
	}

	// An edit that does not send a class keeps the one the box has.
	view, err = s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, LiquidityDays: 1}, now)
	if err != nil || view.AssetClass != ClassFixedIncome {
		t.Fatalf("class not kept: %+v %v", view, err)
	}

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId, AssetClass: "crypto"}, now); err == nil {
		t.Fatal("unknown class accepted")
	}
}

func TestSaveBoxDeletesOpeningWhenBoxSaveFails(t *testing.T) {
	s, store, bank := newService()
	store.failSaveBox = true
	if _, err := s.SaveBox(context.Background(), alice, BoxInput{AccountId: boxId, InitialBalance: 5000}, at(2027, 3, 10)); err == nil {
		t.Fatal("save succeeded without the box")
	}
	if len(bank.created) != 1 || len(bank.deleted) != 1 || bank.deleted[0] == 0 {
		t.Fatalf("opening transaction not removed: created=%v deleted=%v", bank.created, bank.deleted)
	}
}

func TestBoxValidateRedeemRule(t *testing.T) {
	base := Box{YieldKind: YieldNone, TaxKind: TaxIrRegressive, AssetClass: ClassReserve}
	for _, c := range []struct {
		rule  string
		grace int
		date  string
		ok    bool
	}{
		{RedeemDaily, 0, "", true},
		{RedeemGrace, 90, "", true},
		{RedeemGrace, 0, "", false},
		{RedeemMaturity, 0, "2028-01-31", true},
		{RedeemMaturity, 0, "31/01/2028", false},
		{"whenever", 0, "", false},
	} {
		box := base
		box.RedeemRule, box.GraceDays, box.MaturityDate = c.rule, c.grace, c.date
		if (box.Validate() == nil) != c.ok {
			t.Fatalf("rule %q grace %d date %q: %v", c.rule, c.grace, c.date, box.Validate())
		}
	}
}

func TestDeleteBoxKeepsOrMovesTheMoney(t *testing.T) {
	ctx := context.Background()
	now := at(2027, 3, 10).In(brt)

	setup := func() (*Service, *memStore, *fakeBank) {
		s, store, bank := newService()
		if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: boxId}, now); err != nil {
			t.Fatal(err)
		}
		bank.deposit(5000, at(2027, 1, 5))
		return s, store, bank
	}

	// Left on the account: nothing is recorded.
	s, store, bank := setup()
	if moved, err := s.DeleteBox(ctx, alice, boxId, DeleteInput{}, now); err != nil || moved != 0 {
		t.Fatalf("keep: moved=%d err=%v", moved, err)
	}
	if len(bank.created) != 0 || bank.accounts[boxId].Balance != 5000 || store.boxes[boxId] != nil {
		t.Fatalf("keep changed money: %+v", bank.created)
	}

	// Moved: one transfer of the whole balance, the total stays the same.
	s, store, bank = setup()
	before := bank.accounts[boxId].Balance + bank.accounts[checking].Balance
	moved, err := s.DeleteBox(ctx, alice, boxId, DeleteInput{ToAccountId: checking, Balance: 5000}, now)
	if err != nil || moved != 5000 || store.boxes[boxId] != nil {
		t.Fatalf("move: moved=%d err=%v", moved, err)
	}
	if bank.accounts[boxId].Balance != 0 || bank.accounts[boxId].Balance+bank.accounts[checking].Balance != before {
		t.Fatalf("balances after move: box=%d", bank.accounts[boxId].Balance)
	}
	if len(bank.created) != 1 || bank.created[0].Kind != CheckWithdrawal || bank.created[0].Comment != "Retirada da caixinha Reserva" {
		t.Fatalf("transfer: %+v", bank.created)
	}

	// Refused moves keep the box and the money.
	s, store, bank = setup()
	for _, c := range []struct {
		in   DeleteInput
		want error
	}{
		{DeleteInput{ToAccountId: checking, Balance: 4999}, ErrBalanceChanged},
		{DeleteInput{ToAccountId: boxId, Balance: 5000}, errs.ErrTransactionSourceAndDestinationIdCannotBeEqual},
		{DeleteInput{ToAccountId: 400, Balance: 5000}, errs.ErrAccountCurrencyInvalid},
		{DeleteInput{ToAccountId: 500, Balance: 5000}, errs.ErrAccountNotFound},
		{DeleteInput{ToAccountId: 300, Balance: 5000}, ErrAccountNotAllowed},
	} {
		if _, err := s.DeleteBox(ctx, alice, boxId, c.in, now); !errors.Is(err, c.want) {
			t.Fatalf("%+v: got %v want %v", c.in, err, c.want)
		}
	}
	voucher := *bank.accounts[checking]
	voucher.AccountId, voucher.Category = 700, models.ACCOUNT_CATEGORY_MEAL_VOUCHER
	bank.accounts[700] = &voucher
	if _, err := s.DeleteBox(ctx, alice, boxId, DeleteInput{ToAccountId: 700, Balance: 5000}, now); !errors.Is(err, ErrAccountNotAllowed) {
		t.Fatalf("voucher destination: %v", err)
	}
	if store.boxes[boxId] == nil || len(bank.created) != 0 {
		t.Fatal("refused move changed data")
	}
}

func TestInitialBalanceNeedsAccountWithoutTransactions(t *testing.T) {
	s, store, bank := newService()
	now := at(2027, 3, 10)
	// Money in and out again: balance zero, but the account has a history.
	bank.deposit(100, at(2027, 1, 5))
	bank.add(models.TRANSACTION_DB_TYPE_EXPENSE, boxId, 100, at(2027, 1, 6).Unix())

	_, err := s.SaveBox(context.Background(), alice, BoxInput{AccountId: boxId, InitialBalance: 500}, now)
	if !errors.Is(err, ErrOpeningNeedsEmpty) || store.boxes[boxId] != nil || len(bank.created) != 0 {
		t.Fatalf("got %v", err)
	}
}

func TestCreateBoxMovesTheMoneyIntoItsOwnAccount(t *testing.T) {
	ctx := context.Background()
	now := at(2027, 3, 10).In(brt)
	s, store, bank := newService()
	bank.add(models.TRANSACTION_DB_TYPE_INCOME, checking, 700000, at(2027, 1, 5).Unix())

	in := NewBoxInput{Name: "Reserva", Currency: "BRL", FromAccountId: checking, Amount: 500000}
	view, replayed, err := s.CreateBox(ctx, alice, in, "key-00000001", now)
	if err != nil || replayed {
		t.Fatalf("create: replayed=%v err=%v", replayed, err)
	}
	if view.ParentAccountId != checking || view.Balance != 500000 || bank.accounts[checking].Balance != 200000 {
		t.Fatalf("view=%+v checking=%d", view.Box, bank.accounts[checking].Balance)
	}
	if bank.accounts[opened].Category != models.ACCOUNT_CATEGORY_SAVINGS_BOX {
		t.Fatalf("category: %d", bank.accounts[opened].Category)
	}

	// The same request again creates nothing.
	if _, replayed, err := s.CreateBox(ctx, alice, in, "key-00000001", now); err != nil || !replayed || len(bank.created) != 1 {
		t.Fatalf("replay: replayed=%v err=%v created=%d", replayed, err, len(bank.created))
	}

	// Deleting gives everything back and hides the emptied account.
	moved, err := s.DeleteBox(ctx, alice, opened, DeleteInput{ToAccountId: checking, Balance: 500000}, now)
	if err != nil || moved != 500000 || bank.accounts[checking].Balance != 700000 || !bank.accounts[opened].Hidden || store.boxes[opened] != nil {
		t.Fatalf("delete: moved=%d err=%v checking=%d", moved, err, bank.accounts[checking].Balance)
	}
}

func TestCreateBoxRefusalsLeaveNothingBehind(t *testing.T) {
	ctx := context.Background()
	now := at(2027, 3, 10)

	for _, c := range []struct {
		name string
		in   NewBoxInput
		fail func(*fakeBank, *memStore)
	}{
		{"not enough money", NewBoxInput{Name: "R", Currency: "BRL", FromAccountId: checking, Amount: 1}, nil},
		{"credit card", NewBoxInput{Name: "R", Currency: "BRL", FromAccountId: 300}, nil},
		{"other currency", NewBoxInput{Name: "R", Currency: "BRL", FromAccountId: 400}, nil},
		{"no name", NewBoxInput{Currency: "BRL"}, nil},
		{"two sources", NewBoxInput{Name: "R", Currency: "BRL", FromAccountId: checking, BoxInput: BoxInput{InitialBalance: 5}}, nil},
		{"base down", NewBoxInput{Name: "R", Currency: "BRL", BoxInput: BoxInput{InitialBalance: 5}}, func(b *fakeBank, _ *memStore) { b.failCreate = true }},
		{"box not stored", NewBoxInput{Name: "R", Currency: "BRL", BoxInput: BoxInput{InitialBalance: 5}}, func(_ *fakeBank, m *memStore) { m.failSaveBox = true }},
	} {
		s, store, bank := newService()
		if c.fail != nil {
			c.fail(bank, store)
		}
		if _, _, err := s.CreateBox(ctx, alice, c.in, "", now); err == nil {
			t.Fatalf("%s: accepted", c.name)
		}
		if len(store.boxes) != 0 || bank.accounts[opened] != nil {
			t.Fatalf("%s: left data behind", c.name)
		}
	}
}

func TestOnlyMoneyPutAsideBecomesABox(t *testing.T) {
	s, store, bank := newService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	if _, err := s.SaveBox(ctx, alice, BoxInput{AccountId: checking}, now); !errors.Is(err, ErrAccountNotAllowed) || store.boxes[checking] != nil {
		t.Fatalf("checking account became a box: %v", err)
	}
	if _, _, err := s.CreateBox(ctx, alice, NewBoxInput{Name: "R", Currency: "BRL"}, "short", now); err == nil || bank.accounts[opened] != nil {
		t.Fatalf("invalid key: %v", err)
	}
}
