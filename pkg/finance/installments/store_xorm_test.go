package installments

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// newXormStoreDB points the base datastore at a temporary SQLite database with the finance
// migrations applied, as `database update` leaves it. The datastore is a package global,
// so tests that use it never run in parallel.
func newXormStoreDB(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = installments-store-test-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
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

func storeFridgePlan(uid int64) *Plan {
	return &Plan{
		Uid: uid, Description: "Geladeira", TotalAmount: 359900, Count: 18, AlreadyPaid: 10,
		AccountId: 2, CategoryId: 3, NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: -180,
	}
}

// TestXormStore runs the store against the migrated tables: plans, claims, the unique key
// on (plan_id, number), linking and releasing.
func TestXormStore(t *testing.T) {
	newXormStoreDB(t)
	ctx := context.Background()
	store := XormStore{}

	fridge := storeFridgePlan(7)
	fridge.GoalId = 555
	if err := store.AddPlan(ctx, fridge); err != nil {
		t.Fatalf("add plan: %v", err)
	}
	if fridge.PlanId <= 0 || fridge.CreatedUnixTime == 0 {
		t.Fatalf("plan id or created time not set: %+v", fridge)
	}

	other := storeFridgePlan(8)
	other.Description = "Notebook"
	if err := store.AddPlan(ctx, other); err != nil {
		t.Fatalf("add plan of user 8: %v", err)
	}

	removed := storeFridgePlan(7)
	removed.Description = "Cancelada"
	if err := store.AddPlan(ctx, removed); err != nil {
		t.Fatal(err)
	}
	if _, err := datastore.Container.UserDataStore.Choose(7).NewSession(core.NewNullContext()).
		ID(removed.PlanId).Cols("deleted").Update(&Plan{Deleted: true}); err != nil {
		t.Fatal(err)
	}

	t.Run("ListActivePlans scopes by user and skips deleted plans", func(t *testing.T) {
		plans, err := store.ListActivePlans(ctx, 7)
		if err != nil {
			t.Fatal(err)
		}
		if len(plans) != 1 || plans[0].PlanId != fridge.PlanId || plans[0].Description != "Geladeira" {
			t.Fatalf("user 7 plans = %+v, want only the fridge", plans)
		}
		if plans[0].GoalId != 555 {
			t.Fatalf("goal id read back = %d, want 555", plans[0].GoalId)
		}
		if plans[0].TimezoneUtcOffset != -180 || plans[0].AlreadyPaid != 10 {
			t.Fatalf("plan read back wrong: %+v", plans[0])
		}

		all, err := store.ListActivePlans(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(all) != 2 {
			t.Fatalf("all plans = %d, want 2", len(all))
		}
	})

	now := time.Now().Unix()
	entry := func(number int, created int64) *Entry {
		return &Entry{Uid: 7, PlanId: fridge.PlanId, Number: number, Amount: 19994, DueUnixTime: 1, CreatedUnixTime: created}
	}

	t.Run("ClaimEntry claims an installment once", func(t *testing.T) {
		first := entry(11, now)
		ok, err := store.ClaimEntry(ctx, first)
		if err != nil || !ok {
			t.Fatalf("first claim: ok=%v err=%v", ok, err)
		}
		if first.EntryId <= 0 {
			t.Fatal("entry id not set")
		}

		ok, err = store.ClaimEntry(ctx, entry(11, now))
		if err != nil || ok {
			t.Fatalf("second claim: ok=%v err=%v, want false, nil", ok, err)
		}

		// A claim not linked yet is not a created installment.
		numbers, err := store.CreatedNumbers(ctx, fridge)
		if err != nil {
			t.Fatal(err)
		}
		if len(numbers) != 0 {
			t.Fatalf("created numbers = %v, want none before linking", numbers)
		}

		if err := store.LinkTransaction(ctx, first, 5001); err != nil {
			t.Fatal(err)
		}
		numbers, err = store.CreatedNumbers(ctx, fridge)
		if err != nil {
			t.Fatal(err)
		}
		if len(numbers) != 1 || numbers[0] != 11 {
			t.Fatalf("created numbers = %v, want [11]", numbers)
		}

		// A linked claim is never taken over, however old the new run thinks it is.
		ok, err = store.ClaimEntry(ctx, entry(11, now+2*staleClaimAfterSeconds))
		if err != nil || ok {
			t.Fatalf("claim over linked entry: ok=%v err=%v, want false, nil", ok, err)
		}
	})

	t.Run("unique key rejects a duplicate insert", func(t *testing.T) {
		duplicate := entry(11, now)
		duplicate.EntryId = 999
		if _, err := datastore.Container.UserDataStore.Choose(7).NewSession(core.NewNullContext()).Insert(duplicate); err == nil {
			t.Fatal("database accepted installment 11 twice")
		}
	})

	t.Run("ReleaseEntry frees the installment for the next run", func(t *testing.T) {
		claim := entry(12, now)
		if ok, err := store.ClaimEntry(ctx, claim); err != nil || !ok {
			t.Fatalf("claim 12: ok=%v err=%v", ok, err)
		}
		if err := store.ReleaseEntry(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if ok, err := store.ClaimEntry(ctx, entry(12, now)); err != nil || !ok {
			t.Fatalf("claim 12 after release: ok=%v err=%v", ok, err)
		}
	})

	t.Run("stale unlinked claim is taken over, a recent one is not", func(t *testing.T) {
		if ok, err := store.ClaimEntry(ctx, entry(13, now)); err != nil || !ok {
			t.Fatalf("claim 13: ok=%v err=%v", ok, err)
		}
		if ok, err := store.ClaimEntry(ctx, entry(13, now+60)); err != nil || ok {
			t.Fatalf("recent claim taken over: ok=%v err=%v", ok, err)
		}
		if ok, err := store.ClaimEntry(ctx, entry(13, now+staleClaimAfterSeconds+1)); err != nil || !ok {
			t.Fatalf("stale claim not taken over: ok=%v err=%v", ok, err)
		}

		var entries []*Entry
		if err := datastore.Container.UserDataStore.Choose(7).NewSession(core.NewNullContext()).
			Where("plan_id=? AND number=?", fridge.PlanId, 13).Find(&entries); err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 {
			t.Fatalf("rows for installment 13 = %d, want 1", len(entries))
		}
	})

	t.Run("generator on the real store is idempotent", func(t *testing.T) {
		// A plan of its own, so the claims above do not change what is due.
		plan := storeFridgePlan(9)
		if err := store.AddPlan(ctx, plan); err != nil {
			t.Fatal(err)
		}

		ledger := &countingLedger{}
		gen := &Generator{Store: store, Creator: ledger}
		// Installments 11 (Jan), 12 (Feb) and 13 (Mar 10) are due on Mar 15.
		at := time.Date(2027, 3, 15, 12, 0, 0, 0, time.UTC)

		first, err := gen.GenerateDue(ctx, 9, at)
		if err != nil {
			t.Fatal(err)
		}
		second, err := gen.GenerateDue(ctx, 9, at)
		if err != nil {
			t.Fatal(err)
		}
		if first.Created != 3 || second.Created != 0 {
			t.Fatalf("created %d then %d, want 3 then 0", first.Created, second.Created)
		}

		numbers, err := store.CreatedNumbers(ctx, plan)
		if err != nil {
			t.Fatal(err)
		}
		sort.Ints(numbers)
		if fmt.Sprint(numbers) != "[11 12 13]" || fmt.Sprint(ledger.created) != "[11 12 13]" {
			t.Fatalf("stored %v, ledger %v, want [11 12 13] in both", numbers, ledger.created)
		}
	})
}

// countingLedger hands out transaction ids and records what was created.
type countingLedger struct{ created []int }

func (l *countingLedger) CreateInstallmentExpense(_ context.Context, _ *Plan, number int, _ int64, _ time.Time) (int64, error) {
	l.created = append(l.created, number)
	return int64(9000 + number), nil
}
