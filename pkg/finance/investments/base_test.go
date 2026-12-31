package investments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/userdata"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

var brt = time.FixedZone("brt", -3*3600)

type base struct {
	t        *testing.T
	c        core.Context
	uid      int64
	now      time.Time
	checking *models.Account
}

// startBase runs the real base services on a temporary SQLite database. The datastore is a package
// global, so tests that use it never run in parallel.
func startBase(t *testing.T) *base {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = investments-tests-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "ezbookkeeping.db"), dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	if err := os.WriteFile(confPath, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := settings.LoadConfiguration(confPath)
	if err != nil {
		t.Fatal(err)
	}
	settings.SetCurrentConfig(config)
	if err := datastore.InitializeDataStore(config); err != nil {
		t.Fatal(err)
	}
	if err := uuid.InitializeUuidGenerator(config); err != nil {
		t.Fatal(err)
	}
	if err := duplicatechecker.InitializeDuplicateChecker(config); err != nil {
		t.Fatal(err)
	}
	for _, table := range []any{new(models.User), new(models.Account), new(models.Transaction), new(models.TransactionCategory),
		new(models.TransactionTag), new(models.TransactionTagIndex), new(models.TransactionPictureInfo)} {
		if err := datastore.Container.UserDataStore.SyncStructs(table); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := migrations.RunAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
	})

	b := &base{t: t, c: core.NewNullContext(), now: time.Now().In(brt)}
	user := &models.User{Username: "investor", Email: "investor@example.invalid", Nickname: "investor",
		Password: "fictitious-password-123", DefaultCurrency: "BRL", FirstDayOfWeek: core.WEEKDAY_MONDAY}
	if err := services.Users.CreateUser(b.c, user, false); err != nil {
		t.Fatal(err)
	}
	b.uid = user.Uid

	b.checking = &models.Account{Uid: b.uid, Name: "Corrente", Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT,
		Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Icon: 1, Color: "000000", Currency: "BRL", Balance: 500000}
	if err := services.Accounts.CreateAccounts(b.c, b.checking, b.now.AddDate(-1, 0, 0).Unix(), nil, nil, brt); err != nil {
		t.Fatal(err)
	}

	parent := &models.TransactionCategory{Uid: b.uid, Name: "Transferir", Type: models.CATEGORY_TYPE_TRANSFER, Icon: 1, Color: "000000"}
	child := &models.TransactionCategory{Uid: b.uid, Name: "Outros", Type: models.CATEGORY_TYPE_TRANSFER, Icon: 1, Color: "000000"}
	if _, err := services.TransactionCategories.CreateCategories(b.c, b.uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}}); err != nil {
		t.Fatal(err)
	}

	return b
}

func (b *base) account(id int64) *models.Account {
	b.t.Helper()
	a, err := services.Accounts.GetAccountByAccountId(b.c, b.uid, id)
	if err != nil {
		b.t.Fatal(err)
	}
	return a
}

func (b *base) rows(id int64) int {
	b.t.Helper()
	transactions, err := savings.BaseLedger{}.AccountTransactions(b.c, b.uid, id)
	if err != nil {
		b.t.Fatal(err)
	}
	return len(transactions)
}

// noIncomeOrExpense checks the totals of the statistics pages over all time.
func (b *base) noIncomeOrExpense() {
	b.t.Helper()
	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(b.c, b.uid, 0, b.now.AddDate(0, 0, 1).Unix(), nil, false, "", core.MATCH_MODE_DEFAULT, brt, false)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, total := range totals {
		if total.Type == models.TRANSACTION_DB_TYPE_INCOME || total.Type == models.TRANSACTION_DB_TYPE_EXPENSE {
			b.t.Fatalf("an investment counted as income or expense: type %d amount %s", total.Type, total.Amount)
		}
	}
}

func (b *base) check(view *View, invested, value int64) {
	b.t.Helper()
	if view.Invested != invested || view.Value != value || view.Result != value-invested {
		b.t.Fatalf("invested %d value %d result %d, want %d %d %d", view.Invested, view.Value, view.Result, invested, value, value-invested)
	}
}

func (b *base) cdb(from, amount, current int64, key string) *View {
	b.t.Helper()
	in := NewInput{Details: Details{Type: TypeCdb, Institution: "Banco Exemplo", Indexer: IndexerCdiPercent, RateBp: 10000},
		Name: "CDB Exemplo", Currency: "BRL", Amount: amount, CurrentValue: current, FromAccountId: from}
	if amount > 0 {
		in.UnixTime = b.now.AddDate(0, -3, 0).Unix()
	}
	view, _, err := Default.Create(b.c, b.uid, in, key, b.now)
	if err != nil {
		b.t.Fatal(err)
	}
	return view
}

