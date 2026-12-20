package referencecases

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/mayswind/ezbookkeeping/pkg/api"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/validators"
)

type idemResponse struct {
	status int
	body   string
}

// postAs runs a handler as the given user, like the web server does after authentication.
func postAs(t *testing.T, uid int64, handler func(*core.WebContext) (any, *errs.Error), body any, headers map[string]string) idemResponse {
	t.Helper()

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	ginCtx.Request = httptest.NewRequest(http.MethodPost, "/api/v1/test.json", bytes.NewReader(raw))
	ginCtx.Request.Header.Set("Content-Type", "application/json")
	ginCtx.Request.Header.Set(core.ClientTimezoneOffsetHeaderName, "-180")
	for k, v := range headers {
		ginCtx.Request.Header.Set(k, v)
	}

	c := core.WrapWebContext(ginCtx, nil)
	c.SetTokenClaims(&core.UserTokenClaims{Uid: uid})

	result, apiErr := handler(c)
	if apiErr != nil {
		return idemResponse{status: apiErr.HttpStatusCode, body: apiErr.Message}
	}

	out, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	return idemResponse{status: http.StatusOK, body: string(out)}
}

type idemFixture struct {
	b        *base
	uid      int64
	req      map[string]any
	accounts int64
}

func newIdemFixture(t *testing.T) *idemFixture {
	t.Helper()

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("validTransactionAmount", validators.ValidTransactionAmount)
	}

	b := newBase(t, "")
	// the in-memory checker is disabled: only the durable key may deduplicate
	settings.Container.GetCurrentConfig().EnableDuplicateSubmissionsCheck = false

	u := b.user("idem")
	account := b.account(u.Uid, "Conta", false, 100000)
	category := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")

	return &idemFixture{b: b, uid: u.Uid, accounts: account.AccountId, req: map[string]any{
		"type": int(models.TRANSACTION_TYPE_EXPENSE), "categoryId": fmt.Sprint(category.CategoryId),
		"time": time.Now().Unix() - 60, "utcOffset": -180, "sourceAccountId": fmt.Sprint(account.AccountId),
		"sourceAmount": 2500, "comment": "idem",
	}}
}

func (f *idemFixture) add(t *testing.T, uid int64, key string, req map[string]any) idemResponse {
	t.Helper()
	headers := map[string]string{}
	if key != "" {
		headers[idempotency.Header] = key
	}
	return postAs(t, uid, api.Transactions.TransactionCreateHandler, req, headers)
}

func (f *idemFixture) count(t *testing.T, uid int64) int64 {
	t.Helper()
	n, err := datastore.Container.UserDataStore.Choose(uid).NewSession(f.b.c).Where("uid=? AND deleted=? AND type=?", uid, false, models.TRANSACTION_DB_TYPE_EXPENSE).Count(new(models.Transaction))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestIdempotencyKeyReplayCreatesOneTransaction(t *testing.T) {
	f := newIdemFixture(t)

	first := f.add(t, f.uid, "phone-key-0001", f.req)
	second := f.add(t, f.uid, "phone-key-0001", f.req)

	if first.status != http.StatusOK || second.status != http.StatusOK {
		t.Fatalf("statuses %d/%d, bodies %q / %q", first.status, second.status, first.body, second.body)
	}
	if first.body != second.body {
		t.Fatalf("replay answered differently:\nfirst  %s\nsecond %s", first.body, second.body)
	}
	if n := f.count(t, f.uid); n != 1 {
		t.Fatalf("%d transactions, want 1", n)
	}
	if got := f.b.balance(f.uid, f.accounts); got != 100000-2500 {
		t.Fatalf("balance %d, want %d (one expense)", got, 100000-2500)
	}

	other := f.add(t, f.uid, "phone-key-0002", f.req)
	if other.status != http.StatusOK || other.body == first.body || f.count(t, f.uid) != 2 {
		t.Fatalf("a different key must create a second transaction: %+v", other)
	}
}

func TestIdempotencyKeyFallsBackToClientSessionId(t *testing.T) {
	f := newIdemFixture(t)
	f.req["clientSessionId"] = "a1b2c3d4-e5f6-4711-8899-aabbccddeeff"

	first := f.add(t, f.uid, "", f.req)
	second := f.add(t, f.uid, "", f.req)

	if first.status != http.StatusOK || first.body != second.body || f.count(t, f.uid) != 1 {
		t.Fatalf("client session id must act as key: %+v %+v", first, second)
	}
}

func TestIdempotencyKeyConcurrentSubmitCreatesOneTransaction(t *testing.T) {
	f := newIdemFixture(t)

	const n = 6
	results := make([]idemResponse, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = f.add(t, f.uid, "phone-key-race1", f.req)
		}(i)
	}
	wg.Wait()

	// SQLite may refuse some writers of the burst with "table is locked" (a limit of the test database,
	// the client retries). Whatever happens, exactly one expense exists and every success is the same answer.
	for _, r := range results {
		if r.status == http.StatusOK && r.body != firstOk(results) {
			t.Fatalf("concurrent replies differ: %+v", results)
		}
	}

	retry := f.add(t, f.uid, "phone-key-race1", f.req)
	if retry.status != http.StatusOK || (firstOk(results) != "" && retry.body != firstOk(results)) {
		t.Fatalf("retry after the burst: %+v (burst %+v)", retry, results)
	}
	if got := f.count(t, f.uid); got != 1 {
		t.Fatalf("%d expenses after concurrent submit and retry, want 1 (results %+v)", got, results)
	}
	if got := f.b.balance(f.uid, f.accounts); got != 100000-2500 {
		t.Fatalf("balance %d, want one expense", got)
	}
}

