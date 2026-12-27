package tour

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

const (
	alice = int64(1)
	bob   = int64(2)
)

func TestStateIsPerUserAndCanBeSavedAgain(t *testing.T) {
	oldContainer := datastore.Container
	datastore.Container = &datastore.DataStoreContainer{}
	t.Cleanup(func() { datastore.Container = oldContainer })

	if err := datastore.InitializeDataStore(&settings.Config{DatabaseConfig: &settings.DatabaseConfig{
		DatabaseType:          settings.Sqlite3DbType,
		DatabasePath:          filepath.Join(t.TempDir(), "tour.db"),
		MaxIdleConnection:     1,
		MaxOpenConnection:     1,
		ConnectionMaxLifeTime: 60,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := datastore.Container.UserDataStore.SyncStructs(new(State)); err != nil {
		t.Fatal(err)
	}

	service := &Service{Store: XormStore{}}
	ctx := context.Background()

	steps := []struct {
		name string
		uid  int64
		save *SaveRequest
		want Status
	}{
		{name: "no row is not seen", uid: alice, want: Status{}},
		{name: "first answer", uid: alice, save: &SaveRequest{Outcome: OutcomeDismissed, Version: 1}, want: Status{Seen: true, Outcome: OutcomeDismissed, Version: 1}},
		{name: "same answer twice", uid: alice, save: &SaveRequest{Outcome: OutcomeDismissed, Version: 1}, want: Status{Seen: true, Outcome: OutcomeDismissed, Version: 1}},
		{name: "a later answer replaces it", uid: alice, save: &SaveRequest{Outcome: OutcomeCompleted, Version: 2}, want: Status{Seen: true, Outcome: OutcomeCompleted, Version: 2}},
		{name: "another user sees nothing of it", uid: bob, want: Status{}},
		{name: "kept when read again", uid: alice, want: Status{Seen: true, Outcome: OutcomeCompleted, Version: 2}},
	}

	for _, step := range steps {
		if step.save != nil {
			got, err := service.Save(ctx, step.uid, step.save)
			if err != nil || *got != step.want {
				t.Fatalf("%s: save got %+v %v", step.name, got, err)
			}
		}

		got, err := service.Get(ctx, step.uid)
		if err != nil || *got != step.want {
			t.Fatalf("%s: get got %+v %v, want %+v", step.name, got, err, step.want)
		}
	}
}