func (b *base) confirm(id, value, difference int64) {
	b.t.Helper()
	result, err := Default.ConfirmValue(b.c, b.uid, id, value, b.now)
	if err != nil {
		b.t.Fatal(err)
	}
	if result.Difference != difference || result.Holding.Value != value {
		b.t.Fatalf("confirm %d: difference %d value %d, want difference %d", value, result.Difference, result.Holding.Value, difference)
	}
}

func TestMoneyFromAnAccountAndYieldAreNeverIncomeOrExpense(t *testing.T) {
	b := startBase(t)

	view := b.cdb(b.checking.AccountId, 100000, 0, "create-key-1")
	id := view.AccountId
	b.check(view, 100000, 100000)
	if b.account(id).Category != models.ACCOUNT_CATEGORY_INVESTMENT || b.account(b.checking.AccountId).Balance != 400000 {
		t.Fatal("account or source balance is wrong")
	}
	if replay := b.cdb(b.checking.AccountId, 100000, 0, "create-key-1"); replay.AccountId != id || b.account(b.checking.AccountId).Balance != 400000 {
		t.Fatal("replay moved money again")
	}

	b.confirm(id, 103000, 3000)
	rows := b.rows(id)
	b.confirm(id, 103000, 0)
	b.confirm(id, 102000, -1000)
	b.confirm(id, 103500, 1500)
	// Later confirmations change the same balance modification.
	if b.rows(id) != rows || rows != 2 {
		t.Fatalf("rows = %d then %d, want 2", rows, b.rows(id))
	}
	b.noIncomeOrExpense()

	in := MoveInput{AccountId: id, OtherAccountId: b.checking.AccountId, Amount: 50000}
	for range 2 {
		view, _, err := Default.Deposit(b.c, b.uid, in, "deposit-key-1", b.now)
		if err != nil {
			t.Fatal(err)
		}
		b.check(view, 150000, 153500)
	}
	in.Amount = 120000
	view, _, err := Default.Redeem(b.c, b.uid, in, "redeem-key-1", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.check(view, 30000, 33500)
	in.Amount = 40000
	if _, _, err := Default.Redeem(b.c, b.uid, in, "redeem-key-2", b.now); !errors.Is(err, ErrRedeemTooMuch) {
		t.Fatalf("redeem too much: %v", err)
	}
	in.Amount = 10_000_000
	if _, _, err := Default.Deposit(b.c, b.uid, in, "deposit-key-2", b.now); !errors.Is(err, savings.ErrNotEnoughMoney) {
		t.Fatalf("deposit without money: %v", err)
	}
	if b.account(b.checking.AccountId).Balance != 470000 {
		t.Fatalf("checking = %d", b.account(b.checking.AccountId).Balance)
	}
	b.noIncomeOrExpense()

	list, err := Default.List(b.c, b.uid)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}

	// Deleting and moving the money keeps the history of the account.
	if _, err := Default.Delete(b.c, b.uid, id, DeleteInput{ToAccountId: b.checking.AccountId, Balance: 1}, b.now); !errors.Is(err, ErrBalanceChanged) {
		t.Fatalf("stale balance: %v", err)
	}
	before := b.rows(id)
	moved, err := Default.Delete(b.c, b.uid, id, DeleteInput{ToAccountId: b.checking.AccountId, Balance: 33500}, b.now)
	if err != nil || moved != 33500 {
		t.Fatalf("delete: %d %v", moved, err)
	}
	if a := b.account(id); !a.Hidden || a.Balance != 0 || b.rows(id) != before+1 {
		t.Fatalf("account after delete: hidden %v balance %d", a.Hidden, a.Balance)
	}
	b.noIncomeOrExpense()
}

