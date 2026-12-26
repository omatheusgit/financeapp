package bills

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores bills and occurrences in the base's user data database.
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

// ListBills implements Store.
func (XormStore) ListBills(ctx context.Context, uid int64) ([]*Bill, error) {
	var bills []*Bill
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND deleted=?", uid, false).OrderBy("display_order, bill_id").Find(&bills)
	return bills, err
}

// GetBill implements Store.
func (XormStore) GetBill(ctx context.Context, uid, billId int64) (*Bill, error) {
	bill := &Bill{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND bill_id=? AND deleted=?", uid, billId, false).Get(bill)
	if err != nil || !found {
		return nil, err
	}

	return bill, nil
}

// GetDeletedBill implements Store.
func (XormStore) GetDeletedBill(ctx context.Context, uid, billId int64) (*Bill, error) {
	bill := &Bill{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND bill_id=? AND deleted=?", uid, billId, true).Get(bill)
	if err != nil || !found {
		return nil, err
	}

	return bill, nil
}

// AddBill implements Store.
func (XormStore) AddBill(ctx context.Context, bill *Bill) error {
	id, err := newId()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	bill.BillId = id
	bill.Deleted = false
	bill.CreatedUnixTime = now
	bill.UpdatedUnixTime = now

	_, err = userDB(bill.Uid).NewSession(coreContext(ctx)).Insert(bill)
	return err
}

// UpdateBill implements Store.
func (XormStore) UpdateBill(ctx context.Context, bill *Bill) error {
	bill.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(bill.Uid).NewSession(coreContext(ctx)).Where("uid=? AND bill_id=? AND deleted=?", bill.Uid, bill.BillId, false).
		Cols("name", "account_id", "category_id", "expected_amount", "due_day", "start_year", "start_month", "end_year", "end_month", "active", "updated_unix_time").
		Update(bill)
	return err
}

// DeleteBill implements Store (soft delete, like the base).
func (XormStore) DeleteBill(ctx context.Context, uid, billId int64) error {
	now := time.Now().Unix()
	bill := &Bill{Deleted: true, DeletedUnixTime: now, UpdatedUnixTime: now}
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND bill_id=? AND deleted=?", uid, billId, false).
		Cols("deleted", "deleted_unix_time", "updated_unix_time").Update(bill)
	return err
}

// ListOccurrences implements Store.
func (XormStore) ListOccurrences(ctx context.Context, uid int64, year, month int) ([]*Occurrence, error) {
	var occurrences []*Occurrence
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND reference_year=? AND reference_month=?", uid, year, month).Find(&occurrences)
	return occurrences, err
}

// ListUnpaidOccurrences implements Store.
func (XormStore) ListUnpaidOccurrences(ctx context.Context, uid, billId int64) ([]*Occurrence, error) {
	var occurrences []*Occurrence
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND bill_id=? AND paid=?", uid, billId, false).Find(&occurrences)
	return occurrences, err
}

// ListUnpaidBefore implements Store.
func (XormStore) ListUnpaidBefore(ctx context.Context, uid int64, year, month int) ([]*Occurrence, error) {
	var occurrences []*Occurrence
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND paid=? AND (reference_year<? OR (reference_year=? AND reference_month<?))", uid, false, year, year, month).Find(&occurrences)
	return occurrences, err
}

// GetOccurrence implements Store.
func (XormStore) GetOccurrence(ctx context.Context, uid, occurrenceId int64) (*Occurrence, error) {
	occ := &Occurrence{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND occurrence_id=?", uid, occurrenceId).Get(occ)
	if err != nil || !found {
		return nil, err
	}

	return occ, nil
}

// ClaimOccurrence implements Store. The unique key (bill_id, reference_year, reference_month) is the
// real guard; the existence check only avoids a noisy insert error on the common path.
func (XormStore) ClaimOccurrence(ctx context.Context, occ *Occurrence) (bool, error) {
	cond := "bill_id=? AND reference_year=? AND reference_month=?"
	exists, err := userDB(occ.Uid).NewSession(coreContext(ctx)).Where(cond, occ.BillId, occ.ReferenceYear, occ.ReferenceMonth).Exist(&Occurrence{})
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	if occ.OccurrenceId, err = newId(); err != nil {
		return false, err
	}

	now := time.Now().Unix()
	occ.CreatedUnixTime = now
	occ.UpdatedUnixTime = now

	if _, err := userDB(occ.Uid).NewSession(coreContext(ctx)).Insert(occ); err != nil {
		again, checkErr := userDB(occ.Uid).NewSession(coreContext(ctx)).Where(cond, occ.BillId, occ.ReferenceYear, occ.ReferenceMonth).Exist(&Occurrence{})
		if checkErr == nil && again {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// UpdateOccurrence implements Store.
func (XormStore) UpdateOccurrence(ctx context.Context, occ *Occurrence) error {
	occ.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(occ.Uid).NewSession(coreContext(ctx)).Where("uid=? AND occurrence_id=?", occ.Uid, occ.OccurrenceId).
		Cols("due_unix_time", "expected_amount", "paid", "paid_amount", "paid_unix_time", "transaction_id", "updated_unix_time").
		Update(occ)
	return err
}

// ClaimPayment implements Store. The conditional update lets only one request pay.
func (XormStore) ClaimPayment(ctx context.Context, uid, occurrenceId int64) (bool, error) {
	occ := &Occurrence{Paid: true, UpdatedUnixTime: time.Now().Unix()}
	rows, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND occurrence_id=? AND paid=?", uid, occurrenceId, false).
		Cols("paid", "updated_unix_time").Update(occ)
	return rows > 0, err
}

// DeleteOccurrence implements Store.
func (XormStore) DeleteOccurrence(ctx context.Context, uid, occurrenceId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND occurrence_id=?", uid, occurrenceId).Delete(&Occurrence{})
	return err
}