func firstOk(results []idemResponse) string {
	for _, r := range results {
		if r.status == http.StatusOK {
			return r.body
		}
	}
	return ""
}

// A request that lost the race for the key is rolled back and answers with the stored resource.
func TestIdempotencyRememberLosingTheRaceRollsBack(t *testing.T) {
	f := newIdemFixture(t)
	c := f.b.c

	id, replayed, err := idempotency.Run(c, f.uid, "test_scope", "race-key-0001", func(sess datastore.DatabaseSession) (string, error) { return "first", nil })
	if err != nil || replayed || id != "first" {
		t.Fatalf("first run: %q %v %v", id, replayed, err)
	}

	created := false
	err = datastore.Container.UserDataStore.Choose(f.uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		created = true
		return idempotency.Remember(sess, f.uid, "test_scope", "race-key-0001", "second")
	})
	if !errors.Is(err, idempotency.ErrAlreadyStored) || !created {
		t.Fatalf("remember of an existing key returned %v", err)
	}

	stored, found, err := idempotency.Lookup(c, f.uid, "test_scope", "race-key-0001")
	if err != nil || !found || stored != "first" {
		t.Fatalf("stored %q %v %v, want the first resource", stored, found, err)
	}
}

func TestIdempotencyKeyIsPerUser(t *testing.T) {
	f := newIdemFixture(t)

	other := f.b.user("idem2")
	otherAccount := f.b.account(other.Uid, "Conta", false, 5000)
	otherCategory := f.b.category(other.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")
	otherReq := map[string]any{
		"type": int(models.TRANSACTION_TYPE_EXPENSE), "categoryId": fmt.Sprint(otherCategory.CategoryId),
		"time": time.Now().Unix() - 60, "utcOffset": -180, "sourceAccountId": fmt.Sprint(otherAccount.AccountId),
		"sourceAmount": 700,
	}

	a := f.add(t, f.uid, "shared-key-1234", f.req)
	b := f.add(t, other.Uid, "shared-key-1234", otherReq)

	if a.status != http.StatusOK || b.status != http.StatusOK || a.body == b.body {
		t.Fatalf("same key for different users must stay independent: %+v %+v", a, b)
	}
	if f.count(t, f.uid) != 1 || f.count(t, other.Uid) != 1 {
		t.Fatal("each user must have exactly one transaction")
	}
}

func TestIdempotencyKeyInvalidIsRejected(t *testing.T) {
	f := newIdemFixture(t)

	for _, key := range []string{"short", "has spaces in it", "ünïcode-key-1234", string(bytes.Repeat([]byte("a"), 65))} {
		if r := f.add(t, f.uid, key, f.req); r.status != http.StatusBadRequest {
			t.Fatalf("key %q answered %d (%s), want 400", key, r.status, r.body)
		}
	}
	if n := f.count(t, f.uid); n != 0 {
		t.Fatalf("%d transactions created by invalid keys, want 0", n)
	}
}

func TestIdempotencyKeyInstallmentPlan(t *testing.T) {
	f := newIdemFixture(t)
	categoryId, _ := strconv.ParseInt(f.req["categoryId"].(string), 10, 64)
	typed := installments.AddPlanRequest{
		Description: "Geladeira", TotalAmount: 360000, Count: 18, AlreadyPaid: 10,
		AccountId: f.accounts, CategoryId: categoryId,
		NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: -180,
	}

	headers := map[string]string{idempotency.Header: "plan-key-000001"}
	first := postAs(t, f.uid, installments.AddHandler, typed, headers)
	second := postAs(t, f.uid, installments.AddHandler, typed, headers)
	if first.status != http.StatusOK || first.body != second.body {
		t.Fatalf("plan replay: %+v / %+v", first, second)
	}

	plans, err := (installments.XormStore{}).ListActivePlans(f.b.ctx, f.uid)
	if err != nil || len(plans) != 1 {
		t.Fatalf("%d plans (err %v), want 1", len(plans), err)
	}

	if bad := postAs(t, f.uid, installments.AddHandler, typed, map[string]string{idempotency.Header: "x"}); bad.status != http.StatusBadRequest {
		t.Fatalf("invalid key answered %d", bad.status)
	}
}

func TestIdempotencyKeysPurgeAfterRetention(t *testing.T) {
	f := newIdemFixture(t)
	f.add(t, f.uid, "phone-key-purge", f.req)

	if err := idempotency.PurgeAll(f.b.c, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := idempotency.Lookup(f.b.c, f.uid, idempotency.ScopeTransaction, "phone-key-purge"); !found {
		t.Fatal("a fresh key must survive the purge")
	}

	if err := idempotency.PurgeAll(f.b.c, time.Now().Add(idempotency.Retention+time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := idempotency.Lookup(f.b.c, f.uid, idempotency.ScopeTransaction, "phone-key-purge"); found {
		t.Fatal("a key older than the retention must be purged")
	}
}

// A loser of the race can pass the first lookup and then fail validation because the winner already
// committed (opening balance exists). It must replay the winner instead of answering 400, and must
// keep the error when no key is stored or no key was sent.
func TestIdempotencyReplayAfterValidationErrorOfLoser(t *testing.T) {
	f := newIdemFixture(t)
	c := f.b.c

	account := f.b.account(f.uid, "Vazia", false, 0)
	newOpening := func() *models.Transaction {
		now := time.Now().Unix()
		return &models.Transaction{
			Uid: f.uid, Type: models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, AccountId: account.AccountId,
			Amount: 5000, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(now - 60), TimezoneUtcOffset: -180,
		}
	}

	const key = "loser-key-0001"
	winner := newOpening()
	err := services.Transactions.CreateTransactionWithHook(c, winner, nil, nil, func(sess datastore.DatabaseSession) error {
		return idempotency.Remember(sess, f.uid, idempotency.ScopeTransaction, key, utils.Int64ToString(winner.TransactionId))
	})
	if err != nil {
		t.Fatalf("winner: %v", err)
	}

	loser := newOpening()
	err = services.Transactions.CreateTransactionWithHook(c, loser, nil, nil, func(sess datastore.DatabaseSession) error {
		return idempotency.Remember(sess, f.uid, idempotency.ScopeTransaction, key, utils.Int64ToString(loser.TransactionId))
	})
	if !errors.Is(err, errs.ErrBalanceModificationTransactionCannotAddWhenNotEmpty) {
		t.Fatalf("loser error %v, want the balance modification validation error", err)
	}

	replayable := []error{errs.ErrTransactionPictureIdInvalid, errs.ErrBalanceModificationTransactionCannotAddWhenNotEmpty}

	id, found, lookupErr := idempotency.ReplayAfterError(c, f.uid, idempotency.ScopeTransaction, key, err, replayable...)
	if lookupErr != nil || !found || id != utils.Int64ToString(winner.TransactionId) {
		t.Fatalf("replay %q %v %v, want winner %d", id, found, lookupErr, winner.TransactionId)
	}

	if _, found, _ = idempotency.ReplayAfterError(c, f.uid, idempotency.ScopeTransaction, "other-key-0002", err, replayable...); found {
		t.Fatal("an unknown key must keep the original error")
	}
	if _, found, _ = idempotency.ReplayAfterError(c, f.uid, idempotency.ScopeTransaction, "", err, replayable...); found {
		t.Fatal("a request without key must keep the original error")
	}
	if _, found, _ = idempotency.ReplayAfterError(c, f.uid, idempotency.ScopeTransaction, key, errs.ErrAccountNotFound, replayable...); found {
		t.Fatal("an unrelated error must not be replayed")
	}
}