func TestMoneyFromOutsideTheApp(t *testing.T) {
	b := startBase(t)

	typed := b.cdb(0, 100000, 104000, "")
	b.check(typed, 100000, 104000)
	today := b.cdb(0, 0, 80000, "")
	b.check(today, 80000, 80000)
	if !typed.InvestedKnown || today.InvestedKnown {
		t.Fatal("investedKnown is wrong")
	}

	id := today.AccountId
	view, _, err := Default.Deposit(b.c, b.uid, MoveInput{AccountId: id, Amount: 20000}, "deposit-key-3", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.check(view, 100000, 100000)
	view, _, err = Default.Redeem(b.c, b.uid, MoveInput{AccountId: id, Amount: 30000}, "redeem-key-3", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.check(view, 70000, 70000)
	b.noIncomeOrExpense()

	view, err = Default.Modify(b.c, b.uid, id, "Fundo Exemplo", Details{Type: TypeFund}, brt)
	if err != nil || view.Name != "Fundo Exemplo" || view.Type != TypeFund || view.RateBp != 0 {
		t.Fatalf("modify: %+v %v", view, err)
	}

	// A holding is not a savings box.
	_, err = savings.Default.SaveBox(b.c, b.uid, savings.BoxInput{AccountId: id}, b.now)
	if !errors.Is(err, savings.ErrAccountNotAllowed) {
		t.Fatalf("holding as box: %v", err)
	}

	if _, err := Default.Get(b.c, b.uid+1, id); !errors.Is(err, ErrHoldingNotFound) {
		t.Fatalf("other user: %v", err)
	}

	if err := userdata.Purge(b.c, b.uid); err != nil {
		t.Fatal(err)
	}
	if list, err := Default.List(b.c, b.uid); err != nil || len(list) != 0 {
		t.Fatalf("after purge: %v %v", list, err)
	}
}

// A retried request can arrive while the first one still runs.
func TestConcurrentRetriesMoveMoneyOnce(t *testing.T) {
	b := startBase(t)
	id := b.cdb(0, 100000, 0, "").AccountId

	moves := []struct {
		key  string
		move func(context.Context, int64, MoveInput, string, time.Time) (*View, bool, error)
		want int64
	}{
		{"deposit-key-race", Default.Deposit, 120000},
		{"redeem-key-race", Default.Redeem, 100000},
	}
	for _, m := range moves {
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, _, err := m.move(b.c, b.uid, MoveInput{AccountId: id, Amount: 20000}, m.key, b.now); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()

		view, err := Default.Get(b.c, b.uid, id)
		if err != nil {
			t.Fatal(err)
		}
		b.check(view, m.want, m.want)
	}
}

// slowStore and slowOpener widen the windows of Create, so that without the lock the requests
// below always overlap.
type slowStore struct {
	Store
	// adding is told when a creation has moved the money and not yet stored the key.
	adding chan struct{}
}

func (s slowStore) Add(ctx context.Context, holding *Holding, events []*Event, key string) (int64, bool, error) {
	select {
	case s.adding <- struct{}{}:
	default:
	}
	time.Sleep(100 * time.Millisecond)
	return s.Store.Add(ctx, holding, events, key)
}

type slowOpener struct{ AccountWriter }

func (o slowOpener) CreateAccount(ctx context.Context, uid int64, name, currency string, now time.Time) (int64, error) {
	time.Sleep(100 * time.Millisecond)
	return o.AccountWriter.CreateAccount(ctx, uid, name, currency, now)
}

func TestConcurrentCreates(t *testing.T) {
	b := startBase(t)
	adding := make(chan struct{}, 1)
	svc := &Service{Store: slowStore{Store: Default.Store, adding: adding}, Accounts: Default.Accounts, Opener: slowOpener{Default.Opener},
		Ledger: Default.Ledger, Writer: Default.Writer, Balances: Default.Balances}

	// Each creation takes all the money of the account.
	input := func() NewInput {
		return NewInput{Details: Details{Type: TypeCdb}, Name: "CDB Exemplo", Currency: "BRL",
			Amount: b.account(b.checking.AccountId).Balance, FromAccountId: b.checking.AccountId}
	}
	holdings := func() int {
		list, err := svc.List(b.c, b.uid)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}

	// A retry that arrives after the money left the account, before the key is stored, answers with
	// the first holding.
	in := input()
	first := make(chan error, 1)
	go func() {
		_, _, err := svc.Create(b.c, b.uid, in, "create-key-race", b.now)
		first <- err
	}()
	<-adding
	_, replayed, err := svc.Create(b.c, b.uid, in, "create-key-race", b.now)
	if err != nil || !replayed {
		t.Errorf("retry: replayed %v, %v", replayed, err)
	}
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if holdings() != 1 || b.account(b.checking.AccountId).Balance != 0 {
		t.Fatalf("after retry: %d holdings, checking %d", holdings(), b.account(b.checking.AccountId).Balance)
	}

	// Different requests cannot spend the same money twice.
	if _, err := Default.Balances.SetBalance(b.c, b.uid, b.checking.AccountId, 100000, b.now); err != nil {
		t.Fatal(err)
	}
	in = input()
	results := make([]error, 4)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, results[i] = svc.Create(b.c, b.uid, in, fmt.Sprintf("create-key-%d", i), b.now)
		}()
	}
	wg.Wait()

	created := 0
	for _, err := range results {
		if err == nil {
			created++
		} else if !errors.Is(err, savings.ErrNotEnoughMoney) {
			t.Errorf("create: %v", err)
		}
	}
	if created != 1 || holdings() != 2 || b.account(b.checking.AccountId).Balance != 0 {
		t.Fatalf("created %d, %d holdings, checking %d", created, holdings(), b.account(b.checking.AccountId).Balance)
	}
}
