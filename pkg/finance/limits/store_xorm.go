package limits

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores limits in the base's user data database.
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

// newId returns a primary key from the base uuid generator. Finance tables have no autoincrement
// so the same SQL works on PostgreSQL and SQLite (ADR-0003).
func newId() (int64, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	return id, nil
}

// ListActive implements Store.
func (XormStore) ListActive(ctx context.Context, uid int64) ([]*Limit, error) {
	var limits []*Limit
	err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=?", uid, false).
		OrderBy("category_id, valid_from_year, valid_from_month").
		Find(&limits)
	return limits, err
}

// Get implements Store.
func (XormStore) Get(ctx context.Context, uid int64, limitId int64) (*Limit, error) {
	limit := &Limit{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND deleted=? AND limit_id=?", uid, false, limitId).Get(limit)
	if err != nil || !found {
		return nil, err
	}

	return limit, nil
}

// Insert implements Store.
func (XormStore) Insert(ctx context.Context, limit *Limit) error {
	id, err := newId()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	limit.LimitId = id
	limit.Deleted = false
	limit.CreatedUnixTime = now
	limit.UpdatedUnixTime = now
	limit.DeletedUnixTime = 0

	_, err = userDB(limit.Uid).NewSession(coreContext(ctx)).Insert(limit)
	return err
}

// UpdateValues implements Store.
func (XormStore) UpdateValues(ctx context.Context, limit *Limit) error {
	limit.UpdatedUnixTime = time.Now().Unix()
	affected, err := userDB(limit.Uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=? AND limit_id=?", limit.Uid, false, limit.LimitId).
		Cols("amount", "valid_from_year", "valid_from_month", "updated_unix_time").
		Update(limit)
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrLimitNotFound
	}

	return nil
}

// SoftDelete implements Store.
func (XormStore) SoftDelete(ctx context.Context, uid int64, limitIds []int64) error {
	if len(limitIds) == 0 {
		return nil
	}

	now := time.Now().Unix()
	_, err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND deleted=?", uid, false).
		In("limit_id", limitIds).
		Cols("deleted", "deleted_unix_time", "updated_unix_time").
		Update(&Limit{Deleted: true, DeletedUnixTime: now, UpdatedUnixTime: now})
	return err
}
