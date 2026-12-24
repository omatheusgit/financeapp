package referencecases

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/userdata"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Regressions found by the load test (docs/runbooks/carga.md).

// A transfer takes two places in its second: it must be saved when only the first one is free.
func TestTransferWhenOnlyTheFirstPlaceOfTheSecondIsFree(t *testing.T) {
	b := newBase(t, "")
	u := b.user("carga01")
	checking := b.account(u.Uid, "Conta Fictícia", false, 100000)
	savings := b.account(u.Uid, "Reserva Fictícia", false, 0)
	food := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")
	move := b.category(u.Uid, models.CATEGORY_TYPE_TRANSFER, "Aporte")

	when := day(2027, time.March, 10)
	first := b.expense(u.Uid, checking.AccountId, food.CategoryId, 100, when, "primeiro")
	b.expense(u.Uid, checking.AccountId, food.CategoryId, 100, when, "segundo")
	if err := services.Transactions.DeleteTransaction(b.c, u.Uid, first.TransactionId); err != nil {
		t.Fatal(err)
	}
	// A deleted entry keeps its place, so free it as an edit of its date would.
	b.freePlace(u.Uid, first.TransactionId)

	transfer := b.create(&models.Transaction{
		Uid: u.Uid, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, AccountId: checking.AccountId,
		RelatedAccountId: savings.AccountId, CategoryId: move.CategoryId, Amount: 5000, RelatedAccountAmount: 5000,
		TransactionTime: utils.GetMinTransactionTimeFromUnixTime(when.Unix()), TimezoneUtcOffset: brtOffset,
	})

	if got := utils.GetUnixTimeFromTransactionTime(transfer.TransactionTime); got != when.Unix() {
		t.Errorf("transfer at %d, want %d", got, when.Unix())
	}
	if got := b.balance(u.Uid, checking.AccountId); got != 94900 {
		t.Errorf("checking balance %d, want 94900", got)
	}
	if got := b.balance(u.Uid, savings.AccountId); got != 5000 {
		t.Errorf("savings balance %d, want 5000", got)
	}
}

// "Clear all data" erases the finance data of that user only.
func TestPurgeErasesTheFinanceDataOfOneUser(t *testing.T) {
	b := newBase(t, "")
	one, two := b.user("carga02"), b.user("carga03")

	for _, u := range []*models.User{one, two} {
		card := b.account(u.Uid, "Cartão Fictício", true, 0)
		if _, e := cards.Default.SaveSettings(b.ctx, u.Uid, card.AccountId, 3, 10); e != nil {
			t.Fatal(e)
		}
	}

	if err := userdata.Purge(b.c, one.Uid); err != nil {
		t.Fatal(err)
	}

	for uid, want := range map[int64]int{one.Uid: 0, two.Uid: 1} {
		left, err := cards.Default.Store.ListSettings(b.ctx, uid)
		if err != nil {
			t.Fatal(err)
		}
		if len(left) != want {
			t.Errorf("user %d has %d card settings, want %d", uid, len(left), want)
		}
	}
}
