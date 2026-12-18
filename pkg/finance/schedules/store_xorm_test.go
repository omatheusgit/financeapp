package schedules

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// setupSqlite points the base datastore at a fresh migrated SQLite file.
func setupSqlite(t *testing.T) {
	t.Helper()

	config := &settings.Config{
		DatabaseConfig: &settings.DatabaseConfig{
			DatabaseType:      settings.Sqlite3DbType,
			DatabasePath:      filepath.Join(t.TempDir(), "schedules.db"),
			MaxOpenConnection: 1,
			MaxIdleConnection: 1,
		},
		UuidGeneratorType: settings.InternalUuidGeneratorType,
	}

	if err := datastore.InitializeDataStore(config); err != nil {
		t.Fatal(err)
	}
	if err := uuid.InitializeUuidGenerator(config); err != nil {
		t.Fatal(err)
	}
	if _, err := migrations.RunAll(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestXormStoreAgainstMigratedTables(t *testing.T) {
	setupSqlite(t)
	ctx := context.Background()
	store := XormStore{}

	skip := &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip}
	if err := store.SaveOverride(ctx, skip); err != nil {
		t.Fatal(err)
	}

	// Saving the same month again replaces the override instead of failing.
	change := &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionAmount, Amount: 550000}
	if err := store.SaveOverride(ctx, change); err != nil {
		t.Fatal(err)
	}
	old := &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2026, ReferenceMonth: 12, Action: ActionSkip}
	if err := store.SaveOverride(ctx, old); err != nil {
		t.Fatal(err)
	}

	got, err := store.FindOverride(ctx, ownerUid, salaryId, 2027, 3)
	if err != nil || got == nil || got.Action != ActionAmount || got.Amount != 550000 {
		t.Fatalf("FindOverride = %+v, %v", got, err)
	}
	if got, _ := store.FindOverride(ctx, otherUid, salaryId, 2027, 3); got != nil {
		t.Fatal("override visible to another user")
	}
	if got, _ := store.FindOverride(ctx, ownerUid, salaryId, 2027, 4); got != nil {
		t.Fatal("override found in the wrong month")
	}

	list, err := store.ListOverrides(ctx, ownerUid, 2027, 1)
	if err != nil || len(list) != 1 || list[0].OverrideId != change.OverrideId {
		t.Fatalf("ListOverrides = %v, %v; want only the March override", list, err)
	}

	if deleted, _ := store.DeleteOverride(ctx, otherUid, change.OverrideId); deleted {
		t.Fatal("another user deleted the override")
	}
	if deleted, err := store.DeleteOverride(ctx, ownerUid, change.OverrideId); err != nil || !deleted {
		t.Fatalf("DeleteOverride = %v, %v", deleted, err)
	}

	occ := &Occurrence{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 4, ReferenceDay: 5, Status: OccurrenceCreated, Amount: salary}
	if ok, err := store.ClaimOccurrence(ctx, occ); err != nil || !ok {
		t.Fatalf("first claim = %v, %v", ok, err)
	}
	again := *occ
	if ok, err := store.ClaimOccurrence(ctx, &again); err != nil || ok {
		t.Fatalf("second claim = %v, %v; want false", ok, err)
	}

	if err := store.ReleaseOccurrence(ctx, occ); err != nil {
		t.Fatal(err)
	}
	retry := *occ
	if ok, err := store.ClaimOccurrence(ctx, &retry); err != nil || !ok {
		t.Fatalf("claim after release = %v, %v", ok, err)
	}
	if err := store.LinkOccurrence(ctx, &retry, 777); err != nil {
		t.Fatal(err)
	}
	// A linked occurrence is never released.
	if err := store.ReleaseOccurrence(ctx, &retry); err != nil {
		t.Fatal(err)
	}
	linked := &Occurrence{}
	found, err := datastore.Container.UserDataStore.Choose(ownerUid).NewSession(core.NewNullContext()).Where("template_id=? AND reference_month=?", salaryId, 4).Get(linked)
	if err != nil || !found || linked.TransactionId != 777 {
		t.Fatalf("linked occurrence = %+v found=%v err=%v", linked, found, err)
	}
}
