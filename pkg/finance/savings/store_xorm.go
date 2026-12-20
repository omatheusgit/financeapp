package savings

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores boxes and checks in the base's user data database.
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

// boxColumns are the columns written when the settings of an existing box change.
var boxColumns = []string{"yield_kind", "yield_rate_bp", "tax_kind", "liquidity_days", "goal_id", "updated_unix_time"}

// ListBoxes implements Store.
func (XormStore) ListBoxes(ctx context.Context, uid int64) ([]*Box, error) {
	var boxes []*Box
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).OrderBy("account_id").Find(&boxes)
	return boxes, err
}

// GetBox implements Store.
func (XormStore) GetBox(ctx context.Context, uid, accountId int64) (*Box, error) {
	box := &Box{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Get(box)
	if err != nil || !found {
		return nil, err
	}

	return box, nil
}

// SaveBox implements Store. The account id is the primary key, so a second insert for the same
// account fails instead of creating a duplicate.
func (XormStore) SaveBox(ctx context.Context, box *Box) error {
	return userDB(box.Uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		now := time.Now().Unix()
		box.UpdatedUnixTime = now

		existing := &Box{}
		found, err := sess.Where("uid=? AND account_id=?", box.Uid, box.AccountId).Get(existing)
		if err != nil {
			return err
		}

		if found {
			box.CreatedUnixTime = existing.CreatedUnixTime
			_, err = sess.Cols(boxColumns...).Where("uid=? AND account_id=?", box.Uid, box.AccountId).Update(box)
			return err
		}

		box.CreatedUnixTime = now
		_, err = sess.Insert(box)
		return err
	})
}

// DeleteBox implements Store.
func (XormStore) DeleteBox(ctx context.Context, uid, accountId int64) error {
	return userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Check{}); err != nil {
			return err
		}

		_, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Box{})
		return err
	})
}

// ListChecks implements Store.
func (XormStore) ListChecks(ctx context.Context, uid, accountId int64, limit int) ([]*Check, error) {
	var checks []*Check
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).
		OrderBy("checked_unix_time DESC, created_unix_time DESC").Limit(limit).Find(&checks)
	return checks, err
}

// YieldTransactionIds implements Store.
func (XormStore) YieldTransactionIds(ctx context.Context, uid, accountId int64) (map[int64]bool, error) {
	var checks []*Check
	err := userDB(uid).NewSession(coreContext(ctx)).Cols("transaction_id").
		Where("uid=? AND account_id=? AND kind=? AND transaction_id<>?", uid, accountId, CheckYield, 0).Find(&checks)
	if err != nil {
		return nil, err
	}

	ids := make(map[int64]bool, len(checks))
	for _, c := range checks {
		ids[c.TransactionId] = true
	}

	return ids, nil
}

// AddCheck implements Store.
func (XormStore) AddCheck(ctx context.Context, check *Check) error {
	id, err := newId()
	if err != nil {
		return err
	}

	check.CheckId = id
	check.CreatedUnixTime = time.Now().Unix()

	_, err = userDB(check.Uid).NewSession(coreContext(ctx)).Insert(check)
	return err
}

// newId returns a primary key from the base uuid generator (ADR-0003: no autoincrement).
func newId() (int64, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	return id, nil
}
