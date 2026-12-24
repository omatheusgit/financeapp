package services

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// financeapp: "how much is in this account today". The user informs the real balance and the
// opening balance (the balance modification transaction) absorbs the difference, so nothing that
// was already recorded changes. Lives here because it must write the account balance and the
// opening row in the same database transaction.

// GetBalanceAt returns the balance of the account without the transactions after cutoffUnixTime.
func (s *TransactionService) GetBalanceAt(c core.Context, uid int64, account *models.Account, cutoffUnixTime int64) (int64, error) {
	var balance int64

	err := s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		var err error
		balance, err = s.balanceAt(sess, account, cutoffUnixTime)
		return err
	})

	return balance, err
}

func (s *TransactionService) balanceAt(sess datastore.DatabaseSession, account *models.Account, cutoffUnixTime int64) (int64, error) {
	var later []*models.Transaction

	err := sess.Cols("type", "amount").Where("uid=? AND deleted=? AND account_id=? AND transaction_time>?", account.Uid, false, account.AccountId, utils.GetMaxTransactionTimeFromUnixTime(cutoffUnixTime)).Find(&later)
	if err != nil {
		return 0, err
	}

	balance := account.Balance

	for _, transaction := range later {
		var ok = true

		switch transaction.Type {
		case models.TRANSACTION_DB_TYPE_INCOME, models.TRANSACTION_DB_TYPE_TRANSFER_IN:
			balance, ok = utils.SubtractInt64(balance, transaction.Amount)
		case models.TRANSACTION_DB_TYPE_EXPENSE, models.TRANSACTION_DB_TYPE_TRANSFER_OUT:
			balance, ok = utils.AddInt64(balance, transaction.Amount)
		}

		if !ok {
			return 0, errs.ErrAccountBalanceOverflow
		}
	}

	return balance, nil
}

// SetBalanceAt changes the opening balance of the account so that its balance at cutoffUnixTime
// is target, creating the opening balance when the account has none. It returns the difference
// applied, 0 when the balance already was target.
func (s *TransactionService) SetBalanceAt(c core.Context, uid, accountId, target, cutoffUnixTime int64, clientTimezone *time.Location) (int64, error) {
	transactionId := s.GenerateUuid(uuid.UUID_TYPE_TRANSACTION)

	if transactionId < 1 {
		return 0, errs.ErrSystemIsBusy
	}

	var delta int64
	now := time.Now()

	err := s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		account := &models.Account{}
		has, err := sess.ID(accountId).Where("uid=? AND deleted=?", uid, false).Get(account)

		if err != nil {
			return err
		} else if !has {
			return errs.ErrAccountNotFound
		} else if account.Hidden {
			return errs.ErrCannotModifyTransactionInHiddenAccount
		} else if account.Type != models.ACCOUNT_TYPE_SINGLE_ACCOUNT {
			return errs.ErrCannotAddTransactionToParentAccount
		}

		current, err := s.balanceAt(sess, account, cutoffUnixTime)

		if err != nil {
			return err
		}

		var ok bool
		delta, ok = utils.SubtractInt64(target, current)

		if !ok {
			return errs.ErrAccountBalanceOverflow
		} else if delta == 0 {
			return nil
		}

		opening := &models.Transaction{}
		has, err = sess.Where("uid=? AND deleted=? AND account_id=? AND type=?", uid, false, accountId, models.TRANSACTION_DB_TYPE_MODIFY_BALANCE).Get(opening)

		if err != nil {
			return err
		}

		if has {
			amount, amountOk := utils.AddInt64(opening.Amount, delta)
			relatedAmount, relatedOk := utils.AddInt64(opening.RelatedAccountAmount, delta)

			if !amountOk || !relatedOk {
				return errs.ErrAccountBalanceOverflow
			}

			opening.Amount = amount
			opening.RelatedAccountAmount = relatedAmount
			opening.UpdatedUnixTime = now.Unix()
			updatedRows, err := sess.ID(opening.TransactionId).Cols("amount", "related_account_amount", "updated_unix_time").Where("uid=? AND deleted=?", uid, false).Update(opening)

			if err != nil {
				return err
			} else if updatedRows < 1 {
				return errs.ErrTransactionNotFound
			}
		} else {
			openingTime, err := s.newOpeningBalanceTime(sess, uid, accountId, now.In(clientTimezone))

			if err != nil {
				return err
			}

			// Another account may already use this second: take the next free position in it.
			last := &models.Transaction{}
			has, err = sess.Where("uid=? AND transaction_time>=? AND transaction_time<=?", uid, utils.GetMinTransactionTimeFromUnixTime(openingTime), utils.GetMaxTransactionTimeFromUnixTime(openingTime)).OrderBy("transaction_time desc").Limit(1).Get(last)

			if err != nil {
				return err
			}

			transactionTime := utils.GetMinTransactionTimeFromUnixTime(openingTime)

			if has {
				if last.TransactionTime >= utils.GetMaxTransactionTimeFromUnixTime(openingTime) {
					return errs.ErrTooMuchTransactionInOneSecond
				}

				transactionTime = last.TransactionTime + 1
			}

			createdRows, err := sess.Insert(&models.Transaction{
				TransactionId:        transactionId,
				Uid:                  uid,
				Type:                 models.TRANSACTION_DB_TYPE_MODIFY_BALANCE,
				TransactionTime:      transactionTime,
				TimezoneUtcOffset:    utils.GetTimezoneOffsetMinutes(openingTime, clientTimezone),
				AccountId:            accountId,
				Amount:               delta,
				RelatedAccountId:     accountId,
				RelatedAccountAmount: delta,
				CreatedUnixTime:      now.Unix(),
				UpdatedUnixTime:      now.Unix(),
			})

			if err != nil {
				return err
			} else if createdRows < 1 {
				return errs.ErrDatabaseOperationFailed
			}
		}

		account.UpdatedUnixTime = now.Unix()
		updatedRows, err := s.updateAccountBalance(sess, account, delta)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrDatabaseOperationFailed
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	if delta != 0 {
		_ = s.accountsChanged(c, uid, nil, accountId)
	}

	return delta, nil
}

// newOpeningBalanceTime is noon of the first day of the previous month (the same date new accounts
// get), or one second before the oldest transaction of the account when that is earlier.
func (s *TransactionService) newOpeningBalanceTime(sess datastore.DatabaseSession, uid, accountId int64, now time.Time) (int64, error) {
	openingTime := time.Date(now.Year(), now.Month()-1, 1, 12, 0, 0, 0, now.Location()).Unix()

	oldest := &models.Transaction{}
	has, err := sess.Where("uid=? AND deleted=? AND account_id=?", uid, false, accountId).OrderBy("transaction_time asc").Limit(1).Get(oldest)

	if err != nil {
		return 0, err
	}

	if has && utils.GetUnixTimeFromTransactionTime(oldest.TransactionTime) <= openingTime {
		openingTime = utils.GetUnixTimeFromTransactionTime(oldest.TransactionTime) - 1
	}

	return openingTime, nil
}
