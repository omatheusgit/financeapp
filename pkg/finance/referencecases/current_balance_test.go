package referencecases

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/currentbalance"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

func TestCurrentBalanceSetsOpeningBalance(t *testing.T) {
	b := newBase(t, "")
	uid := b.user("currentbalance").Uid
	food := b.category(uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")

	now := time.Now().In(brt)
	cutoff := currentbalance.EndOfToday(now)
	past := now.AddDate(0, 0, -3)
	future := now.AddDate(0, 0, 10)

	set := func(accountId, target int64) int64 {
		t.Helper()
		delta, err := services.Transactions.SetBalanceAt(b.c, uid, accountId, target, cutoff, brt)
		if err != nil {
			t.Fatalf("set balance: %v", err)
		}
		return delta
	}
	openings := func(accountId int64) []*models.Transaction {
		t.Helper()
		list, err := services.Transactions.GetAllSpecifiedTransactions(b.c, uid, 0, 0, models.TRANSACTION_TYPE_MODIFY_BALANCE, nil, []int64{accountId}, nil, false, "", "", 0, false, 50, false)
		if err != nil {
			t.Fatalf("openings: %v", err)
		}
		return list
	}

	// An account that started empty and already has an expense and a future one.
	empty := b.account(uid, "Sem saldo inicial", false, 0)
	b.expense(uid, empty.AccountId, food.CategoryId, 3000, past, "mercado")
	b.expense(uid, empty.AccountId, food.CategoryId, 5000, future, "agendado")

	assert.Equal(t, int64(13000), set(empty.AccountId, 10000))
	assert.Equal(t, int64(5000), b.balance(uid, empty.AccountId), "today 100.00, less the future 50.00")

	list := openings(empty.AccountId)
	if assert.Len(t, list, 1) {
		assert.Equal(t, int64(13000), list[0].Amount)
		assert.Equal(t, int64(13000), list[0].RelatedAccountAmount)
		assert.Less(t, utils.GetUnixTimeFromTransactionTime(list[0].TransactionTime), past.Unix())
	}

	// Informing it again changes the same opening balance; the same value changes nothing.
	assert.Equal(t, int64(-12000), set(empty.AccountId, -2000))
	assert.Equal(t, int64(0), set(empty.AccountId, -2000))
	list = openings(empty.AccountId)
	if assert.Len(t, list, 1) {
		assert.Equal(t, int64(1000), list[0].Amount)
		assert.Equal(t, int64(1000), list[0].RelatedAccountAmount)
	}
	assert.Equal(t, int64(-7000), b.balance(uid, empty.AccountId))

	// An account with an opening balance and no other transaction.
	opened := b.account(uid, "Com saldo inicial", false, 7000)
	assert.Equal(t, int64(500), set(opened.AccountId, 7500))
	assert.Equal(t, int64(7500), b.balance(uid, opened.AccountId))
	assert.Len(t, openings(opened.AccountId), 1)

	// Two empty accounts get their opening balances in the same second.
	first := b.account(uid, "Vazia 1", false, 0)
	second := b.account(uid, "Vazia 2", false, 0)
	set(first.AccountId, 100)
	set(second.AccountId, 200)
	assert.Equal(t, int64(100), b.balance(uid, first.AccountId))
	assert.Equal(t, int64(200), b.balance(uid, second.AccountId))

	// Another user cannot touch the account.
	other := b.user("currentbalanceother").Uid
	_, err := services.Transactions.SetBalanceAt(b.c, other, first.AccountId, 1, cutoff, brt)
	assert.Equal(t, errs.ErrAccountNotFound, err)

	// Cards and savings boxes are not offered.
	card := b.account(uid, "Cartao", true, 0)
	assert.False(t, currentbalance.Eligible(card, nil))
	assert.False(t, currentbalance.Eligible(first, map[int64]bool{first.AccountId: true}))
	assert.True(t, currentbalance.Eligible(first, nil))
}
