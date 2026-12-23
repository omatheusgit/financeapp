package cards

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores settings and statements in the base's user data database.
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

// newId returns a primary key from the base uuid generator (ADR-0003: no autoincrement).
func newId() (int64, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	return id, nil
}

// ListSettings implements Store.
func (XormStore) ListSettings(ctx context.Context, uid int64) ([]*Settings, error) {
	var settings []*Settings
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&settings)
	return settings, err
}

// GetSettings implements Store.
func (XormStore) GetSettings(ctx context.Context, uid, accountId int64) (*Settings, error) {
	settings := &Settings{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Get(settings)
	if err != nil || !found {
		return nil, err
	}

	return settings, nil
}

// SaveSettings implements Store.
func (s XormStore) SaveSettings(ctx context.Context, settings *Settings) error {
	now := time.Now().Unix()
	settings.UpdatedUnixTime = now

	existing, err := s.GetSettings(ctx, settings.Uid, settings.AccountId)
	if err != nil {
		return err
	}

	sess := userDB(settings.Uid).NewSession(coreContext(ctx))

	if existing != nil {
		settings.CreatedUnixTime = existing.CreatedUnixTime
		_, err = sess.Where("uid=? AND account_id=?", settings.Uid, settings.AccountId).
			Cols("closing_day", "due_day", "updated_unix_time").Update(settings)
		return err
	}

	settings.CreatedUnixTime = now
	_, err = sess.Insert(settings)
	return err
}

// DeleteSettings implements Store.
func (XormStore) DeleteSettings(ctx context.Context, uid, accountId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Delete(&Settings{})
	return err
}

// GetStatement implements Store.
func (XormStore) GetStatement(ctx context.Context, uid, accountId int64, year, month int) (*Statement, error) {
	st := &Statement{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND account_id=? AND reference_year=? AND reference_month=?", uid, accountId, year, month).Get(st)
	if err != nil || !found {
		return nil, err
	}

	return st, nil
}

// SaveStatement implements Store. The unique key (account_id, reference_year, reference_month)
// keeps one statement per card per month.
func (XormStore) SaveStatement(ctx context.Context, st *Statement) error {
	now := time.Now().Unix()
	st.UpdatedUnixTime = now
	sess := userDB(st.Uid).NewSession(coreContext(ctx))

	if st.StatementId > 0 {
		_, err := sess.Where("statement_id=? AND uid=?", st.StatementId, st.Uid).
			Cols("closing_unix_time", "due_unix_time", "status", "closed_amount", "paid_amount", "paid_unix_time", "payment_transaction_id", "updated_unix_time").
			Update(st)
		return err
	}

	id, err := newId()
	if err != nil {
		return err
	}

	st.StatementId = id
	st.CreatedUnixTime = now
	_, err = sess.Insert(st)
	return err
}

// ClaimPaymentTransfer implements Store. The conditional update lets only one request create the
// payment transfer of a statement, even when "mark paid" is sent twice at the same time.
func (XormStore) ClaimPaymentTransfer(ctx context.Context, uid, statementId, staleTransactionId int64) (bool, error) {
	st := &Statement{PaymentTransferCreated: true, PaymentTransactionId: 0, UpdatedUnixTime: time.Now().Unix()}
	sess := userDB(uid).NewSession(coreContext(ctx))

	if staleTransactionId > 0 {
		sess = sess.Where("statement_id=? AND uid=? AND (payment_transfer_created=? OR payment_transaction_id=?)", statementId, uid, false, staleTransactionId)
	} else {
		sess = sess.Where("statement_id=? AND uid=? AND payment_transfer_created=?", statementId, uid, false)
	}

	affected, err := sess.Cols("payment_transfer_created", "payment_transaction_id", "updated_unix_time").Update(st)
	if err != nil {
		return false, err
	}

	return affected == 1, nil
}

// ReleasePaymentTransfer implements Store.
func (XormStore) ReleasePaymentTransfer(ctx context.Context, uid, statementId int64) error {
	st := &Statement{PaymentTransferCreated: false, UpdatedUnixTime: time.Now().Unix()}
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("statement_id=? AND uid=?", statementId, uid).
		Cols("payment_transfer_created", "updated_unix_time").Update(st)
	return err
}

// ListDeclared implements Store.
func (XormStore) ListDeclared(ctx context.Context, uid, accountId int64) ([]*Statement, error) {
	var statements []*Statement
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=? AND declared_total>?", uid, accountId, 0).Find(&statements)
	return statements, err
}

// SaveDeclared implements Store.
func (XormStore) SaveDeclared(ctx context.Context, st *Statement) error {
	st.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(st.Uid).NewSession(coreContext(ctx)).Where("statement_id=? AND uid=?", st.StatementId, st.Uid).
		Cols("declared_total", "declared_amount", "declared_transaction_id", "updated_unix_time").Update(st)
	return err
}
