package mcp

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

type baseServices struct{ MCPAvailableServices }

func (baseServices) GetTransactionService() *services.TransactionService {
	return services.Transactions
}

func (baseServices) GetTransactionCategoryService() *services.TransactionCategoryService {
	return services.TransactionCategories
}

func (baseServices) GetTransactionTagService() *services.TransactionTagService {
	return services.TransactionTags
}

func (baseServices) GetAccountService() *services.AccountService { return services.Accounts }

// newTransactionToolsDB points the base datastore at a temporary SQLite database. The
// datastore is a package global, so these tests never run in parallel.
func newTransactionToolsDB(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "conf", "ezbookkeeping.ini"))
	require.NoError(t, err)

	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = mcp-tools-test-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "mcp.db"), dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	require.NoError(t, os.WriteFile(confPath, []byte(ini), 0o600))

	config, err := settings.LoadConfiguration(confPath)
	require.NoError(t, err)
	settings.SetCurrentConfig(config)
	require.NoError(t, datastore.InitializeDataStore(config))
	require.NoError(t, uuid.InitializeUuidGenerator(config))
	require.NoError(t, duplicatechecker.InitializeDuplicateChecker(config))

	for _, table := range []any{
		new(models.User), new(models.Account), new(models.Transaction), new(models.TransactionCategory),
		new(models.TransactionTagGroup), new(models.TransactionTag), new(models.TransactionTagIndex),
		new(models.TransactionTemplate), new(models.TransactionPictureInfo),
	} {
		require.NoError(t, datastore.Container.UserDataStore.SyncStructs(table))
	}

	_, err = migrations.RunAll(context.Background())
	require.NoError(t, err)

	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
	})
}

type transactionToolsFixture struct {
	t             *testing.T
	user          *models.User
	now           time.Time
	checking      int64
	card          int64
	savings       int64
	arguments     string
	transferInput string
}

func newTransactionToolsFixture(t *testing.T) *transactionToolsFixture {
	t.Helper()
	newTransactionToolsDB(t)

	previousDrafts := transactionDrafts
	f := &transactionToolsFixture{t: t, now: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)}
	transactionDrafts = newTransactionDraftStore()
	transactionDrafts.now = func() time.Time { return f.now }
	t.Cleanup(func() { transactionDrafts = previousDrafts })

	c := core.NewNullContext()
	f.user = f.newUser("ficticio")
	location := time.FixedZone("BRT", -3*3600)

	for _, account := range []struct {
		name     string
		category models.AccountCategory
		id       *int64
	}{
		{"Conta", models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, &f.checking},
		{"Cartao", models.ACCOUNT_CATEGORY_CREDIT_CARD, &f.card},
		{"Reserva", models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, &f.savings},
	} {
		model := &models.Account{Uid: f.user.Uid, Name: account.name, Category: account.category, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Icon: 1, Color: "000000", Currency: "BRL"}
		require.NoError(t, services.Accounts.CreateAccounts(c, model, time.Date(2026, 1, 1, 12, 0, 0, 0, location).Unix(), nil, nil, location))
		*account.id = model.AccountId
	}

	for _, category := range []struct {
		name string
		kind models.TransactionCategoryType
	}{
		{"Mercado", models.CATEGORY_TYPE_EXPENSE},
		{"Entre contas", models.CATEGORY_TYPE_TRANSFER},
	} {
		parent := &models.TransactionCategory{Uid: f.user.Uid, Name: category.name, Type: category.kind, Icon: 1, Color: "000000"}
		child := &models.TransactionCategory{Uid: f.user.Uid, Name: category.name, Type: category.kind, Icon: 1, Color: "000000"}
		_, err := services.TransactionCategories.CreateCategories(c, f.user.Uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}})
		require.NoError(t, err)
	}

	require.NoError(t, services.TransactionTags.CreateTag(c, &models.TransactionTag{Uid: f.user.Uid, Name: "Casa"}))

	f.arguments = `{"type":"expense","time":"2026-12-19T10:00:00-03:00","category_name":"Mercado","account_name":"Conta","amount":"25.90","comment":"feira","tags":["Casa","Nada"]}`

	return f
}

