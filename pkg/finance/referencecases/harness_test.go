package referencecases

import (
	"context"
	"database/sql"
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
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// brt is the owner's time zone (UTC-3, no daylight saving).
var brt = time.FixedZone("BRT", -3*3600)

const brtOffset int16 = -180

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, brt) }

// base is a real ezBookkeeping instance on a temporary SQLite database, with the finance
// migrations applied, exactly as `database update` leaves it. The base keeps its state in
// package globals, so tests in this package never run in parallel.
type base struct {
	t      *testing.T
	c      core.Context
	ctx    context.Context
	dir    string
	dbPath string
}

// baseTables is the list synced by cmd/database.go (updateAllDatabaseTablesStructure).
var baseTables = []any{
	new(models.User), new(models.TwoFactor), new(models.TwoFactorRecoveryCode), new(models.TokenRecord),
	new(models.Account), new(models.Transaction), new(models.TransactionCategory),
	new(models.TransactionTagGroup), new(models.TransactionTag), new(models.TransactionTagIndex),
	new(models.TransactionTemplate), new(models.TransactionPictureInfo), new(models.UserCustomIcon),
	new(models.ImportPreset), new(models.UserCustomExchangeRate), new(models.UserApplicationCloudSetting),
	new(models.UserExternalAuth),
}

// newBase starts an empty instance. Pass dbPath to reopen an existing database file (restore case).
func newBase(t *testing.T, dbPath string) *base {
	t.Helper()

	dir := t.TempDir()
	if dbPath == "" {
		dbPath = filepath.Join(dir, "ezbookkeeping.db")
	}

	// Start from the shipped config so every section has its defaults, then override.
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = reference-cases-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n", dir, dbPath, dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	if err := os.WriteFile(confPath, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := settings.LoadConfiguration(confPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	settings.SetCurrentConfig(config)

	if err := datastore.InitializeDataStore(config); err != nil {
		t.Fatalf("init datastore: %v", err)
	}
	if err := uuid.InitializeUuidGenerator(config); err != nil {
		t.Fatalf("init uuid: %v", err)
	}
	if err := duplicatechecker.InitializeDuplicateChecker(config); err != nil {
		t.Fatalf("init duplicate checker: %v", err)
	}

	for _, table := range baseTables {
		if err := datastore.Container.UserDataStore.SyncStructs(table); err != nil {
			t.Fatalf("sync %T: %v", table, err)
		}
	}

	ctx := context.Background()
	if _, err := migrations.RunAll(ctx); err != nil {
		t.Fatalf("finance migrations: %v", err)
	}

	b := &base{t: t, c: core.NewNullContext(), ctx: ctx, dir: dir, dbPath: dbPath}
	t.Cleanup(func() {
		services.ScheduledTransactionHookInstance = nil
		b.close()
	})

	return b
}

// close closes the database, as stopping the server does. Closing twice is harmless.
func (b *base) close() {
	if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
		sqlDB, _ := db.SqlDB()
		_ = sqlDB.Close()
	}
}

// user creates a user with BRL as default currency.
func (b *base) user(name string) *models.User {
	b.t.Helper()

	u := &models.User{
		Username:             name,
		Email:                name + "@example.invalid",
		Nickname:             name,
		Password:             "fictitious-password-123",
		DefaultCurrency:      "BRL",
		FirstDayOfWeek:       core.WEEKDAY_MONDAY,
		TransactionEditScope: models.TRANSACTION_EDIT_SCOPE_ALL,
	}
	if err := services.Users.CreateUser(b.c, u, false); err != nil {
		b.t.Fatalf("create user %s: %v", name, err)
	}

	return u
}

// account creates an account. Credit card accounts use the credit card category of the base.
func (b *base) account(uid int64, name string, card bool, initial int64) *models.Account {
	b.t.Helper()

	category := models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT
	if card {
		category = models.ACCOUNT_CATEGORY_CREDIT_CARD
	}

	a := &models.Account{
		Uid:      uid,
		Name:     name,
		Category: category,
		Type:     models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
		Icon:     1,
		Color:    "000000",
		Currency: "BRL",
		Balance:  initial,
	}
	if err := services.Accounts.CreateAccounts(b.c, a, day(2026, time.January, 1).Unix(), nil, nil, brt); err != nil {
		b.t.Fatalf("create account %s: %v", name, err)
	}

	return a
}

