package installments

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// XormStore stores plans and entries in the base's user data database.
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

// AddPlan inserts a new plan for its user.
func (XormStore) AddPlan(ctx context.Context, plan *Plan) error {
	now := time.Now().Unix()
	id, err := newId()
	if err != nil {
		return err
	}

	plan.PlanId = id
	plan.Deleted = false
	plan.CreatedUnixTime = now
	plan.UpdatedUnixTime = now

	_, err = userDB(plan.Uid).NewSession(coreContext(ctx)).Insert(plan)
	return err
}

// AddPlanIdempotent inserts the plan once per (uid, key): a replay with the same key creates nothing and
// returns the stored plan with replayed=true. The key is saved in the same transaction as the plan.
func (XormStore) AddPlanIdempotent(ctx context.Context, plan *Plan, key string) (*Plan, bool, error) {
	c := coreContext(ctx)

	if key != "" {
		if err := idempotency.ValidateKey(key); err != nil {
			return nil, false, err
		}
	}

	var created *Plan
	id, replayed, err := idempotency.Run(c, plan.Uid, idempotency.ScopeInstallmentPlan, key, func(sess datastore.DatabaseSession) (string, error) {
		planId, err := newId()
		if err != nil {
			return "", err
		}

		now := time.Now().Unix()
		plan.PlanId = planId
		plan.Deleted = false
		plan.CreatedUnixTime = now
		plan.UpdatedUnixTime = now

		if _, err := sess.Insert(plan); err != nil {
			return "", err
		}

		created = plan
		return strconv.FormatInt(planId, 10), nil
	})
	if err != nil {
		return nil, false, err
	}

	if !replayed {
		return created, false, nil
	}

	stored, err := (XormStore{}).GetPlanByStoredId(c, plan.Uid, id)

	return stored, err == nil, err
}

// GetPlanByStoredId returns the plan whose id was stored (as text) with an idempotency key.
func (XormStore) GetPlanByStoredId(ctx context.Context, uid int64, storedId string) (*Plan, error) {
	planId, err := strconv.ParseInt(storedId, 10, 64)
	if err != nil {
		return nil, err
	}

	stored := &Plan{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND plan_id=?", uid, planId).Get(stored)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("idempotent plan not found")
	}

	return stored, nil
}

// ListActivePlans implements Store.
func (XormStore) ListActivePlans(ctx context.Context, uid int64) ([]*Plan, error) {
	c := coreContext(ctx)

	if uid > 0 {
		var plans []*Plan
		err := userDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).OrderBy("plan_id").Find(&plans)
		return plans, err
	}

	var all []*Plan
	for i := 0; i < datastore.Container.UserDataStore.Count(); i++ {
		var plans []*Plan
		if err := datastore.Container.UserDataStore.Get(i).NewSession(c).Where("deleted=?", false).OrderBy("plan_id").Find(&plans); err != nil {
			return nil, err
		}
		all = append(all, plans...)
	}

	return all, nil
}

// CreatedNumbers implements Store.
func (XormStore) CreatedNumbers(ctx context.Context, plan *Plan) ([]int, error) {
	var entries []*Entry
	err := userDB(plan.Uid).NewSession(coreContext(ctx)).Where("uid=? AND plan_id=? AND transaction_id>?", plan.Uid, plan.PlanId, 0).Find(&entries)
	if err != nil {
		return nil, err
	}

	numbers := make([]int, 0, len(entries))
	for _, e := range entries {
		numbers = append(numbers, e.Number)
	}

	return numbers, nil
}

// TransactionIds returns the transactions posted by the installment plans of uid, deleted plans
// included, since what they posted stays.
func (XormStore) TransactionIds(ctx context.Context, uid int64) ([]int64, error) {
	var entries []*Entry
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND transaction_id>?", uid, 0).Find(&entries)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.TransactionId)
	}

	return ids, nil
}

// ClaimEntry implements Store. The unique key (plan_id, number) is the real guard;
// the existence check only avoids a noisy insert error on the common path.
// A claim that never got a transaction (transaction_id = 0) and is older than
// staleClaimAfter is treated as abandoned (crash between claim and link) and is
// taken over, so the installment is not skipped forever.
func (XormStore) ClaimEntry(ctx context.Context, entry *Entry) (bool, error) {
	existing := &Entry{}
	found, err := userDB(entry.Uid).NewSession(coreContext(ctx)).Where("plan_id=? AND number=?", entry.PlanId, entry.Number).Get(existing)
	if err != nil {
		return false, err
	}
	if found {
		if existing.TransactionId != 0 || existing.CreatedUnixTime > entry.CreatedUnixTime-staleClaimAfterSeconds {
			return false, nil
		}
		affected, err := userDB(entry.Uid).NewSession(coreContext(ctx)).
			Where("entry_id=? AND transaction_id=? AND created_unix_time=?", existing.EntryId, 0, existing.CreatedUnixTime).
			Delete(&Entry{})
		if err != nil {
			return false, err
		}
		if affected != 1 {
			return false, nil
		}
	}

	if entry.EntryId, err = newId(); err != nil {
		return false, err
	}

	if _, err := userDB(entry.Uid).NewSession(coreContext(ctx)).Insert(entry); err != nil {
		again, checkErr := userDB(entry.Uid).NewSession(coreContext(ctx)).Where("plan_id=? AND number=?", entry.PlanId, entry.Number).Exist(&Entry{})
		if checkErr == nil && again {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// staleClaimAfterSeconds is how old an unlinked claim must be before another run may take it over.
// It is longer than any single generation run.
const staleClaimAfterSeconds = 30 * 60

// LinkTransaction implements Store.
func (XormStore) LinkTransaction(ctx context.Context, entry *Entry, transactionId int64) error {
	entry.TransactionId = transactionId
	_, err := userDB(entry.Uid).NewSession(coreContext(ctx)).ID(entry.EntryId).Cols("transaction_id").Update(entry)
	return err
}

// ReleaseEntry implements Store.
func (XormStore) ReleaseEntry(ctx context.Context, entry *Entry) error {
	_, err := userDB(entry.Uid).NewSession(coreContext(ctx)).ID(entry.EntryId).Delete(&Entry{})
	return err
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

// PostedEntries returns the installments of a plan that have a transaction, ordered by number.
func (XormStore) PostedEntries(ctx context.Context, uid int64, planId int64) ([]*Entry, error) {
	var entries []*Entry
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND plan_id=? AND transaction_id>?", uid, planId, 0).OrderBy("number").Find(&entries)

	return entries, err
}

// PlanIdsByTransaction maps each transaction posted by an installment plan of uid to its plan,
// deleted plans included.
func (XormStore) PlanIdsByTransaction(ctx context.Context, uid int64) (map[int64]int64, error) {
	var entries []*Entry
	if err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND transaction_id>?", uid, 0).Find(&entries); err != nil {
		return nil, err
	}

	plans := make(map[int64]int64, len(entries))
	for _, e := range entries {
		plans[e.TransactionId] = e.PlanId
	}

	return plans, nil
}
