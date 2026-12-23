package referencecases

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// A statement informed by its total only, through the real base: the card owes the total, what is
// detailed later comes out of it and paying it is still a transfer.
func TestStatementInformedByTotal(t *testing.T) {
	b := newBase(t, filepath.Join(t.TempDir(), "declared.db"))
	u := b.user("declared")
	card := b.account(u.Uid, "Cartão", true, 0).AccountId
	checking := b.account(u.Uid, "Conta", false, 500000).AccountId
	food := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado").CategoryId
	b.category(u.Uid, models.CATEGORY_TYPE_TRANSFER, "Fatura do Cartão de Crédito")

	svc := &cards.Service{Store: cards.XormStore{}, Accounts: cards.BaseAccounts{}, Ledger: cards.BaseLedger{}, Transfers: cards.BaseTransfers{}, Declared: cards.BaseDeclared{}}
	previous := cards.Default
	cards.Default = svc
	t.Cleanup(func() { cards.Default = previous })

	if _, e := svc.SaveSettings(b.ctx, u.Uid, card, 25, 5); e != nil {
		t.Fatal(e)
	}

	now := time.Date(2027, time.January, 2, 12, 0, 0, 0, brt)
	set := func(total int64) *cards.StatementView {
		t.Helper()
		view, e := svc.SetTotal(b.ctx, u.Uid, card, 2027, 1, total, now, brt)
		if e != nil {
			t.Fatal(e)
		}
		return view
	}
	view := func() *cards.StatementView {
		t.Helper()
		return statement(t, b, u.Uid, card, 2027, 1, now)
	}
	declared := func() []*models.Transaction {
		t.Helper()
		all, err := services.Transactions.GetAllSpecifiedTransactions(b.c, u.Uid, 1<<62, 0, models.TRANSACTION_TYPE_EXPENSE, nil, []int64{card}, nil, false, "", "fatura", 0, false, 100, true)
		if err != nil {
			t.Fatal(err)
		}
		return all
	}
	expect := func(step string, amount, total, balance int64) {
		t.Helper()
		v := view()
		if v.Amount != amount || v.DeclaredTotal != total || b.balance(u.Uid, card) != balance {
			t.Fatalf("%s: amount %d total %d balance %d, want %d %d %d", step, v.Amount, v.DeclaredTotal, b.balance(u.Uid, card), amount, total, balance)
		}
	}

	set(123456)
	expect("informed", 123456, 123456, -123456)
	if d := declared(); len(d) != 1 || d[0].Comment != "Fatura sem detalhes 01/2027" ||
		!time.Unix(utils.GetUnixTimeFromTransactionTime(d[0].TransactionTime), 0).In(brt).Equal(time.Date(2026, time.December, 25, 12, 0, 0, 0, brt)) {
		t.Fatalf("declared = %+v", d)
	}

	set(100000)
	expect("corrected", 100000, 100000, -100000)

	purchase := b.expense(u.Uid, card, food, 30000, day(2026, time.December, 10), "Compra").TransactionId
	expect("detailed purchase comes out of the total", 100000, 100000, -100000)
	if d := declared(); len(d) != 1 || d[0].Amount != 70000 {
		t.Fatalf("declared = %+v", d)
	}

	bigger := b.expense(u.Uid, card, food, 90000, day(2026, time.December, 11), "Compra grande").TransactionId
	expect("purchases above the total", 120000, 100000, -120000)
	if len(declared()) != 0 {
		t.Fatal("the part not detailed should be gone")
	}

	if err := services.Transactions.DeleteTransaction(b.c, u.Uid, bigger); err != nil {
		t.Fatal(err)
	}
	if err := services.Transactions.DeleteTransaction(b.c, u.Uid, purchase); err != nil {
		t.Fatal(err)
	}
	expect("purchases removed", 100000, 100000, -100000)

	if _, e := svc.MarkPaid(b.ctx, u.Uid, cards.MarkPaidRequest{AccountId: card, Year: 2027, Month: 1, PaidAmount: 100000, PaidUnixTime: now.Unix(), CreateTransfer: true, SourceAccountId: checking}, now, brt); e != nil {
		t.Fatal(e)
	}
	expect("paid", 100000, 100000, 0)
	if b.balance(u.Uid, checking) != 400000 || len(declared()) != 1 {
		t.Fatalf("checking = %d, declared = %d", b.balance(u.Uid, checking), len(declared()))
	}
	if _, e := svc.SetTotal(b.ctx, u.Uid, card, 2027, 1, 5, now, brt); e == nil {
		t.Fatal("changing a paid statement should fail")
	}
	if _, e := svc.Unmark(b.ctx, u.Uid, card, 2027, 1, now, brt); e != nil {
		t.Fatal(e)
	}

	edited := *declared()[0]
	edited.Amount = 80000
	if err := services.Transactions.ModifyTransaction(b.c, &edited, false, 0, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	expect("editing the entry changes the total", 80000, 80000, -80000)

	// Closing on day 20 leaves the 25th out of the statement: the entry moves with it.
	if _, e := svc.SaveSettings(b.ctx, u.Uid, card, 20, 5); e != nil {
		t.Fatal(e)
	}
	expect("closing day changed", 80000, 80000, -80000)

	if err := services.Transactions.DeleteTransaction(b.c, u.Uid, declared()[0].TransactionId); err != nil {
		t.Fatal(err)
	}
	expect("deleting the entry removes the total", 0, 0, 0)

	set(5000)
	set(0)
	expect("total removed", 0, 0, 0)

	// A card created owing money is flagged, so the debt is not informed again on top of it.
	old := b.account(u.Uid, "Cartão antigo", true, -70000).AccountId
	list, err := svc.ListCards(b.ctx, u.Uid, 2027, 1, now, brt)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		want := int64(0)
		if c.AccountId == old {
			want = 70000
		}
		if c.OpeningDebt != want || (want > 0) != (c.OpeningTransactionId > 0) {
			t.Fatalf("card %s: opening debt %d, id %d, want %d", c.Name, c.OpeningDebt, c.OpeningTransactionId, want)
		}
	}
}
