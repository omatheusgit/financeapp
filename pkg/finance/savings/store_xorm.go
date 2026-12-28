package savings

import (
	"context"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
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
var boxColumns = []string{"yield_kind", "yield_rate_bp", "tax_kind", "asset_class", "liquidity_days", "redeem_rule", "grace_days", "maturity_date", "goal_id", "updated_unix_time"}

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

// AddBoxKeyed implements Store.
func (XormStore) AddBoxKeyed(ctx context.Context, box *Box, key string) (int64, bool, error) {
	now := time.Now().Unix()
	box.CreatedUnixTime, box.UpdatedUnixTime = now, now

	stored, replayed, err := idempotency.Run(coreContext(ctx), box.Uid, idempotency.ScopeSavingsBox, key, func(sess datastore.DatabaseSession) (string, error) {
		_, err := sess.Insert(box)
		return strconv.FormatInt(box.AccountId, 10), err
	})
	if err != nil {
		return 0, false, err
	}

	accountId, err := strconv.ParseInt(stored, 10, 64)
	return accountId, replayed, err
}

// ReplayedBox implements Store.
func (XormStore) ReplayedBox(ctx context.Context, uid int64, key string) (int64, bool, error) {
	if key == "" {
		return 0, false, nil
	}

	stored, found, err := idempotency.Lookup(coreContext(ctx), uid, idempotency.ScopeSavingsBox, key)
	if err != nil || !found {
		return 0, false, err
	}

	accountId, err := strconv.ParseInt(stored, 10, 64)
	return accountId, true, err
}

// DeleteBox implements Store.
func (XormStore) DeleteBox(ctx context.Context, uid, accountId int64) error {
	return userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Check{}); err != nil {
			return err
		}
		if _, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&MonthYield{}); err != nil {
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

// ListMonths implements MonthStore.
func (XormStore) ListMonths(ctx context.Context, uid, accountId int64) ([]*MonthYield, error) {
	var rows []*MonthYield
	sess := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid)
	if accountId > 0 {
		sess = sess.And("account_id=?", accountId)
	}
	err := sess.OrderBy("month, account_id").Find(&rows)
	return rows, err
}

// AddMonth implements MonthStore. The primary key is box + month, so a month closed twice (two
// runs at once, or a re-run) keeps the first row.
func (XormStore) AddMonth(ctx context.Context, m *MonthYield) (bool, error) {
	added := false
	err := userDB(m.Uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		exists, err := sess.Where("account_id=? AND month=?", m.AccountId, m.Month).Exist(&MonthYield{})
		if err != nil || exists {
			return err
		}
		_, err = sess.Insert(m)
		added = err == nil
		return err
	})
	return added, err
}

// BoxOwners implements MonthStore: the users that have a box, across every user database.
func (XormStore) BoxOwners(ctx context.Context) ([]int64, error) {
	seen := map[int64]bool{}
	var uids []int64
	for i := 0; i < datastore.Container.UserDataStore.Count(); i++ {
		var boxes []*Box
		if err := datastore.Container.UserDataStore.Get(i).NewSession(coreContext(ctx)).Cols("uid").Find(&boxes); err != nil {
			return nil, err
		}
		for _, b := range boxes {
			if !seen[b.Uid] {
				seen[b.Uid] = true
				uids = append(uids, b.Uid)
			}
		}
	}
	return uids, nil
}
