package forecast

import (
	"context"
	"errors"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

type savingTarget struct {
	Uid             int64 `xorm:"PK"`
	Amount          int64
	UpdatedUnixTime int64
}

// TableName returns the table of the targets.
func (savingTarget) TableName() string { return "finance_saving_target" }

// XormTargets keeps the targets in the base's user data database.
type XormTargets struct{}

// SavingTarget implements Targets.
func (XormTargets) SavingTarget(ctx context.Context, uid int64) (int64, error) {
	row := &savingTarget{}
	found, err := datastore.Container.UserDataStore.Choose(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Get(row)
	if err != nil || !found {
		return 0, err
	}

	return row.Amount, nil
}

// SetSavingTarget implements Targets.
func (XormTargets) SetSavingTarget(ctx context.Context, uid, amount int64) error {
	return datastore.Container.UserDataStore.Choose(uid).DoTransaction(coreContext(ctx), func(sess datastore.DatabaseSession) error {
		if _, err := sess.Exec("DELETE FROM finance_saving_target WHERE uid=?", uid); err != nil {
			return err
		}

		_, err := sess.Insert(&savingTarget{Uid: uid, Amount: amount, UpdatedUnixTime: time.Now().Unix()})
		return err
	})
}

// SetSavingTargetRequest is the body of saving-target.json. Amount is in centavos; 0 removes it.
type SetSavingTargetRequest struct {
	Amount int64 `json:"amount" binding:"min=0"`
}

// SetSavingTargetHandler sets what the current user wants to save every month.
func SetSavingTargetHandler(c *core.WebContext) (any, *errs.Error) {
	var req SetSavingTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	if req.Amount > MaxSavingTarget {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errors.New("forecast: saving target is too big"))
	}

	uid := c.GetCurrentUid()
	if err := Default.Targets.SetSavingTarget(c, uid, req.Amount); err != nil {
		log.Errorf(c, "[forecast.SetSavingTargetHandler] %s", err.Error())
		return nil, errs.ErrOperationFailed
	}

	audit.RecordId(c, uid, audit.EntitySavingTarget, uid, audit.ActionUpdate, map[string]any{"amount": req.Amount})

	return true, nil
}
