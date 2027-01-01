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
func (XormStore) Delete(ctx context.Context, uid, accountId int64, name string) error {
	return userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Where("uid=? AND account_id=?", uid, accountId).Delete(&Event{}); err != nil {
			return err
		}
		if _, err := sess.Where("uid=? AND account_id=? AND status=?", uid, accountId, DividendExpected).Delete(&Dividend{}); err != nil {
			return err
		}
		if name != "" {
			if _, err := sess.Cols("holding_name").Where("uid=? AND account_id=?", uid, accountId).Update(&Dividend{HoldingName: name}); err != nil {
				return err
			}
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

// ListDividends implements Store.
func (XormStore) ListDividends(ctx context.Context, uid int64) ([]*Dividend, error) {
	var dividends []*Dividend
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).OrderBy("dividend_date desc, dividend_id desc").Find(&dividends)
	return dividends, err
}

// GetDividend implements Store.
func (XormStore) GetDividend(ctx context.Context, uid, dividendId int64) (*Dividend, error) {
	dividend := &Dividend{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND dividend_id=?", uid, dividendId).Get(dividend)
	if err != nil || !found {
		return nil, err
	}

	return dividend, nil
}

// AddDividend implements Store.
func (XormStore) AddDividend(ctx context.Context, dividend *Dividend, key string) (int64, bool, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, false, errs.ErrSystemIsBusy
	}
	now := time.Now().Unix()
	dividend.DividendId, dividend.CreatedUnixTime, dividend.UpdatedUnixTime = id, now, now

	stored, replayed, err := idempotency.Run(coreContext(ctx), dividend.Uid, idempotency.ScopeInvestmentDividend, key, func(sess datastore.DatabaseSession) (string, error) {
		if _, err := sess.Insert(dividend); err != nil {
			return "", err
		}
		return strconv.FormatInt(dividend.DividendId, 10), nil
	})
	if err != nil {
		return 0, false, err
	}

	dividendId, err := strconv.ParseInt(stored, 10, 64)
	return dividendId, replayed, err
}

// UpdateDividend implements Store.
func (XormStore) UpdateDividend(ctx context.Context, dividend *Dividend, key string) (bool, error) {
	dividend.UpdatedUnixTime = time.Now().Unix()
	_, replayed, err := idempotency.Run(coreContext(ctx), dividend.Uid, idempotency.ScopeInvestmentDividendReceipt, key, func(sess datastore.DatabaseSession) (string, error) {
		_, err := sess.Cols("amount", "dividend_date", "to_account_id", "status", "transaction_id", "updated_unix_time").
			Where("uid=? AND dividend_id=?", dividend.Uid, dividend.DividendId).Update(dividend)
		return strconv.FormatInt(dividend.DividendId, 10), err
	})
	return replayed, err
}

// DeleteDividend implements Store.
func (XormStore) DeleteDividend(ctx context.Context, uid, dividendId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND dividend_id=?", uid, dividendId).Delete(&Dividend{})
	return err
}

// ReplayedDividend implements Store.
func (XormStore) ReplayedDividend(ctx context.Context, uid int64, key string) (int64, bool, error) {
	return replayed(ctx, uid, idempotency.ScopeInvestmentDividend, key)
}

// ReplayedReceipt implements Store.
func (XormStore) ReplayedReceipt(ctx context.Context, uid int64, key string) (int64, bool, error) {
	return replayed(ctx, uid, idempotency.ScopeInvestmentDividendReceipt, key)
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