// category creates a primary category with one sub-category of the same name and returns the
// sub-category, which is what transactions point to.
func (b *base) category(uid int64, kind models.TransactionCategoryType, name string) *models.TransactionCategory {
	b.t.Helper()

	parent := &models.TransactionCategory{Uid: uid, Name: name, Type: kind, Icon: 1, Color: "000000"}
	child := &models.TransactionCategory{Uid: uid, Name: name, Type: kind, Icon: 1, Color: "000000"}
	created, err := services.TransactionCategories.CreateCategories(b.c, uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}})
	if err != nil {
		b.t.Fatalf("create category %s: %v", name, err)
	}

	for _, c := range created {
		if c.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
			return c
		}
	}

	b.t.Fatalf("category %s: no sub-category created", name)
	return nil
}

// expense records an expense at noon of the given day, through the same path as the app.
func (b *base) expense(uid, accountId, categoryId, amount int64, when time.Time, comment string) *models.Transaction {
	b.t.Helper()
	return b.create(&models.Transaction{
		Uid: uid, Type: models.TRANSACTION_DB_TYPE_EXPENSE, AccountId: accountId, CategoryId: categoryId,
		Amount: amount, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(when.Unix()),
		TimezoneUtcOffset: brtOffset, Comment: comment,
	})
}

// income records an income at noon of the given day.
func (b *base) income(uid, accountId, categoryId, amount int64, when time.Time, comment string) *models.Transaction {
	b.t.Helper()
	return b.create(&models.Transaction{
		Uid: uid, Type: models.TRANSACTION_DB_TYPE_INCOME, AccountId: accountId, CategoryId: categoryId,
		Amount: amount, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(when.Unix()),
		TimezoneUtcOffset: brtOffset, Comment: comment,
	})
}

func (b *base) create(tx *models.Transaction) *models.Transaction {
	b.t.Helper()
	if err := services.Transactions.CreateTransaction(b.c, tx, nil, nil); err != nil {
		b.t.Fatalf("create transaction %q: %v", tx.Comment, err)
	}
	return tx
}

// balance reads the stored balance of an account.
func (b *base) balance(uid, accountId int64) int64 {
	b.t.Helper()
	a, err := services.Accounts.GetAccountByAccountId(b.c, uid, accountId)
	if err != nil {
		b.t.Fatalf("get account %d: %v", accountId, err)
	}
	return a.Balance
}

// monthTotals returns the expense and income totals of a month, as the statistics page computes them.
func (b *base) monthTotals(uid int64, year int, month time.Month) (expense, income int64, byCategory map[int64]int64) {
	b.t.Helper()

	start := time.Date(year, month, 1, 0, 0, 0, 0, brt)
	end := start.AddDate(0, 1, 0)
	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(b.c, uid, start.Unix(), end.Unix()-1, nil, false, "", core.MATCH_MODE_DEFAULT, brt, false)
	if err != nil {
		b.t.Fatalf("month totals: %v", err)
	}

	byCategory = make(map[int64]int64)
	for _, t := range totals {
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_EXPENSE:
			expense += t.Amount.Int64()
			byCategory[t.CategoryId] += t.Amount.Int64()
		case models.TRANSACTION_DB_TYPE_INCOME:
			income += t.Amount.Int64()
		}
	}

	return expense, income, byCategory
}

// freePlace moves a deleted transaction out of its second.
func (b *base) freePlace(uid, transactionId int64) {
	b.t.Helper()
	sess := datastore.Container.UserDataStore.Choose(uid).NewSession(b.c)
	if _, err := sess.Where("transaction_id=?", transactionId).Cols("transaction_time").Update(&models.Transaction{TransactionTime: 1}); err != nil {
		b.t.Fatalf("free place of %d: %v", transactionId, err)
	}
}
