package goals

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

func TestXormStoreDeleteGoalAndDuplicateContribution(t *testing.T) {
	oldContainer := datastore.Container
	datastore.Container = &datastore.DataStoreContainer{}
	t.Cleanup(func() { datastore.Container = oldContainer })

	if err := datastore.InitializeDataStore(&settings.Config{DatabaseConfig: &settings.DatabaseConfig{
		DatabaseType:          settings.Sqlite3DbType,
		DatabasePath:          filepath.Join(t.TempDir(), "goals.db"),
		MaxIdleConnection:     1,
		MaxOpenConnection:     1,
		ConnectionMaxLifeTime: 60,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := datastore.Container.UserDataStore.SyncStructs(new(Goal), new(Contribution)); err != nil {
		t.Fatal(err)
	}
	if err := uuid.InitializeUuidGenerator(&settings.Config{UuidGeneratorType: settings.InternalUuidGeneratorType, UuidServerId: 1}); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	store := XormStore{}
	goal := &Goal{Uid: alice, Name: "Viagem", TargetAmount: 100000, Status: StatusActive}
	if err := store.AddGoal(ctx, goal); err != nil {
		t.Fatal(err)
	}

	goal.Name = "Ferias"
	if err := store.UpdateGoal(ctx, goal); err != nil {
		t.Fatal(err)
	}
	if got, err := store.GetGoal(ctx, alice, goal.GoalId); err != nil || got == nil || got.Name != "Ferias" {
		t.Fatalf("update: %+v %v", got, err)
	}

	if err := store.AddContribution(ctx, &Contribution{Uid: alice, GoalId: goal.GoalId, TransactionId: 5, Amount: 3000}); err != nil {
		t.Fatal(err)
	}
	err := store.AddContribution(ctx, &Contribution{Uid: alice, GoalId: goal.GoalId, TransactionId: 5, Amount: 100})
	if !errors.Is(err, ErrTransactionAlreadyInGoal) {
		t.Fatalf("duplicate: %v", err)
	}
	if sums, err := store.ContributionSums(ctx, alice); err != nil || sums[goal.GoalId] != 3000 {
		t.Fatalf("sums: %v %v", sums, err)
	}

	if err := store.DeleteGoal(ctx, alice, goal.GoalId, 1); err != nil {
		t.Fatal(err)
	}
	if got, err := store.GetGoal(ctx, alice, goal.GoalId); err != nil || got != nil {
		t.Fatalf("deleted goal still found: %+v %v", got, err)
	}
	if sums, err := store.ContributionSums(ctx, alice); err != nil || sums[goal.GoalId] != 0 {
		t.Fatalf("contributions left behind: %v %v", sums, err)
	}
}
