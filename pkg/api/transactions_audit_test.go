package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
	"github.com/mayswind/ezbookkeeping/pkg/validators"
)

// setupAuditAPIEnv builds a SQLite database with the finance migrations and returns a request factory.
func setupAuditAPIEnv(t *testing.T) (nullCtx core.Context, alice, bob int64, call func(uid int64, target, body string) *core.WebContext) {
	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "conf", "ezbookkeeping.ini"))
	assert.Nil(t, err)
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = audit-api-test-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "finance.db"), dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	assert.Nil(t, os.WriteFile(confPath, []byte(ini), 0o600))

	config, err := settings.LoadConfiguration(confPath)
	assert.Nil(t, err)
	oldConfig := settings.Container.GetCurrentConfig()
	settings.SetCurrentConfig(config)
	t.Cleanup(func() { settings.SetCurrentConfig(oldConfig) })

	oldStores := *datastore.Container
	assert.Nil(t, datastore.InitializeDataStore(config))
	assert.Nil(t, uuid.InitializeUuidGenerator(config))
	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
		*datastore.Container = oldStores
	})

	assert.Nil(t, datastore.Container.UserStore.SyncStructs(new(models.User)))
	assert.Nil(t, datastore.Container.UserDataStore.SyncStructs(
		new(models.Account), new(models.Transaction), new(models.TransactionCategory),
		new(models.TransactionTagGroup), new(models.TransactionTag), new(models.TransactionTagIndex), new(models.TransactionPictureInfo)))
	_, err = migrations.RunAll(context.Background())
	assert.Nil(t, err)

	alice, bob = 7, 8
	nullCtx = core.NewNullContext()
	for _, uid := range []int64{alice, bob} {
		_, err = datastore.Container.UserStore.Choose(uid).NewSession(nullCtx).Insert(&models.User{
			Uid: uid, Username: fmt.Sprintf("user%d", uid), Email: fmt.Sprintf("u%d@example.com", uid), Nickname: "n",
			Password: "x", Salt: "y", DefaultCurrency: "BRL", TransactionEditScope: models.TRANSACTION_EDIT_SCOPE_ALL,
		})
		assert.Nil(t, err)
	}
	_, err = datastore.Container.UserDataStore.Choose(alice).NewSession(nullCtx).Insert(
		&models.Account{AccountId: 11, Uid: alice, Category: models.ACCOUNT_CATEGORY_CASH, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Name: "Carteira", Currency: "BRL", Color: "000000"},
		&models.TransactionCategory{CategoryId: 21, Uid: alice, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 20, Name: "Mercado", Color: "000000"},
		&models.TransactionCategory{CategoryId: 20, Uid: alice, Type: models.CATEGORY_TYPE_EXPENSE, Name: "Casa", Color: "000000"},
		&models.TransactionCategory{CategoryId: 22, Uid: alice, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 20, Name: "Feira", Color: "000000"},
	)
	assert.Nil(t, err)

	gin.SetMode(gin.TestMode)
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("validTransactionAmount", validators.ValidTransactionAmount)
		_ = v.RegisterValidation("notBlank", validators.NotBlank)
		_ = v.RegisterValidation("validCurrency", validators.ValidCurrency)
		_ = v.RegisterValidation("validHexRGBColor", validators.ValidHexRGBColor)
	}

	call = func(uid int64, target, body string) *core.WebContext {
		ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ginCtx.Request = httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
		ginCtx.Request.Header.Set("Content-Type", "application/json")
		ginCtx.Request.Header.Set("X-Timezone-Offset", "-180")
		ginCtx.Request.RemoteAddr = "203.0.113.9:4000"
		c := core.WrapWebContext(ginCtx, nil)
		c.SetContextId("req-test")
		c.SetTokenClaims(&core.UserTokenClaims{Uid: uid})
		return c
	}

	return nullCtx, alice, bob, call
}

