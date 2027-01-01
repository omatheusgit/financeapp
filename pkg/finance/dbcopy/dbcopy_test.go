package dbcopy

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestConvert(t *testing.T) {
	require.Equal(t, true, convert(int64(1), "boolean"))
	require.Equal(t, false, convert(int64(0), "boolean"))
	require.Equal(t, int64(1), convert(int64(1), "bigint"))
	require.Equal(t, "ab", convert([]byte("ab"), "text"))
	require.Equal(t, []byte("ab"), convert([]byte("ab"), "bytea"))
	require.Nil(t, convert(nil, "boolean"))
}

// Needs FINANCE_TEST_POSTGRES_DSN; it wipes the public schema of that database.
func TestCopyToPostgres(t *testing.T) {
	dsn := os.Getenv("FINANCE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("FINANCE_TEST_POSTGRES_DSN is not set")
	}

	ctx := context.Background()
	source := open(t, "sqlite3", filepath.Join(t.TempDir(), "source.db"))
	target := open(t, "postgres", dsn)

	exec(t, source,
		`CREATE TABLE "user" (uid INTEGER PRIMARY KEY, name TEXT, deleted INTEGER, secret BLOB)`,
		`INSERT INTO "user" VALUES (7, 'Ana', 0, x'00ff'), (9, NULL, 1, NULL)`,
		`CREATE TABLE finance_data_repair (name TEXT)`, `INSERT INTO finance_data_repair VALUES ('source')`)
	exec(t, target,
		`DROP SCHEMA public CASCADE`, `CREATE SCHEMA public`,
		`CREATE TABLE "user" (uid BIGSERIAL PRIMARY KEY, name TEXT, deleted BOOLEAN, secret BYTEA, added INTEGER DEFAULT 3)`,
		`CREATE TABLE finance_data_repair (name TEXT)`, `INSERT INTO finance_data_repair VALUES ('target')`)

	tables, err := Copy(ctx, source, target)
	require.NoError(t, err)
	require.Equal(t, []Table{{Name: "finance_data_repair", Rows: 1}, {Name: "user", Rows: 2}}, tables)

	var repair string
	require.NoError(t, target.QueryRow(`SELECT name FROM finance_data_repair`).Scan(&repair))
	require.Equal(t, "source", repair)

	var name string
	var deleted bool
	var secret []byte
	var added int
	require.NoError(t, target.QueryRow(`SELECT name, deleted, secret, added FROM "user" WHERE uid = 7`).Scan(&name, &deleted, &secret, &added))
	require.Equal(t, "Ana", name)
	require.False(t, deleted)
	require.Equal(t, []byte{0x00, 0xff}, secret)
	require.Equal(t, 3, added)

	var next int64
	require.NoError(t, target.QueryRow(`INSERT INTO "user" (name) VALUES ('Bia') RETURNING uid`).Scan(&next))
	require.Equal(t, int64(10), next)

	_, err = Copy(ctx, source, target)
	require.ErrorContains(t, err, "not empty")

	// A column the target does not have would lose data: nothing at all is copied.
	exec(t, target, `DELETE FROM "user"`, `CREATE TABLE a_first (id INTEGER)`)
	exec(t, source, `CREATE TABLE a_first (id INTEGER)`, `INSERT INTO a_first VALUES (1)`, `ALTER TABLE "user" ADD COLUMN extra TEXT`)

	_, err = Copy(ctx, source, target)
	require.ErrorContains(t, err, "no column extra")

	var left int
	require.NoError(t, target.QueryRow(`SELECT COUNT(*) FROM a_first`).Scan(&left))
	require.Zero(t, left)
}

func open(t *testing.T, driver, dsn string) *sql.DB {
	db, err := sql.Open(driver, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

func exec(t *testing.T, db *sql.DB, statements ...string) {
	for _, statement := range statements {
		_, err := db.Exec(statement)
		require.NoError(t, err)
	}
}
