package audit_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
	"github.com/mayswind/ezbookkeeping/pkg/validators"
)

const (
	alice int64 = 7
	bob   int64 = 8
)

// newAuditDB points the base datastore at a temporary SQLite database with the finance
// migrations applied. The datastore is a package global, so these tests never run in parallel.
func newAuditDB(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = audit-test-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "finance.db"), dir)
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
	if _, err := migrations.RunAll(context.Background()); err != nil {
		t.Fatalf("finance migrations: %v", err)
	}

	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
	})
}

// webContext builds a request context for uid with a request id, as the middleware leaves it.
func webContext(uid int64, method, target, body string) *core.WebContext {
	gin.SetMode(gin.TestMode)
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("notBlank", validators.NotBlank)
	}
	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	ginCtx.Request = httptest.NewRequest(method, target, strings.NewReader(body))
	ginCtx.Request.Header.Set("Content-Type", "application/json")
	ginCtx.Request.RemoteAddr = "203.0.113.9:4000"

	c := core.WrapWebContext(ginCtx, nil)
	c.SetContextId("req-" + fmt.Sprint(uid))
	c.SetTokenClaims(&core.UserTokenClaims{Uid: uid})

	return c
}

func list(t *testing.T, uid int64, query string) *audit.ListResponse {
	t.Helper()

	c := webContext(uid, http.MethodGet, "/api/v1/finance/audit/list.json?"+query, "")
	res, e := audit.ListHandler(c)
	if e != nil {
		t.Fatalf("list: %v", e)
	}

	return res.(*audit.ListResponse)
}

func TestGoalHandlersWriteAuditEvents(t *testing.T) {
	newAuditDB(t)

	addCtx := webContext(alice, http.MethodPost, "/add", `{"name":"Viagem","icon":"1","color":"ff6600","targetAmount":800000,"initialAmount":0,"targetUnixTime":0,"accountId":"0","status":"active","displayOrder":1}`)
	res, e := goals.AddHandler(addCtx)
	if e != nil {
		t.Fatalf("add goal: %v", e)
	}
	goal := res.(*goals.Goal)
	goalId := fmt.Sprint(goal.GoalId)

	modCtx := webContext(alice, http.MethodPost, "/modify", fmt.Sprintf(`{"id":"%s","name":"Viagem","icon":"1","color":"ff6600","targetAmount":900000,"initialAmount":0,"targetUnixTime":0,"accountId":"0","status":"active","displayOrder":1}`, goalId))
	if _, e := goals.ModifyHandler(modCtx); e != nil {
		t.Fatalf("modify goal: %v", e)
	}

	delCtx := webContext(alice, http.MethodPost, "/delete", fmt.Sprintf(`{"id":"%s"}`, goalId))
	if _, e := goals.DeleteHandler(delCtx); e != nil {
		t.Fatalf("delete goal: %v", e)
	}

	page := list(t, alice, "entity_type=goal&entity_id="+goalId)
	if page.TotalCount != 3 || len(page.Items) != 3 {
		t.Fatalf("want 3 events for the goal, got %+v", page)
	}

	// Newest first: delete, update, create.
	wantActions := []string{audit.ActionDelete, audit.ActionUpdate, audit.ActionCreate}
	for i, want := range wantActions {
		got := page.Items[i]
		if got.Action != want || got.EntityType != audit.EntityGoal || got.EntityId != goalId {
			t.Fatalf("event %d = %+v, want action %s", i, got.Event, want)
		}
		if got.RequestId != "req-7" || got.ClientIp != "203.0.113.9" || got.CreatedUnixTime == 0 {
			t.Fatalf("event %d lacks who/when/request: %+v", i, got.Event)
		}
	}

	var diff map[string][]any
	if err := json.Unmarshal(page.Items[1].Changes, &diff); err != nil {
		t.Fatalf("update changes: %v", err)
	}
	if len(diff) != 1 || diff["targetAmount"][0] != float64(800000) || diff["targetAmount"][1] != float64(900000) {
		t.Fatalf("update must hold only the changed field old->new, got %v", diff)
	}

	var snapshot map[string]any
	if err := json.Unmarshal(page.Items[2].Changes, &snapshot); err != nil || snapshot["name"] != "Viagem" {
		t.Fatalf("create snapshot = %s (%v)", page.Items[2].Changes, err)
	}
	if err := json.Unmarshal(page.Items[0].Changes, &snapshot); err != nil || snapshot["targetAmount"] != float64(900000) {
		t.Fatalf("delete snapshot = %s (%v)", page.Items[0].Changes, err)
	}

	// Another user sees none of it.
	if other := list(t, bob, ""); other.TotalCount != 0 || len(other.Items) != 0 {
		t.Fatalf("bob sees alice's events: %+v", other)
	}
	if other := list(t, bob, "entity_type=goal&entity_id="+goalId); other.TotalCount != 0 {
		t.Fatalf("bob sees alice's goal events by id: %+v", other)
	}
}