func (f *transactionToolsFixture) newUser(name string) *models.User {
	f.t.Helper()

	user := &models.User{Username: name, Email: name + "@example.invalid", Nickname: name, Password: "fictitious-password-123", DefaultCurrency: "BRL", TransactionEditScope: models.TRANSACTION_EDIT_SCOPE_ALL}
	require.NoError(f.t, services.Users.CreateUser(core.NewNullContext(), user, false))

	return user
}

func (f *transactionToolsFixture) prepare(arguments string) (*MCPAddTransactionResponse, error) {
	structured, _, err := MCPAddTransactionToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{Arguments: []byte(arguments)}, f.user, nil, baseServices{})

	if err != nil {
		return nil, err
	}

	return structured.(*MCPAddTransactionResponse), nil
}

func (f *transactionToolsFixture) confirm(user *models.User, id string) (*MCPConfirmTransactionResponse, error) {
	arguments, err := json.Marshal(MCPConfirmTransactionRequest{ConfirmationId: id})
	require.NoError(f.t, err)
	structured, _, err := MCPConfirmTransactionToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{Arguments: arguments}, user, nil, baseServices{})

	if err != nil {
		return nil, err
	}

	return structured.(*MCPConfirmTransactionResponse), nil
}

func (f *transactionToolsFixture) count() int64 {
	f.t.Helper()
	count, err := datastore.Container.UserDataStore.Choose(f.user.Uid).NewSession(core.NewNullContext()).Where("uid=? AND deleted=?", f.user.Uid, false).Count(&models.Transaction{})
	require.NoError(f.t, err)

	return count
}

func TestAddTransactionPreparesWithoutSaving(t *testing.T) {
	f := newTransactionToolsFixture(t)

	preview, err := f.prepare(f.arguments)
	require.NoError(t, err)

	assert.Equal(t, int64(0), f.count())
	assert.False(t, preview.Saved)
	assert.Len(t, preview.ConfirmationId, 36)
	assert.Equal(t, "2026-12-19T10:00:00-03:00", preview.Time)
	assert.Equal(t, "R$ 25,90", preview.Amount)
	assert.Equal(t, "Conta", preview.AccountName)
	assert.Equal(t, "Mercado", preview.CategoryName)
	assert.Equal(t, "feira", preview.Comment)
	assert.Equal(t, []string{"Casa"}, preview.Tags)
	assert.Equal(t, []string{"Nada"}, preview.IgnoredTags)
	assert.Equal(t, "-R$ 25,90", preview.AccountBalance)
	assert.Empty(t, preview.PossibleDuplicates)
	assert.Equal(t, "2026-12-20T09:15:00-03:00", preview.ExpiresAt)

	again, err := f.prepare(f.arguments)
	require.NoError(t, err)
	assert.Equal(t, preview.ConfirmationId, again.ConfirmationId)
}

func TestConfirmTransactionSavesOnce(t *testing.T) {
	f := newTransactionToolsFixture(t)
	preview, err := f.prepare(f.arguments)
	require.NoError(t, err)

	saved, err := f.confirm(f.user, preview.ConfirmationId)
	require.NoError(t, err)
	assert.True(t, saved.Success)
	assert.False(t, saved.AlreadySaved)
	assert.Equal(t, "-R$ 25,90", saved.AccountBalance)
	assert.Equal(t, int64(1), f.count())

	// A second confirmation, also after a restart that lost the drafts, creates nothing.
	for _, restart := range []bool{false, true} {
		if restart {
			transactionDrafts = newTransactionDraftStore()
		}

		repeated, err := f.confirm(f.user, preview.ConfirmationId)
		require.NoError(t, err)
		assert.True(t, repeated.AlreadySaved)
		assert.Equal(t, "-R$ 25,90", repeated.AccountBalance)
		assert.Equal(t, int64(1), f.count())
	}

	events, err := audit.List(core.NewNullContext(), f.user.Uid, audit.ListRequest{EntityType: audit.EntityTransaction})
	require.NoError(t, err)
	require.Len(t, events.Items, 1)
	assert.Equal(t, audit.ActionCreate, events.Items[0].Action)
	assert.Contains(t, string(events.Items[0].Changes), `"source":"mcp"`)
	assert.Contains(t, string(events.Items[0].Changes), `"amount":2590`)
	assert.NotContains(t, string(events.Items[0].Changes), "feira")
}

