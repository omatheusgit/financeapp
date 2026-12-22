// Package migrations applies the numbered SQL migrations of the finance modules (ADR-0003).
//
// Each file in sql/ is named <YYYYMMDDHHMMSS>_<module>_<description>.sql and has a goose Up and Down
// section. Up sections only add tables, columns and indexes. The same SQL runs on PostgreSQL and SQLite.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/finance/categoryrepair"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// VersionTable is the table where applied migrations are recorded, in each user data database.
const VersionTable = "finance_schema_version"

//go:embed sql/*.sql
var embedded embed.FS

// Files returns the embedded migration files, rooted at the sql directory.
func Files() fs.FS {
	sub, err := fs.Sub(embedded, "sql")
	if err != nil {
		panic(err)
	}

	return sub
}

// sqlDatabase is implemented by datastore.XOrmDatabase.
type sqlDatabase interface {
	SqlDB() (*sql.DB, string)
}

// NewProvider returns a goose provider for one database. databaseType uses the base names
// (settings.PostgresDbType, settings.Sqlite3DbType). MySQL is not supported by the finance modules.
func NewProvider(db *sql.DB, databaseType string, fsys fs.FS) (*goose.Provider, error) {
	opts := []goose.ProviderOption{
		goose.WithTableName(VersionTable),
		goose.WithDisableGlobalRegistry(true),
		// Branches merge in any order, so a database can already hold a newer version than a
		// file that arrives later. Up sections only add (ADR-0003), so order does not matter.
		goose.WithAllowOutofOrder(true),
	}

	var dialect goose.Dialect

	switch databaseType {
	case settings.PostgresDbType:
		dialect = goose.DialectPostgres

		// Several app copies may start at once; only one applies migrations.
		locker, err := lock.NewPostgresSessionLocker()
		if err != nil {
			return nil, err
		}

		opts = append(opts, goose.WithSessionLocker(locker))
	case settings.Sqlite3DbType:
		dialect = goose.DialectSQLite3
	default:
		return nil, fmt.Errorf("finance migrations: database type %q is not supported, use postgres or sqlite3", databaseType)
	}

	return goose.NewProvider(dialect, db, fsys, opts...)
}

// Up applies every pending migration to one database and returns the versions applied.
func Up(ctx context.Context, db *sql.DB, databaseType string) ([]int64, error) {
	provider, err := NewProvider(db, databaseType, Files())
	if err != nil {
		return nil, err
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("finance migrations: %w", err)
	}

	applied := make([]int64, 0, len(results))
	for _, r := range results {
		applied = append(applied, r.Source.Version)
	}

	return applied, nil
}

// RunAll applies pending migrations to every user data database. Called from cmd/database.go after the
// base tables are synced, both by "ezbookkeeping database update" and at server start when
// auto_update_database is on.
func RunAll(ctx context.Context) ([]int64, error) {
	var applied []int64

	for i := 0; i < datastore.Container.UserDataStore.Count(); i++ {
		db, ok := datastore.Container.UserDataStore.Get(i).(sqlDatabase)
		if !ok {
			return nil, fmt.Errorf("finance migrations: user data database %d does not expose its SQL handle", i)
		}

		sqlDB, databaseType := db.SqlDB()

		versions, err := Up(ctx, sqlDB, databaseType)
		if err != nil {
			return nil, err
		}

		applied = append(applied, versions...)

		// One-time data fix of the categories saved with the food icon by mistake.
		if _, err := categoryrepair.Run(ctx, sqlDB, time.Now()); err != nil {
			return nil, err
		}

		// Then the one-time move of the stored category colors to the palette.
		if _, err := categoryrepair.RecolorRun(ctx, sqlDB, time.Now()); err != nil {
			return nil, err
		}
	}

	return applied, nil
}
