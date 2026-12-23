package company

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const pageCount = 1000

type markedAccount struct {
	Uid             int64
	AccountId       int64
	CreatedUnixTime int64
}

// TableName returns the table of the marks.
func (markedAccount) TableName() string { return "finance_company_account" }

func coreContext(ctx context.Context) core.Context {
	if c, ok := ctx.(core.Context); ok {
		return c
	}

	return core.NewNullContext()
}

func userDB(uid int64) datastore.Database {
	return datastore.Container.UserDataStore.Choose(uid)
}

// XormStore stores the marks in the base's user data database.
type XormStore struct{}

// ListMarked implements Store.
func (XormStore) ListMarked(ctx context.Context, uid int64) ([]int64, error) {
	var rows []*markedAccount
	if err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=?", uid).Find(&rows); err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.AccountId)
	}

	return ids, nil
}

// Mark implements Store.
func (XormStore) Mark(ctx context.Context, uid, accountId int64) error {
	found, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Exist(&markedAccount{})
	if err != nil || found {
		return err
	}

	_, err = userDB(uid).NewSession(coreContext(ctx)).Insert(&markedAccount{Uid: uid, AccountId: accountId, CreatedUnixTime: time.Now().Unix()})
	return err
}

// Unmark implements Store.
func (XormStore) Unmark(ctx context.Context, uid, accountId int64) error {
	_, err := userDB(uid).NewSession(coreContext(ctx)).Where("uid=? AND account_id=?", uid, accountId).Delete(&markedAccount{})
	return err
}

// BaseAccounts reads the accounts through the base service.
type BaseAccounts struct{}

// ListAccounts implements Accounts.
func (BaseAccounts) ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error) {
	return services.Accounts.GetAllAccountsByUid(coreContext(ctx), uid)
}

// Default wires the service to the base.
var Default = &Service{Store: XormStore{}, Accounts: BaseAccounts{}}

// Payment is money the company moved to a personal account.
type Payment struct {
	AccountId int64 // the account that received it
	Amount    int64 // in the currency of that account
	UnixTime  int64
	UtcOffset int16
}

// Payments returns the transfers from company accounts to personal ones in [start, end].
func (s *Service) Payments(ctx context.Context, uid int64, companyIds []int64, start, end int64, tagFilters []*models.TransactionTagFilter) ([]Payment, error) {
	if len(companyIds) == 0 {
		return nil, nil
	}

	transfers, err := services.Transactions.GetAllSpecifiedTransactions(coreContext(ctx), uid, utils.GetMaxTransactionTimeFromUnixTime(end), utils.GetMinTransactionTimeFromUnixTime(start),
		models.TRANSACTION_TYPE_TRANSFER, nil, nil, tagFilters, false, "", "", core.MATCH_MODE_DEFAULT, false, pageCount, true)
	if err != nil {
		return nil, err
	}

	isCompany := ToSet(companyIds)
	var result []Payment
	for _, t := range transfers {
		if t.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT && IsPay(isCompany, t.AccountId, t.RelatedAccountId) {
			result = append(result, Payment{AccountId: t.RelatedAccountId, Amount: t.RelatedAccountAmount, UnixTime: utils.GetUnixTimeFromTransactionTime(t.TransactionTime), UtcOffset: t.TimezoneUtcOffset})
		}
	}

	return result, nil
}
