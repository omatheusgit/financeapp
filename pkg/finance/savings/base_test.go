package savings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// startBase starts a real ezBookkeeping instance on a temporary SQLite database with the finance
// migrations applied (same setup as pkg/finance/referencecases), so the base adapters of this
// module are tested against the real transaction service.
func startBase(t *testing.T) core.Context {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = savings-tests-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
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
		new(models.TransactionTagIndex), new(models.TransactionPictureInfo)} {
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

	return core.NewNullContext()
}

func TestConfirmAgainstRealBase(t *testing.T) {
	c := startBase(t)

	user := &models.User{Username: "caixinha", Email: "caixinha@example.invalid", Nickname: "caixinha",
		Password: "fictitious-password-123", DefaultCurrency: "BRL", FirstDayOfWeek: core.WEEKDAY_MONDAY}
	if err := services.Users.CreateUser(c, user, false); err != nil {
		t.Fatal(err)
	}
	uid := user.Uid

	newAccount := func(name string, category models.AccountCategory, initial int64) *models.Account {
		a := &models.Account{Uid: uid, Name: name, Category: category, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
			Icon: 1, Color: "000000", Currency: "BRL", Balance: initial}
		if err := services.Accounts.CreateAccounts(c, a, at(2026, 1, 5).Unix(), nil, nil, brt); err != nil {
			t.Fatal(err)
		}
		return a
	}
	checkingAcc := newAccount("Corrente", models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, 500000)
	box := newAccount("Reserva", models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, 100000)

	newCategory := func(kind models.TransactionCategoryType, name string) int64 {
		parent := &models.TransactionCategory{Uid: uid, Name: name, Type: kind, Icon: 1, Color: "000000"}
		child := &models.TransactionCategory{Uid: uid, Name: name, Type: kind, Icon: 1, Color: "000000"}
		created, err := services.TransactionCategories.CreateCategories(c, uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}})
		if err != nil {
			t.Fatal(err)
		}
		for _, cat := range created {
			if cat.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
				return cat.CategoryId
			}
		}
		t.Fatal("no sub-category")
		return 0
	}
	yieldCategory := newCategory(models.CATEGORY_TYPE_INCOME, "Rendimentos")
	newCategory(models.CATEGORY_TYPE_TRANSFER, "Transferência")

	balance := func(accountId int64) int64 {
		a, err := services.Accounts.GetAccountByAccountId(c, uid, accountId)
		if err != nil {
			t.Fatal(err)
		}
		return a.Balance
	}

	s := Default
	now := time.Now().In(brt)

	if _, err := s.SaveBox(c, uid, BoxInput{AccountId: box.AccountId, YieldKind: YieldCdiPercent, YieldRateBp: 10000}, now); err != nil {
		t.Fatal(err)
	}

	// Yield: income in the "Rendimentos" category, not a deposit.
	sug, err := s.Check(c, uid, box.AccountId, 101000, now)
	if err != nil || sug.Kind != CheckYield || sug.Amount != 1000 {
		t.Fatalf("check: %+v %v", sug, err)
	}
	yield, err := s.Confirm(c, uid, ConfirmInput{AccountId: box.AccountId, TypedValue: 101000, RecordedBalance: 100000, Kind: CheckYield}, brt, now)
	if err != nil {
		t.Fatal(err)
	}
	created, err := services.Transactions.GetTransactionByTransactionId(c, uid, yield.TransactionId)
	if err != nil || created.Type != models.TRANSACTION_DB_TYPE_INCOME || created.CategoryId != yieldCategory || created.AccountId != box.AccountId {
		t.Fatalf("yield transaction: %+v %v", created, err)
	}

	// Deposit not recorded: transfer from checking; the stored id is the box side.
	dep, err := s.Confirm(c, uid, ConfirmInput{AccountId: box.AccountId, TypedValue: 151000, RecordedBalance: 101000, Kind: CheckDeposit, OtherAccountId: checkingAcc.AccountId}, brt, now)
	if err != nil {
		t.Fatal(err)
	}
	boxSide, err := services.Transactions.GetTransactionByTransactionId(c, uid, dep.TransactionId)
	if err != nil || boxSide.Type != models.TRANSACTION_DB_TYPE_TRANSFER_IN || boxSide.AccountId != box.AccountId {
		t.Fatalf("deposit box side: %+v %v", boxSide, err)
	}

	// Withdrawal to checking: takes the opening balance lot first.
	if _, err := s.Confirm(c, uid, ConfirmInput{AccountId: box.AccountId, TypedValue: 51000, RecordedBalance: 151000, Kind: CheckWithdrawal, OtherAccountId: checkingAcc.AccountId}, brt, now); err != nil {
		t.Fatal(err)
	}

	if got := balance(box.AccountId); got != 51000 {
		t.Fatalf("box balance %d", got)
	}
	if got := balance(checkingAcc.AccountId); got != 500000-50000+100000 {
		t.Fatalf("checking balance %d", got)
	}

	detail, err := s.GetBox(c, uid, box.AccountId, now)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Principal != 50000 || len(detail.Lots) != 1 || detail.Lots[0].Amount != 50000 || len(detail.Checks) != 3 {
		t.Fatalf("detail: principal=%d lots=%+v checks=%d", detail.Principal, detail.Lots, len(detail.Checks))
	}

	boxes, err := s.ListBoxes(c, uid, now)
	if err != nil || len(boxes) != 1 || boxes[0].Balance != 51000 || boxes[0].LastCheck == nil {
		t.Fatalf("list: %+v %v", boxes, err)
	}

	if _, err := s.DeleteBox(c, uid, box.AccountId, DeleteInput{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if boxes, _ := s.ListBoxes(c, uid, now); len(boxes) != 0 {
		t.Fatalf("box still listed after delete: %+v", boxes)
	}
	if got := balance(box.AccountId); got != 51000 {
		t.Fatalf("deleting the box changed the account: %d", got)
	}
}

// failingChecks stores boxes normally but fails to store checks, to test the rollback.
type failingChecks struct{ XormStore }

func (failingChecks) AddCheck(context.Context, *Check) error { return errors.New("disk full") }

func TestConfirmRollbackAgainstRealBase(t *testing.T) {
	c := startBase(t)

	user := &models.User{Username: "rollback", Email: "rollback@example.invalid", Nickname: "rollback",
		Password: "fictitious-password-123", DefaultCurrency: "BRL", FirstDayOfWeek: core.WEEKDAY_MONDAY}
	if err := services.Users.CreateUser(c, user, false); err != nil {
		t.Fatal(err)
	}
	uid := user.Uid

	newAccount := func(name string, category models.AccountCategory, initial int64) *models.Account {
		a := &models.Account{Uid: uid, Name: name, Category: category, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
			Icon: 1, Color: "000000", Currency: "BRL", Balance: initial}
		if err := services.Accounts.CreateAccounts(c, a, at(2026, 1, 5).Unix(), nil, nil, brt); err != nil {
			t.Fatal(err)
		}
		return a
	}
	checkingAcc := newAccount("Corrente", models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, 500000)
	box := newAccount("Reserva", models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, 100000)
	for _, kind := range []models.TransactionCategoryType{models.CATEGORY_TYPE_INCOME, models.CATEGORY_TYPE_TRANSFER} {
		parent := &models.TransactionCategory{Uid: uid, Name: "Rendimentos", Type: kind, Icon: 1, Color: "000000"}
		child := &models.TransactionCategory{Uid: uid, Name: "Rendimentos", Type: kind, Icon: 1, Color: "000000"}
		if _, err := services.TransactionCategories.CreateCategories(c, uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}}); err != nil {
			t.Fatal(err)
		}
	}

	balance := func(accountId int64) int64 {
		a, err := services.Accounts.GetAccountByAccountId(c, uid, accountId)
		if err != nil {
			t.Fatal(err)
		}
		return a.Balance
	}

	now := time.Now().In(brt)
	if _, err := Default.SaveBox(c, uid, BoxInput{AccountId: box.AccountId}, now); err != nil {
		t.Fatal(err)
	}

	s := &Service{Store: failingChecks{}, Accounts: BaseAccounts{}, Ledger: BaseLedger{}, Writer: BaseWriter{}}
	cases := []ConfirmInput{
		{AccountId: box.AccountId, TypedValue: 101000, RecordedBalance: 100000, Kind: CheckYield},
		{AccountId: box.AccountId, TypedValue: 150000, RecordedBalance: 100000, Kind: CheckDeposit, OtherAccountId: checkingAcc.AccountId},
		{AccountId: box.AccountId, TypedValue: 40000, RecordedBalance: 100000, Kind: CheckWithdrawal, OtherAccountId: checkingAcc.AccountId},
	}
	for _, in := range cases {
		if _, err := s.Confirm(c, uid, in, brt, now); err == nil {
			t.Fatalf("%s: confirm succeeded without storing the check", in.Kind)
		}
		if got := balance(box.AccountId); got != 100000 {
			t.Fatalf("%s: box balance %d after rollback", in.Kind, got)
		}
		if got := balance(checkingAcc.AccountId); got != 500000 {
			t.Fatalf("%s: checking balance %d after rollback", in.Kind, got)
		}
	}
}

