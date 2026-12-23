package trips

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores trips in the base's user data database.
type XormStore struct{}

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

func userDB(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

// ListActive implements Store.
func (XormStore) ListActive(ctx context.Context, uid int64) ([]*Trip, error) {
	var trips []*Trip
	err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=?", uid, false).
		OrderBy("start_date desc, trip_id desc").
		Find(&trips)
	return trips, err
}

// Get implements Store.
func (XormStore) Get(ctx context.Context, uid int64, tripId int64) (*Trip, error) {
	trip := &Trip{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND deleted=? AND trip_id=?", uid, false, tripId).Get(trip)
	if err != nil || !found {
		return nil, err
	}

	return trip, nil
}

// Insert implements Store.
func (XormStore) Insert(ctx context.Context, trip *Trip) error {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return errs.ErrSystemIsBusy
	}

	now := time.Now().Unix()
	trip.TripId = id
	trip.Deleted = false
	trip.CreatedUnixTime = now
	trip.UpdatedUnixTime = now

	_, err := userDB(trip.Uid).NewSession(coreContext(ctx)).Insert(trip)
	return err
}

// Update implements Store.
func (XormStore) Update(ctx context.Context, trip *Trip) error {
	trip.UpdatedUnixTime = time.Now().Unix()
	affected, err := userDB(trip.Uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=? AND trip_id=?", trip.Uid, false, trip.TripId).
		Cols("name", "start_date", "end_date", "budget", "tag_id", "updated_unix_time").
		Update(trip)
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrTripNotFound
	}

	return nil
}

// SoftDelete implements Store.
func (XormStore) SoftDelete(ctx context.Context, uid int64, tripId int64) error {
	now := time.Now().Unix()
	_, err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=? AND trip_id=?", uid, false, tripId).
		Cols("deleted", "deleted_unix_time", "updated_unix_time").
		Update(&Trip{Deleted: true, DeletedUnixTime: now, UpdatedUnixTime: now})
	return err
}
