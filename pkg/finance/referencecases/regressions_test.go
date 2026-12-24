package referencecases

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/networth"
	"github.com/mayswind/ezbookkeeping/pkg/finance/schedules"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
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

// A scheduled transaction whose time passed with the server off is created later, only once, and
// never for a date before the schedule was saved.
func TestScheduledTransactionMissedWithTheServerOffIsCreatedOnce(t *testing.T) {
	b := newBase(t, "")
	u := b.user("carga04")
	checking := b.account(u.Uid, "Conta Fictícia", false, 0)
	salary := b.category(u.Uid, models.CATEGORY_TYPE_INCOME, "Salário")

	template := &models.TransactionTemplate{
		Uid: u.Uid, TemplateType: models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE, Name: "Salário",
		Type: models.TRANSACTION_TYPE_INCOME, CategoryId: salary.CategoryId, AccountId: checking.AccountId,
		ScheduledFrequencyType: models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY, ScheduledFrequency: "1",
		ScheduledAt: 12 * 60, ScheduledTimezoneUtcOffset: brtOffset, Amount: 400000,
	}
	if err := services.TransactionTemplates.CreateTemplate(b.c, template); err != nil {
		t.Fatal(err)
	}
	services.ScheduledTransactionHookInstance = &schedules.Hook{Store: schedules.XormStore{}}

	// The server comes back 70 days after the schedule was saved.
	saved := time.Unix(template.CreatedUnixTime, 0).UTC()
	now := saved.AddDate(0, 0, 70)
	missed := int64(0)
	for d := saved; d.Before(now.AddDate(0, 0, -1)); d = d.AddDate(0, 0, 1) {
		if next := d.AddDate(0, 0, 1); next.Day() == 1 {
			missed++
		}
	}

	for range 2 {
		if err := services.Transactions.CatchUpScheduledTransactions(b.c, now.Unix()); err != nil {
			t.Fatal(err)
		}
	}

	if got := b.balance(u.Uid, checking.AccountId); got != missed*400000 || missed < 2 {
		t.Errorf("balance %d, want %d salaries of 400000", got, missed)
	}
}

// Money spent for someone else left the account, so net worth must walk back through it too.
func TestNetWorthHistoryCountsThirdPartySpending(t *testing.T) {
	b := newBase(t, "")
	u := b.user("patrimonio01")
	checking := b.account(u.Uid, "Conta Fictícia", false, 100000)
	food := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")

	tag := &models.TransactionTag{Uid: u.Uid, Name: thirdparty.TagName}
	if err := services.TransactionTags.CreateTag(b.c, tag); err != nil {
		t.Fatal(err)
	}
	spent := &models.Transaction{
		Uid: u.Uid, Type: models.TRANSACTION_DB_TYPE_EXPENSE, AccountId: checking.AccountId, CategoryId: food.CategoryId,
		Amount: 45990, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(day(2026, time.February, 10).Unix()), TimezoneUtcOffset: brtOffset,
	}
	if err := services.Transactions.CreateTransaction(b.c, spent, []int64{tag.TagId}, nil); err != nil {
		t.Fatal(err)
	}

	got, err := networth.Default.Summary(b.ctx, u.Uid, 4, day(2026, time.March, 15), brt)
	if err != nil {
		t.Fatal(err)
	}

	want := map[time.Month]int64{time.January: 100000, time.February: 54010, time.March: 54010}
	if len(got.History) != len(want) {
		t.Fatalf("history = %+v", got.History)
	}
	for _, point := range got.History {
		if point.NetWorth != want[time.Month(point.Month)] {
			t.Fatalf("history = %+v", got.History)
		}
	}
}