func TestConfirmTransactionConcurrently(t *testing.T) {
	f := newTransactionToolsFixture(t)
	preview, err := f.prepare(f.arguments)
	require.NoError(t, err)

	const calls = 8
	var wait sync.WaitGroup
	var created, repeated int
	var mu sync.Mutex

	for range calls {
		wait.Go(func() {
			response, err := f.confirm(f.user, preview.ConfirmationId)
			mu.Lock()
			defer mu.Unlock()

			if assert.NoError(t, err) {
				if response.AlreadySaved {
					repeated++
				} else {
					created++
				}
			}
		})
	}

	wait.Wait()
	assert.Equal(t, 1, created)
	assert.Equal(t, calls-1, repeated)
	assert.Equal(t, int64(1), f.count())
}

func TestConfirmTransactionRefused(t *testing.T) {
	f := newTransactionToolsFixture(t)
	other := f.newUser("outro")

	testCases := []struct {
		name  string
		setup func(id string) (*models.User, string)
	}{
		{"expired", func(id string) (*models.User, string) {
			f.now = f.now.Add(transactionDraftTTL)
			return f.user, id
		}},
		{"other user", func(id string) (*models.User, string) { return other, id }},
		{"unknown id", func(string) (*models.User, string) { return f.user, "mcp-0000000000000000" }},
		{"malformed id", func(string) (*models.User, string) { return f.user, "x" }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			preview, err := f.prepare(f.arguments)
			require.NoError(t, err)

			user, id := tc.setup(preview.ConfirmationId)
			_, err = f.confirm(user, id)

			assert.Equal(t, errConfirmationNotFound, err)
			assert.Equal(t, int64(0), f.count())
		})
	}
}

func TestAddTransactionWarnsPossibleDuplicates(t *testing.T) {
	f := newTransactionToolsFixture(t)
	preview, err := f.prepare(f.arguments)
	require.NoError(t, err)
	_, err = f.confirm(f.user, preview.ConfirmationId)
	require.NoError(t, err)

	testCases := []struct {
		name       string
		time       string
		amount     string
		account    string
		duplicates int
	}{
		{"same day, start of it", "2026-12-19T00:00:00-03:00", "25.90", "Conta", 1},
		{"same day, end of it", "2026-12-19T23:59:59-03:00", "25.90", "Conta", 1},
		{"next day in the transaction time zone", "2026-12-20T00:00:00-03:00", "25.90", "Conta", 0},
		{"previous day", "2026-12-18T23:59:59-03:00", "25.90", "Conta", 0},
		{"other amount", "2026-12-19T10:00:00-03:00", "25.91", "Conta", 0},
		{"other account", "2026-12-19T10:00:00-03:00", "25.90", "Cartao", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			preview, err := f.prepare(fmt.Sprintf(`{"type":"expense","time":"%s","category_name":"Mercado","account_name":"%s","amount":"%s"}`, tc.time, tc.account, tc.amount))
			require.NoError(t, err)
			assert.Len(t, preview.PossibleDuplicates, tc.duplicates)

			if tc.duplicates > 0 {
				assert.Equal(t, &MCPDuplicateTransaction{Time: "2026-12-19T10:00:00-03:00", Amount: "R$ 25,90", CategoryName: "Mercado", Comment: "feira"}, preview.PossibleDuplicates[0])
			}
		})
	}
}

