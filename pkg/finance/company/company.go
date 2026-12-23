// Package company keeps which accounts belong to the user's company. Their money is not the
// user's: it is left out of the personal numbers (safe to spend, projection, limits, month
// totals) until it is transferred to a personal account, which counts as income (pro-labore).
// The accounts, their balances and their entries stay as they are everywhere else.
package company

import (
	"context"
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// Store persists the marks.
type Store interface {
	// ListMarked returns the marked account ids of uid.
	ListMarked(ctx context.Context, uid int64) ([]int64, error)
	// Mark marks an account; marking twice changes nothing.
	Mark(ctx context.Context, uid, accountId int64) error
	// Unmark removes the mark; removing a missing one changes nothing.
	Unmark(ctx context.Context, uid, accountId int64) error
}

// Accounts reads the user's base accounts.
type Accounts interface {
	ListAccounts(ctx context.Context, uid int64) ([]*models.Account, error)
}

// Service holds the company rules.
type Service struct {
	Store    Store
	Accounts Accounts
}

// AccountIds returns every company account of uid: the marked ones and their sub accounts.
func (s *Service) AccountIds(ctx context.Context, uid int64) ([]int64, error) {
	marked, err := s.Store.ListMarked(ctx, uid)
	if err != nil || len(marked) == 0 {
		return nil, err
	}

	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}

	return Expand(accounts, marked), nil
}

// Expand returns the marked accounts that still exist and their sub accounts, sorted.
func Expand(accounts []*models.Account, marked []int64) []int64 {
	isMarked := make(map[int64]bool, len(marked))
	for _, id := range marked {
		isMarked[id] = true
	}

	var result []int64
	for _, a := range accounts {
		if !a.Deleted && (isMarked[a.AccountId] || isMarked[a.ParentAccountId]) {
			result = append(result, a.AccountId)
		}
	}

	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })

	return result
}

// Set marks or unmarks a top level account of uid.
func (s *Service) Set(ctx context.Context, uid, accountId int64, isCompany bool) error {
	accounts, err := s.Accounts.ListAccounts(ctx, uid)
	if err != nil {
		return err
	}

	for _, a := range accounts {
		if a.AccountId == accountId && !a.Deleted && a.ParentAccountId == models.LevelOneAccountParentId {
			if isCompany {
				return s.Store.Mark(ctx, uid, accountId)
			}

			return s.Store.Unmark(ctx, uid, accountId)
		}
	}

	return errs.ErrAccountNotFound
}

// IsPay tells whether a transfer is the company paying the user.
func IsPay(isCompany map[int64]bool, sourceAccountId, destinationAccountId int64) bool {
	return isCompany[sourceAccountId] && !isCompany[destinationAccountId]
}

// ToSet turns ids into a set for lookups.
func ToSet(ids []int64) map[int64]bool {
	result := make(map[int64]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}

	return result
}
