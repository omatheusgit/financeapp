package reserve

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

func TestXormStoreSettingsOnMigratedTable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reserve.db")

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := migrations.Up(ctx, db, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	oldContainer := datastore.Container
	datastore.Container = &datastore.DataStoreContainer{}
	t.Cleanup(func() { datastore.Container = oldContainer })

	if err := datastore.InitializeDataStore(&settings.Config{DatabaseConfig: &settings.DatabaseConfig{
		DatabaseType:          settings.Sqlite3DbType,
		DatabasePath:          path,
		MaxIdleConnection:     1,
		MaxOpenConnection:     1,
		ConnectionMaxLifeTime: 60,
	}}); err != nil {
		t.Fatal(err)
	}

	store := XormStore{}

	for _, want := range []Settings{
		{MonthlyCost: 250000, GreenMonths: 4, FullMonths: 10},
		{MonthlyCost: 0, GreenMonths: 6, FullMonths: 6}, // saving again replaces, and clears the cost
	} {
		if err := store.SaveSettings(ctx, 1, want); err != nil {
			t.Fatal(err)
		}
		if got, err := store.Settings(ctx, 1); err != nil || got != want {
			t.Fatalf("got %+v %v, want %+v", got, err, want)
		}
	}

	if got, err := store.Settings(ctx, 2); err != nil || got != defaultSettings() {
		t.Fatalf("another user: %+v %v", got, err)
	}
}