func TestTransferPreviewAndConfirm(t *testing.T) {
	f := newTransactionToolsFixture(t)
	transfer := func(from, to, destinationAmount string) string {
		return fmt.Sprintf(`{"type":"transfer","time":"2026-12-19T10:00:00-03:00","category_name":"Entre contas","account_name":"%s","amount":"100.00","destination_account_name":"%s","destination_amount":"%s"}`, from, to, destinationAmount)
	}

	_, err := f.prepare(transfer("Conta", "Conta", "100.00"))
	assert.Equal(t, errs.ErrTransactionSourceAndDestinationIdCannotBeEqual, err)
	_, err = f.prepare(transfer("Conta", "Reserva", "90.00"))
	assert.Equal(t, errs.ErrTransactionSourceAndDestinationAmountNotEqual, err)

	preview, err := f.prepare(transfer("Conta", "Reserva", "100.00"))
	require.NoError(t, err)
	assert.Equal(t, "-R$ 100,00", preview.AccountBalance)
	assert.Equal(t, "R$ 100,00", preview.DestinationAccountBalance)

	saved, err := f.confirm(f.user, preview.ConfirmationId)
	require.NoError(t, err)
	assert.Equal(t, "R$ 100,00", saved.DestinationAccountBalance)

	// The incoming side of that transfer is not a duplicate of an opposite transfer.
	back, err := f.prepare(transfer("Reserva", "Conta", "100.00"))
	require.NoError(t, err)
	assert.Empty(t, back.PossibleDuplicates)

	repeat, err := f.prepare(transfer("Conta", "Reserva", "100.00"))
	require.NoError(t, err)
	assert.Len(t, repeat.PossibleDuplicates, 1)
	assert.NotEqual(t, preview.ConfirmationId, repeat.ConfirmationId)
}

func TestTransactionDraftsAreBoundedPerUser(t *testing.T) {
	store := newTransactionDraftStore()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }

	otherId, _, err := store.put(2, &models.Transaction{Amount: 1}, nil)
	require.NoError(t, err)

	var ids []string

	for i := range maxTransactionDraftsOfUser + 1 {
		now = now.Add(time.Second)
		id, _, err := store.put(1, &models.Transaction{Amount: int64(i)}, nil)
		require.NoError(t, err)
		ids = append(ids, id)
	}

	_, oldest := store.get(1, ids[0])
	_, newest := store.get(1, ids[len(ids)-1])
	_, other := store.get(2, otherId)
	assert.False(t, oldest)
	assert.True(t, newest)
	assert.True(t, other)
	assert.Len(t, store.drafts, maxTransactionDraftsOfUser+1)
}

func TestTransactionToolsRegistration(t *testing.T) {
	initializeMCPContainerTest(t)

	annotations := make(map[string]*MCPToolAnnotations)

	for _, tool := range Container.GetMCPTools() {
		annotations[tool.Name] = tool.Annotations

		if tool.Name == "confirm_transaction" {
			assert.Equal(t, core.MCP_TOOL_TYPE_ADD_TRANSACTION, tool.ToolType)
		}
	}

	assert.Equal(t, &MCPToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}, annotations["add_transaction"])
	assert.Equal(t, &MCPToolAnnotations{IdempotentHint: true}, annotations["confirm_transaction"])
	assert.NotContains(t, annotations, "delete_transaction")

	_, err := Container.HandleTool(newFinanceTestContext(), &MCPCallToolRequest{Name: "delete_transaction"}, nil, nil, nil)
	assert.Equal(t, errs.ErrApiNotFound, err)
}

func TestConfirmTransactionRequiresUserInteraction(t *testing.T) {
	assert.Nil(t, InitializeMCPHandlers(nil))

	marked := make([]string, 0)

	for _, tool := range Container.GetMCPTools() {
		if tool.Meta["anthropic/requiresUserInteraction"] == true {
			marked = append(marked, tool.Name)
		}
	}

	assert.Equal(t, []string{"confirm_transaction"}, marked)
}
