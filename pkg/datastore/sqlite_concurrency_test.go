package datastore

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

type concurrencyRow struct {
	Id    int64 `xorm:"pk autoincr"`
	Value int
}

func newConcurrencyDatabase(t *testing.T) *XOrmDatabase {
	db, err := initializeDatabase(&settings.DatabaseConfig{
		DatabaseType:      settings.Sqlite3DbType,
		DatabasePath:      filepath.Join(t.TempDir(), "test.db"),
		MaxIdleConnection: 2,
	})
	assert.Nil(t, err)
	assert.Nil(t, db.SyncStructs(&concurrencyRow{}))
	t.Cleanup(func() { _ = db.engineGroup.Close() })

	return db
}

// A dashboard block reading while another request writes used to answer HTTP 500.
func TestSqliteReadDuringAnOpenWrite(t *testing.T) {
	db := newConcurrencyDatabase(t)

	err := db.DoTransaction(nil, func(sess DatabaseSession) error {
		if _, err := sess.Insert(&concurrencyRow{Value: 1}); err != nil {
			return err
		}

		_, err := db.NewSession(nil).Count(&concurrencyRow{})
		assert.Nil(t, err)

		return nil
	})

	assert.Nil(t, err)
}

func TestSqliteConcurrentReadThenWriteTransactions(t *testing.T) {
	db := newConcurrencyDatabase(t)

	var wait sync.WaitGroup

	for i := 0; i < 20; i++ {
		wait.Add(1)

		go func() {
			defer wait.Done()

			assert.Nil(t, db.DoTransaction(nil, func(sess DatabaseSession) error {
				if _, err := sess.Count(&concurrencyRow{}); err != nil {
					return err
				}

				_, err := sess.Insert(&concurrencyRow{Value: 1})
				return err
			}))
		}()
	}

	wait.Wait()

	count, err := db.NewSession(nil).Count(&concurrencyRow{})
	assert.Nil(t, err)
	assert.Equal(t, int64(20), count)
}