func TestRecordAndListPagination(t *testing.T) {
	newAuditDB(t)

	for i := 0; i < 5; i++ {
		audit.Record(webContext(alice, http.MethodPost, "/x", ""), alice, audit.EntityTransaction, fmt.Sprint(100+i), audit.ActionCreate, map[string]any{"amount": i})
	}
	audit.Record(webContext(bob, http.MethodPost, "/x", ""), bob, audit.EntityTransaction, "100", audit.ActionCreate, nil)

	first := list(t, alice, "count=2&page=1")
	second := list(t, alice, "count=2&page=2")
	if first.TotalCount != 5 || len(first.Items) != 2 || len(second.Items) != 2 {
		t.Fatalf("pagination: %+v %+v", first, second)
	}
	if first.Items[0].EntityId != "104" || second.Items[0].EntityId != "102" {
		t.Fatalf("not newest first: %s then %s", first.Items[0].EntityId, second.Items[0].EntityId)
	}

	if one := list(t, alice, "entity_type=transaction&entity_id=100"); one.TotalCount != 1 {
		t.Fatalf("alice must only see her own event for id 100: %+v", one)
	}
	if none := list(t, alice, "entity_type=account"); none.TotalCount != 0 {
		t.Fatalf("filter by entity_type: %+v", none)
	}
	if big := list(t, alice, "count=100000"); big.Count != audit.MaxPageSize {
		t.Fatalf("page size not capped: %d", big.Count)
	}
}

func TestRecordIgnoresInvalidInput(t *testing.T) {
	newAuditDB(t)

	c := webContext(alice, http.MethodPost, "/x", "")
	audit.Record(c, 0, audit.EntityGoal, "1", audit.ActionCreate, nil)
	audit.Record(c, alice, "", "1", audit.ActionCreate, nil)
	audit.Record(c, alice, audit.EntityGoal, "", audit.ActionCreate, nil)

	if got := list(t, alice, ""); got.TotalCount != 0 {
		t.Fatalf("invalid events were stored: %+v", got)
	}
}

func TestRecordCapsChanges(t *testing.T) {
	newAuditDB(t)

	audit.Record(webContext(alice, http.MethodPost, "/x", ""), alice, audit.EntityGoal, "1", audit.ActionCreate, map[string]any{"name": strings.Repeat("x", 10000)})

	got := list(t, alice, "")
	if len(got.Items) != 1 || string(got.Items[0].Changes) != `{"truncated":true}` {
		t.Fatalf("oversized changes must be replaced: %+v", got.Items)
	}
}

func TestDiff(t *testing.T) {
	old := map[string]any{"a": 1, "b": "x", "gone": true}
	next := map[string]any{"a": 1, "b": "y", "new": 2}

	got := audit.Diff(old, next)
	if len(got) != 3 || got["b"] != [2]any{"x", "y"} || got["gone"] != [2]any{true, nil} || got["new"] != [2]any{nil, 2} {
		t.Fatalf("diff = %v", got)
	}
	if audit.Diff(old, old) != nil {
		t.Fatal("equal maps must give a nil diff")
	}
}

type secrets struct {
	Name     string `json:"name"`
	Password string `json:"-"`
}

func TestSnapshotSkipsHiddenFields(t *testing.T) {
	got := audit.Snapshot(&secrets{Name: "n", Password: "p"})
	if len(got) != 1 || got["name"] != "n" {
		t.Fatalf("snapshot = %v", got)
	}
	if audit.Snapshot(nil) != nil || audit.Snapshot((*secrets)(nil)) != nil {
		t.Fatal("nil must give nil")
	}
}

// TestNoUpdateOrDeleteStatements keeps the trail append-only: the package must never build a
// statement that changes or removes an event. (The migration has no triggers: one SQL file must
// serve PostgreSQL and SQLite, whose trigger syntax differs, ADR-0003.)
func TestNoUpdateOrDeleteStatements(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)\.(Update|Delete|Truncate|Exec|Cols|Nullable|Incr|Decr)\(|\bUPDATE\s|\bDELETE\s|\bDROP\s`)

	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v", err)
	}

	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if forbidden.MatchString(line) {
				t.Errorf("%s:%d changes or removes rows: %s", f, i+1, line)
			}
		}
	}
}