// TestInitialBalanceAgainstRealBase runs createOpening through the real transaction service: a
// fresh account gets the balance modification and the box, an account with transactions is
// refused and no box is left behind.
func TestInitialBalanceAgainstRealBase(t *testing.T) {
	c := startBase(t)

	user := &models.User{Username: "saldo", Email: "saldo@example.invalid", Nickname: "saldo",
		Password: "fictitious-password-123", DefaultCurrency: "BRL", FirstDayOfWeek: core.WEEKDAY_MONDAY}
	if err := services.Users.CreateUser(c, user, false); err != nil {
		t.Fatal(err)
	}
	uid := user.Uid

	newAccount := func(name string, initial int64) *models.Account {
		a := &models.Account{Uid: uid, Name: name, Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
			Icon: 1, Color: "000000", Currency: "BRL", Balance: initial}
		if err := services.Accounts.CreateAccounts(c, a, at(2026, 1, 5).Unix(), nil, nil, brt); err != nil {
			t.Fatal(err)
		}
		return a
	}
	balance := func(accountId int64) int64 {
		a, err := services.Accounts.GetAccountByAccountId(c, uid, accountId)
		if err != nil {
			t.Fatal(err)
		}
		return a.Balance
	}

	s := Default
	now := time.Now().In(brt)

	fresh := newAccount("Nova", 0)
	view, err := s.SaveBox(c, uid, BoxInput{AccountId: fresh.AccountId, YieldKind: YieldNone, InitialBalance: 25000}, now)
	if err != nil {
		t.Fatal(err)
	}
	if view.Balance != 25000 || balance(fresh.AccountId) != 25000 {
		t.Fatalf("fresh account: view balance %d, account balance %d", view.Balance, balance(fresh.AccountId))
	}
	if box, err := s.Store.GetBox(c, uid, fresh.AccountId); err != nil || box == nil {
		t.Fatalf("box not saved: %v %v", box, err)
	}

	used := newAccount("Usada", 100000)
	_, err = s.SaveBox(c, uid, BoxInput{AccountId: used.AccountId, YieldKind: YieldNone, InitialBalance: 5000}, now)
	if !errors.Is(err, ErrOpeningNeedsEmpty) {
		t.Fatalf("account with transactions: expected refusal, got %v", err)
	}
	if box, err := s.Store.GetBox(c, uid, used.AccountId); err != nil || box != nil {
		t.Fatalf("box must not exist after refusal: %v %v", box, err)
	}
	if got := balance(used.AccountId); got != 100000 {
		t.Fatalf("balance changed to %d", got)
	}

	// Deleting the box can move its money, even right after the opening balance. It needs a
	// transfer category, which this user does not have yet.
	move := DeleteInput{ToAccountId: used.AccountId, Balance: 25000}
	later := time.Now().In(brt).Add(2 * time.Second)
	if _, err := s.DeleteBox(c, uid, fresh.AccountId, move, later); !errors.Is(err, ErrTransferCategoryMissing) {
		t.Fatalf("without transfer category: %v", err)
	}

	parent := &models.TransactionCategory{Uid: uid, Name: "Transferência", Type: models.CATEGORY_TYPE_TRANSFER, Icon: 1, Color: "000000"}
	child := &models.TransactionCategory{Uid: uid, Name: "Transferência", Type: models.CATEGORY_TYPE_TRANSFER, Icon: 1, Color: "000000"}
	if _, err := services.TransactionCategories.CreateCategories(c, uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}}); err != nil {
		t.Fatal(err)
	}
	moved, err := s.DeleteBox(c, uid, fresh.AccountId, move, later)
	if err != nil || moved != 25000 || balance(fresh.AccountId) != 0 || balance(used.AccountId) != 125000 {
		t.Fatalf("move: moved=%d err=%v from=%d to=%d", moved, err, balance(fresh.AccountId), balance(used.AccountId))
	}

	// A box with its own account: the money leaves the source and comes back on delete.
	made, _, err := s.CreateBox(c, uid, NewBoxInput{Name: "Viagem", Currency: "BRL", FromAccountId: used.AccountId, Amount: 40000}, "", later.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if made.ParentAccountId != used.AccountId || balance(made.AccountId) != 40000 || balance(used.AccountId) != 85000 {
		t.Fatalf("create box: %+v box=%d source=%d", made.Box, balance(made.AccountId), balance(used.AccountId))
	}
	created, err := s.Accounts.GetAccount(c, uid, made.AccountId)
	if err != nil || created.Category != models.ACCOUNT_CATEGORY_SAVINGS_BOX {
		t.Fatalf("category: %v %v", created, err)
	}
	back := DeleteInput{ToAccountId: used.AccountId, Balance: 40000}
	if _, err := s.DeleteBox(c, uid, made.AccountId, back, later.Add(4*time.Second)); err != nil {
		t.Fatal(err)
	}
	emptied, err := s.Accounts.GetAccount(c, uid, made.AccountId)
	if err != nil || !emptied.Hidden || emptied.Balance != 0 || balance(used.AccountId) != 125000 {
		t.Fatalf("after delete: %+v %v source=%d", emptied, err, balance(used.AccountId))
	}

	// A box put on a savings account joins the boxes; keeping the money there takes it back.
	kept := newAccount("CDB", 1000)
	if _, err := s.SaveBox(c, uid, BoxInput{AccountId: kept.AccountId, YieldKind: YieldNone}, now); err != nil {
		t.Fatal(err)
	}
	if a, _ := s.Accounts.GetAccount(c, uid, kept.AccountId); a.Category != models.ACCOUNT_CATEGORY_SAVINGS_BOX {
		t.Fatalf("not listed as a box: %d", a.Category)
	}
	if _, err := s.DeleteBox(c, uid, kept.AccountId, DeleteInput{}, later); err != nil {
		t.Fatal(err)
	}
	if a, _ := s.Accounts.GetAccount(c, uid, kept.AccountId); a.Category != models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT || a.Balance != 1000 {
		t.Fatalf("kept account: %+v", a)
	}
}
