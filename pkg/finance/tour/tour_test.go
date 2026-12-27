package tour

import (
	"context"
	"path/filepath"
	"reflect"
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

	status := func(outcome string, version int, mode string, pages ...string) Status {
		return Status{Seen: true, Outcome: outcome, Version: version, Mode: mode, Pages: append([]string{}, pages...)}
	}
	unseen := Status{Mode: ModeOff, Pages: []string{}}

	steps := []struct {
		name  string
		uid   int64
		save  *SaveRequest
		pages []string
		want  Status
	}{
		{name: "no row is not seen", uid: alice, want: unseen},
		{name: "screens before the answer are not kept", uid: alice, pages: []string{"home"}, want: unseen},
		{name: "first answer", uid: alice, save: &SaveRequest{Outcome: OutcomeDismissed, Version: 1}, want: status(OutcomeDismissed, 1, ModeOff)},
		{name: "same answer twice", uid: alice, save: &SaveRequest{Outcome: OutcomeDismissed, Version: 1}, want: status(OutcomeDismissed, 1, ModeOff)},
		{name: "page by page", uid: alice, save: &SaveRequest{Outcome: OutcomeCompleted, Version: 2, Mode: ModeAuto}, want: status(OutcomeCompleted, 2, ModeAuto)},
		{name: "screens add up once", uid: alice, pages: []string{"home", "bills", "home", "Not A Key"}, want: status(OutcomeCompleted, 2, ModeAuto, "home", "bills")},
		{name: "an answer without mode keeps it and the screens", uid: alice, save: &SaveRequest{Outcome: OutcomeDismissed, Version: 2}, want: status(OutcomeDismissed, 2, ModeAuto, "home", "bills")},
		{name: "another user sees nothing of it", uid: bob, want: unseen},
	}

	for _, step := range steps {
		if step.save != nil {
			got, err := service.Save(ctx, step.uid, step.save)
			if err != nil || !reflect.DeepEqual(*got, step.want) {
				t.Fatalf("%s: save got %+v %v", step.name, got, err)
			}
		}

		if step.pages != nil {
			got, err := service.MarkSeen(ctx, step.uid, &SeenRequest{Pages: step.pages})
			if err != nil || !reflect.DeepEqual(*got, step.want) {
				t.Fatalf("%s: seen got %+v %v", step.name, got, err)
			}
		}

		got, err := service.Get(ctx, step.uid)
		if err != nil || !reflect.DeepEqual(*got, step.want) {
			t.Fatalf("%s: get got %+v %v, want %+v", step.name, got, err, step.want)
		}
	}
}
