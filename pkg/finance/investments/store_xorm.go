package investments

import (
	"context"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores holdings and events in the base's user data database.
type XormStore struct{}

func userDB(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

var detailColumns = []string{"holding_type", "institution", "indexer", "rate_bp", "maturity_date", "liquidity", "quantity_micro", "updated_unix_time"}

// List implements Store.
func (XormStore) List(ctx context.Context, uid int64) ([]*Holding, error) {
	var holdings []*Holding
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).OrderBy("account_id").Find(&holdings)
	return holdings, err
}

// Get implements Store.
func (XormStore) Get(ctx context.Context, uid, accountId int64) (*Holding, error) {
	holding := &Holding{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Get(holding)
	if err != nil || !found {
		return nil, err
	}

	return holding, nil
}

// Add implements Store.
func (XormStore) Add(ctx context.Context, holding *Holding, events []*Event, key string) (int64, bool, error) {
	now := time.Now().Unix()
	holding.CreatedUnixTime, holding.UpdatedUnixTime = now, now
	for _, event := range events {
		if err := prepare(event, now); err != nil {
			return 0, false, err
		}
	}

	stored, replayed, err := idempotency.Run(coreContext(ctx), holding.Uid, idempotency.ScopeInvestment, key, func(sess datastore.DatabaseSession) (string, error) {
		if _, err := sess.Insert(holding); err != nil {
			return "", err
		}
		for _, event := range events {
			if _, err := sess.Insert(event); err != nil {
				return "", err
			}
		}
		return strconv.FormatInt(holding.AccountId, 10), nil
	})
	if err != nil {
		return 0, false, err
	}

	accountId, err := strconv.ParseInt(stored, 10, 64)
	return accountId, replayed, err
}

// Update implements Store.
func (XormStore) Update(ctx context.Context, holding *Holding) error {
	holding.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(holding.Uid).NewSession(coreContext(ctx)).Cols(detailColumns...).
		Where("uid=? AND account_id=?", holding.Uid, holding.AccountId).Update(holding)
	return err
}

// MarkMaturitySeen implements Store.
func (XormStore) MarkMaturitySeen(ctx context.Context, uid, accountId int64, seen string) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Cols("maturity_seen").
		Where("uid=? AND account_id=?", uid, accountId).Update(&Holding{MaturitySeen: seen})
	return err
}

// Delete implements Store.
func (XormStore) Delete(ctx context.Context, uid, accountId int64) error {
	return userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Event{}); err != nil {
			return err
		}

		_, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Holding{})
		return err
	})
}

// ReplayedAdd implements Store.
func (XormStore) ReplayedAdd(ctx context.Context, uid int64, key string) (int64, bool, error) {
	return replayed(ctx, uid, idempotency.ScopeInvestment, key)
}

// ReplayedEvent implements Store.
func (XormStore) ReplayedEvent(ctx context.Context, uid int64, key string) (int64, bool, error) {
	return replayed(ctx, uid, idempotency.ScopeInvestmentMovement, key)
}

func replayed(ctx context.Context, uid int64, scope, key string) (int64, bool, error) {
	if key == "" {
		return 0, false, nil
	}

	stored, found, err := idempotency.Lookup(coreContext(ctx), uid, scope, key)
	if err != nil || !found {
		return 0, false, err
	}

	accountId, err := strconv.ParseInt(stored, 10, 64)
	return accountId, true, err
}

// ListEvents implements Store.
func (XormStore) ListEvents(ctx context.Context, uid, accountId int64) ([]*Event, error) {
	var events []*Event
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).
		OrderBy("unix_time, event_id").Find(&events)
	return events, err
}

// AddEvent implements Store.
func (XormStore) AddEvent(ctx context.Context, event *Event, holding *Holding, key string) (bool, error) {
	now := time.Now().Unix()
	if err := prepare(event, now); err != nil {
		return false, err
	}

	_, replayed, err := idempotency.Run(coreContext(ctx), event.Uid, idempotency.ScopeInvestmentMovement, key, func(sess datastore.DatabaseSession) (string, error) {
		if _, err := sess.Insert(event); err != nil {
			return "", err
		}
		if holding != nil {
			holding.UpdatedUnixTime = now
			if _, err := sess.Cols("quantity_micro", "updated_unix_time").Where("uid=? AND account_id=?", holding.Uid, holding.AccountId).Update(holding); err != nil {
				return "", err
			}
		}
		return strconv.FormatInt(event.AccountId, 10), nil
	})
	return replayed, err
}

// prepare sets the primary key from the base uuid generator (ADR-0003: no autoincrement).
func prepare(event *Event, now int64) error {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return errs.ErrSystemIsBusy
	}

	event.EventId, event.CreatedUnixTime = id, now
	return nil
}