// TestTransactionHandlersWriteAuditEvents runs create, modify and delete of a transaction against a
// real SQLite database and reads the events back through the audit list.
func TestTransactionHandlersWriteAuditEvents(t *testing.T) {
	nullCtx, alice, bob, call := setupAuditAPIEnv(t)

	createBody := `{"type":3,"categoryId":"21","time":1798000000,"utcOffset":-180,"sourceAccountId":"11","sourceAmount":12345,"comment":"secret note"}`
	res, e := Transactions.TransactionCreateHandler(call(alice, "/create", createBody))
	if e != nil {
		t.Fatalf("create: %v", e)
	}
	txId := fmt.Sprint(res.(*models.TransactionInfoResponse).Id)

	modifyBody := fmt.Sprintf(`{"id":"%s","type":3,"categoryId":"21","time":1798000000,"utcOffset":-180,"sourceAccountId":"11","sourceAmount":20000,"comment":"secret note"}`, txId)
	if _, e = Transactions.TransactionModifyHandler(call(alice, "/modify", modifyBody)); e != nil {
		t.Fatalf("modify: %v", e)
	}

	if _, e = Transactions.TransactionDeleteHandler(call(alice, "/delete", fmt.Sprintf(`{"id":"%s"}`, txId))); e != nil {
		t.Fatalf("delete: %v", e)
	}

	page, err := audit.List(nullCtx, alice, audit.ListRequest{EntityType: audit.EntityTransaction, EntityId: txId})
	assert.Nil(t, err)
	if assert.Equal(t, int64(3), page.TotalCount) {
		assert.Equal(t, []string{"delete", "update", "create"}, []string{page.Items[0].Action, page.Items[1].Action, page.Items[2].Action})
		for _, item := range page.Items {
			assert.Equal(t, "req-test", item.RequestId)
			assert.Equal(t, "203.0.113.9", item.ClientIp)
			assert.NotContains(t, string(item.Changes), "secret note", "comments must stay out of the trail")
		}

		var diff map[string][]any
		assert.Nil(t, json.Unmarshal(page.Items[1].Changes, &diff))
		assert.Equal(t, map[string][]any{"amount": {float64(12345), float64(20000)}}, diff)

		var created map[string]any
		assert.Nil(t, json.Unmarshal(page.Items[2].Changes, &created))
		assert.Equal(t, float64(12345), created["amount"])
		assert.Equal(t, "11", created["accountId"])
	}

	other, err := audit.List(nullCtx, bob, audit.ListRequest{})
	assert.Nil(t, err)
	assert.Equal(t, int64(0), other.TotalCount, "another user must not see the events")
}

// TestAccountModifyAuditHasNoFalseDiff edits only the name of an account and checks that the update
// event holds the name alone, not a balance, type or parent reset to zero.
func TestAccountModifyAuditHasNoFalseDiff(t *testing.T) {
	nullCtx, alice, _, call := setupAuditAPIEnv(t)

	body := `{"id":"11","name":"Carteira nova","category":1,"icon":"1","iconType":0,"color":"000000","comment":"x","hidden":false}`
	_, e := Accounts.AccountModifyHandler(call(alice, "/modify", body))
	if e != nil {
		t.Fatalf("modify: %v", e)
	}

	page, err := audit.List(nullCtx, alice, audit.ListRequest{EntityType: audit.EntityAccount, EntityId: "11"})
	assert.Nil(t, err)
	if assert.Equal(t, int64(1), page.TotalCount) {
		var diff map[string][]any
		assert.Nil(t, json.Unmarshal(page.Items[0].Changes, &diff))
		assert.Equal(t, map[string][]any{"name": {"Carteira", "Carteira nova"}}, diff)
	}

	_, e = Accounts.AccountHideHandler(call(alice, "/hide", `{"id":"11","hidden":true}`))
	assert.Nil(t, e)
	page, err = audit.List(nullCtx, alice, audit.ListRequest{EntityType: audit.EntityAccount, EntityId: "11"})
	assert.Nil(t, err)
	assert.Equal(t, int64(2), page.TotalCount, "hiding an account must be audited")

	var hideDiff map[string][2]any
	assert.Nil(t, json.Unmarshal(page.Items[0].Changes, &hideDiff))
	assert.Equal(t, map[string][2]any{"hidden": {false, true}}, hideDiff)

	// hiding an already hidden account changes nothing and writes no event
	_, e = Accounts.AccountHideHandler(call(alice, "/hide", `{"id":"11","hidden":true}`))
	assert.Nil(t, e)
	page, err = audit.List(nullCtx, alice, audit.ListRequest{EntityType: audit.EntityAccount, EntityId: "11"})
	assert.Nil(t, err)
	assert.Equal(t, int64(2), page.TotalCount, "a hide that changes nothing must not be audited")
}

// TestTransactionBatchCategoryWritesSummaryEvent checks one summary event per bulk call.
func TestTransactionBatchCategoryWritesSummaryEvent(t *testing.T) {
	nullCtx, alice, _, call := setupAuditAPIEnv(t)

	ids := make([]string, 0, 2)
	for i := 0; i < 2; i++ {
		res, e := Transactions.TransactionCreateHandler(call(alice, "/create", `{"type":3,"categoryId":"21","time":1798000000,"utcOffset":-180,"sourceAccountId":"11","sourceAmount":100}`))
		if e != nil {
			t.Fatalf("create: %v", e)
		}
		ids = append(ids, fmt.Sprint(res.(*models.TransactionInfoResponse).Id))
	}

	_, e := Transactions.TransactionBatchUpdateCategoriesHandler(call(alice, "/batch", fmt.Sprintf(`{"transactionIds":["%s","%s"],"categoryId":"22"}`, ids[0], ids[1])))
	if e != nil {
		t.Fatalf("batch: %v", e)
	}

	page, err := audit.List(nullCtx, alice, audit.ListRequest{EntityType: audit.EntityTransactionBatch})
	assert.Nil(t, err)
	if assert.Equal(t, int64(1), page.TotalCount) {
		var changes map[string]any
		assert.Nil(t, json.Unmarshal(page.Items[0].Changes, &changes))
		assert.Equal(t, "updateCategory", changes["operation"])
		assert.Equal(t, float64(2), changes["count"])
		assert.Equal(t, "22", changes["categoryId"])
	}
}
