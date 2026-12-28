package goals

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

// XormStore stores goals and contributions in the base's user data database.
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

// goalColumns are the columns written by UpdateGoal.
var goalColumns = []string{"name", "icon", "color", "target_amount", "initial_amount", "target_unix_time", "account_id", "whole_jar", "linked_amount", "linked_unix_time", "status", "display_order", "updated_unix_time"}

// ListGoals implements Store.
func (XormStore) ListGoals(ctx context.Context, uid int64) ([]*Goal, error) {
	var goals []*Goal
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND deleted=?", uid, false).OrderBy("display_order, goal_id").Find(&goals)
	return goals, err
}

// GetGoal implements Store.
func (XormStore) GetGoal(ctx context.Context, uid int64, goalId int64) (*Goal, error) {
	goal := &Goal{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND goal_id=? AND deleted=?", uid, goalId, false).Get(goal)
	if err != nil || !found {
		return nil, err
	}

	return goal, nil
}

// AddGoal implements Store.
func (XormStore) AddGoal(ctx context.Context, goal *Goal) error {
	id, err := newId()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	goal.GoalId = id
	goal.Deleted = false
	goal.CreatedUnixTime = now
	goal.UpdatedUnixTime = now

	_, err = userDB(goal.Uid).NewSession(coreContext(ctx)).Insert(goal)
	return err
}

// UpdateGoal implements Store.
func (XormStore) UpdateGoal(ctx context.Context, goal *Goal) error {
	goal.UpdatedUnixTime = time.Now().Unix()
	_, err := userDB(goal.Uid).NewSession(coreContext(ctx)).Cols(goalColumns...).Where("uid=? AND goal_id=? AND deleted=?", goal.Uid, goal.GoalId, false).Update(goal)
	return err
}

// DeleteGoal implements Store.
func (XormStore) DeleteGoal(ctx context.Context, uid int64, goalId int64, now int64) error {
	return userDB(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		update := &Goal{Deleted: true, DeletedUnixTime: now, UpdatedUnixTime: now}
		if _, err := sess.Cols("deleted", "deleted_unix_time", "updated_unix_time").Where("uid=? AND goal_id=? AND deleted=?", uid, goalId, false).Update(update); err != nil {
			return err
		}

		_, err := sess.Where("uid=? AND goal_id=?", uid, goalId).Delete(&Contribution{})
		return err
	})
}

// ListAllContributions implements Store.
func (XormStore) ListAllContributions(ctx context.Context, uid int64) ([]*Contribution, error) {
	var contributions []*Contribution
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&contributions)
	return contributions, err
}

// ContributionSums returns the sum of the contributions per goal.
func (x XormStore) ContributionSums(ctx context.Context, uid int64) (map[int64]int64, error) {
	contributions, err := x.ListAllContributions(ctx, uid)
	if err != nil {
		return nil, err
	}

	return SumByGoal(contributions), nil
}

// AddGoalKeyed implements Store.
func (XormStore) AddGoalKeyed(ctx context.Context, goal *Goal, key string) (int64, bool, error) {
	id, err := newId()
	if err != nil {
		return 0, false, err
	}

	now := time.Now().Unix()
	goal.GoalId, goal.Deleted, goal.CreatedUnixTime, goal.UpdatedUnixTime = id, false, now, now

	return keyed(ctx, goal.Uid, idempotency.ScopeGoalWithJar, key, id, goal)
}

// AddContributionKeyed implements Store.
func (XormStore) AddContributionKeyed(ctx context.Context, c *Contribution, scope, key string) (int64, bool, error) {
	id, err := newId()
	if err != nil {
		return 0, false, err
	}
	c.ContributionId, c.CreatedUnixTime = id, time.Now().Unix()

	return keyed(ctx, c.Uid, scope, key, id, c)
}

func keyed(ctx context.Context, uid int64, scope, key string, id int64, row any) (int64, bool, error) {
	stored, replayed, err := idempotency.Run(coreContext(ctx), uid, scope, key, func(sess datastore.DatabaseSession) (string, error) {
		_, err := sess.Insert(row)
		return strconv.FormatInt(id, 10), err
	})
	if err != nil {
		return 0, false, err
	}

	storedId, err := strconv.ParseInt(stored, 10, 64)
	return storedId, replayed, err
}

// Replayed implements Store.
func (XormStore) Replayed(ctx context.Context, uid int64, scope, key string) (int64, bool, error) {
	stored, found, err := idempotency.Lookup(coreContext(ctx), uid, scope, key)
	if err != nil || !found {
		return 0, false, err
	}

	id, err := strconv.ParseInt(stored, 10, 64)
	return id, true, err
}

// LastContributionTimes implements Store.
func (XormStore) LastContributionTimes(ctx context.Context, uid int64) (map[int64]int64, error) {
	var contributions []*Contribution
	if err := userDB(uid).NewSession(coreContext(ctx)).Cols("goal_id", "created_unix_time").Where("uid=?", uid).Find(&contributions); err != nil {
		return nil, err
	}

	result := make(map[int64]int64)
	for _, c := range contributions {
		if c.CreatedUnixTime > result[c.GoalId] {
			result[c.GoalId] = c.CreatedUnixTime
		}
	}

	return result, nil
}

// ListContributions implements Store.
func (XormStore) ListContributions(ctx context.Context, uid int64, goalId int64) ([]*Contribution, error) {
	var contributions []*Contribution
	err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND goal_id=?", uid, goalId).OrderBy("created_unix_time DESC").Find(&contributions)
	return contributions, err
}

// GetContribution implements Store.
func (XormStore) GetContribution(ctx context.Context, uid int64, contributionId int64) (*Contribution, error) {
	c := &Contribution{}
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND contribution_id=?", uid, contributionId).Get(c)
	if err != nil || !found {
		return nil, err
	}

	return c, nil
}

// AddContribution implements Store. The unique key (uid, transaction_id) is the real guard;
// the existence check only turns the common case into a clear error.
func (XormStore) AddContribution(ctx context.Context, c *Contribution) error {
	if c.TransactionId > 0 {
		exists, err := userDB(c.Uid).NewSession(coreContext(ctx)).Where("uid=? AND transaction_id=?", c.Uid, c.TransactionId).Exist(&Contribution{})
		if err != nil {
			return err
		}
		if exists {
			return ErrTransactionAlreadyInGoal
		}
	}

	id, err := newId()
	if err != nil {
		return err
	}
	c.ContributionId = id
	c.CreatedUnixTime = time.Now().Unix()

	if _, err := userDB(c.Uid).NewSession(coreContext(ctx)).Insert(c); err != nil {
		if c.TransactionId <= 0 {
			return err
		}
		again, checkErr := userDB(c.Uid).NewSession(coreContext(ctx)).Where("uid=? AND transaction_id=?", c.Uid, c.TransactionId).Exist(&Contribution{})
		if checkErr == nil && again {
			return ErrTransactionAlreadyInGoal
		}
		return err
	}

	return nil
}

// DeleteContribution implements Store.
func (XormStore) DeleteContribution(ctx context.Context, uid int64, contributionId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND contribution_id=?", uid, contributionId).Delete(&Contribution{})
	return err
}

// MoveContributions implements Store.
func (XormStore) MoveContributions(ctx context.Context, uid int64, contributionIds []int64, accountId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).In("contribution_id", contributionIds).
		Cols("account_id").Update(&Contribution{AccountId: accountId})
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
