package schedules

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores overrides and occurrences in the base's user data database.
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

// FindOverride implements Store.
func (XormStore) FindOverride(ctx context.Context, uid, templateId int64, year, month int) (*Override, error) {
	o := &Override{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND template_id=? AND reference_year=? AND reference_month=?", uid, templateId, year, month).
		Get(o)
	if err != nil || !found {
		return nil, err
	}

	return o, nil
}

// ClaimOccurrence implements Store.
func (XormStore) ClaimOccurrence(ctx context.Context, occ *Occurrence) (bool, error) {
	c := coreContext(ctx)
	key := "template_id=? AND reference_year=? AND reference_month=? AND reference_day=?"

	exists, err := userDB(occ.Uid).NewSession(c).Where(key, occ.TemplateId, occ.ReferenceYear, occ.ReferenceMonth, occ.ReferenceDay).Exist(&Occurrence{})
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	if occ.OccurrenceId, err = newId(); err != nil {
		return false, err
	}

	if _, err := userDB(occ.Uid).NewSession(c).Insert(occ); err != nil {
		again, checkErr := userDB(occ.Uid).NewSession(c).Where(key, occ.TemplateId, occ.ReferenceYear, occ.ReferenceMonth, occ.ReferenceDay).Exist(&Occurrence{})
		if checkErr == nil && again {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// LinkOccurrence implements Store.
func (XormStore) LinkOccurrence(ctx context.Context, occ *Occurrence, transactionId int64) error {
	_, err := userDB(occ.Uid).NewSession(coreContext(ctx)).
		Where("uid=? AND template_id=? AND reference_year=? AND reference_month=? AND reference_day=? AND status=?",
			occ.Uid, occ.TemplateId, occ.ReferenceYear, occ.ReferenceMonth, occ.ReferenceDay, OccurrenceCreated).
		Cols("transaction_id").
		Update(&Occurrence{TransactionId: transactionId})
	return err
}

// ReleaseOccurrence implements Store.
func (XormStore) ReleaseOccurrence(ctx context.Context, occ *Occurrence) error {
	_, err := userDB(occ.Uid).NewSession(coreContext(ctx)).
		Where("uid=? AND template_id=? AND reference_year=? AND reference_month=? AND reference_day=? AND status=? AND transaction_id=?",
			occ.Uid, occ.TemplateId, occ.ReferenceYear, occ.ReferenceMonth, occ.ReferenceDay, OccurrenceCreated, 0).
		Delete(&Occurrence{})
	return err
}

// SaveOverride implements Store.
func (XormStore) SaveOverride(ctx context.Context, o *Override) error {
	id, err := newId()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	o.OverrideId = id
	o.CreatedUnixTime = now
	o.UpdatedUnixTime = now

	return userDB(o.Uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Where("uid=? AND template_id=? AND reference_year=? AND reference_month=?", o.Uid, o.TemplateId, o.ReferenceYear, o.ReferenceMonth).Delete(&Override{}); err != nil {
			return err
		}

		_, err := sess.Insert(o)
		return err
	})
}

// ListOverrides implements Store.
func (XormStore) ListOverrides(ctx context.Context, uid int64, fromYear, fromMonth int) ([]*Override, error) {
	var list []*Override
	err := userDB(uid).NewSession(coreContext(ctx)).
		Where("uid=? AND (reference_year>? OR (reference_year=? AND reference_month>=?))", uid, fromYear, fromYear, fromMonth).
		OrderBy("reference_year, reference_month, template_id").
		Find(&list)
	return list, err
}

// DeleteOverride implements Store.
func (XormStore) DeleteOverride(ctx context.Context, uid, overrideId int64) (bool, error) {
	affected, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND override_id=?", uid, overrideId).Delete(&Override{})
	return affected > 0, err
}

// newId returns a primary key from the base uuid generator (ADR-0003: no autoincrement).
func newId() (int64, error) {
	id := uuid.Container.GenerateUuid(uuid.UUID_TYPE_DEFAULT)
	if id < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	return id, nil
}
