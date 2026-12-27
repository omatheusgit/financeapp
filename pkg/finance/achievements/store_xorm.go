package achievements

import (
	"context"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// XormStore stores the results in the base's user data database.
type XormStore struct{}

// ListRecords implements Results.
func (XormStore) ListRecords(ctx context.Context, uid int64) ([]*Record, error) {
	var records []*Record
	err := datastore.Container.UserDataStore.Choose(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&records)
	return records, err
}

// AddRecord implements Results. The primary key is the real guard against a concurrent request.
func (XormStore) AddRecord(ctx context.Context, record *Record) (bool, error) {
	exists := func() (bool, error) {
		return datastore.Container.UserDataStore.Choose(record.Uid).NewSession(coreContext(ctx)).
			Where("uid=? AND kind=? AND reference_year=? AND reference_month=? AND mark=?",
				record.Uid, record.Kind, record.ReferenceYear, record.ReferenceMonth, record.Mark).
			Exist(&Record{})
	}

	if found, err := exists(); err != nil || found {
		return false, err
	}

	if _, err := datastore.Container.UserDataStore.Choose(record.Uid).NewSession(coreContext(ctx)).Insert(record); err != nil {
		if found, checkErr := exists(); checkErr == nil && found {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// ListSeen implements SeenStore.
func (XormStore) ListSeen(ctx context.Context, uid int64) ([]string, error) {
	var rows []*Seen
	if err := datastore.Container.UserDataStore.Choose(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&rows); err != nil {
		return nil, err
	}

	keys := make([]string, len(rows))
	for i, row := range rows {
		keys[i] = row.AchievementKey
	}

	return keys, nil
}

// AddSeen implements SeenStore. The primary key is the real guard against a concurrent request.
func (XormStore) AddSeen(ctx context.Context, seen *Seen) (bool, error) {
	exists := func() (bool, error) {
		return datastore.Container.UserDataStore.Choose(seen.Uid).NewSession(coreContext(ctx)).
			Where("uid=? AND achievement_key=?", seen.Uid, seen.AchievementKey).Exist(&Seen{})
	}

	if found, err := exists(); err != nil || found {
		return false, err
	}

	if _, err := datastore.Container.UserDataStore.Choose(seen.Uid).NewSession(coreContext(ctx)).Insert(seen); err != nil {
		if found, checkErr := exists(); checkErr == nil && found {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
