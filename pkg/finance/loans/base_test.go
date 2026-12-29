package loans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

var brt = time.FixedZone("brt", -3*3600)

func at(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 12, 0, 0, 0, brt)
}

type base struct {
	t                            *testing.T
	c                            core.Context
	uid                          int64
	checking, card               *models.Account
	expenseCategory, incomeCateg int64
}

// startBase runs the real base services on a temporary SQLite database. The datastore is a package
// global, so tests that use it never run in parallel.
func startBase(t *testing.T) *base {
	t.Helper()

	dir := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "conf", "ezbookkeeping.ini"))
	if err != nil {
		t.Fatal(err)
	}
	ini := string(shipped) + fmt.Sprintf("\n[server]\nstatic_root_path = %s\n\n[database]\ntype = sqlite3\ndb_path = %s\n\n"+
		"[security]\nsecret_key = loans-tests-only-not-a-real-key\n\n[log]\nmode = console\nlevel = error\n\n[storage]\nlocal_filesystem_path = %s\n",
		dir, filepath.Join(dir, "ezbookkeeping.db"), dir)
	confPath := filepath.Join(dir, "ezbookkeeping.ini")
	if err := os.WriteFile(confPath, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}

	config, err := settings.LoadConfiguration(confPath)
	if err != nil {
		t.Fatal(err)
	}
	settings.SetCurrentConfig(config)
	if err := datastore.InitializeDataStore(config); err != nil {
		t.Fatal(err)
	}
	if err := uuid.InitializeUuidGenerator(config); err != nil {
		t.Fatal(err)
	}
	if err := duplicatechecker.InitializeDuplicateChecker(config); err != nil {
		t.Fatal(err)
	}
	for _, table := range []any{new(models.User), new(models.Account), new(models.Transaction), new(models.TransactionCategory),
		new(models.TransactionTag), new(models.TransactionTagIndex), new(models.TransactionPictureInfo)} {
		if err := datastore.Container.UserDataStore.SyncStructs(table); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := migrations.RunAll(context.Background()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if db, ok := datastore.Container.UserDataStore.Choose(0).(interface{ SqlDB() (*sql.DB, string) }); ok {
			sqlDB, _ := db.SqlDB()
			_ = sqlDB.Close()
		}
	})

	b := &base{t: t, c: core.NewNullContext()}
	user := &models.User{Username: "fiado", Email: "fiado@example.invalid", Nickname: "fiado",
		Password: "fictitious-password-123", DefaultCurrency: "BRL", FirstDayOfWeek: core.WEEKDAY_MONDAY}
	if err := services.Users.CreateUser(b.c, user, false); err != nil {
		t.Fatal(err)
	}
	b.uid = user.Uid

	newAccount := func(name string, category models.AccountCategory, initial int64) *models.Account {
		a := &models.Account{Uid: b.uid, Name: name, Category: category, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
			Icon: 1, Color: "000000", Currency: "BRL", Balance: initial}
		if err := services.Accounts.CreateAccounts(b.c, a, at(2026, 1, 5).Unix(), nil, nil, brt); err != nil {
			t.Fatal(err)
		}
		return a
	}
	b.checking = newAccount("Corrente", models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, 500000)
	b.card = newAccount("Cartao", models.ACCOUNT_CATEGORY_CREDIT_CARD, 0)

	newCategory := func(kind models.TransactionCategoryType) int64 {
		parent := &models.TransactionCategory{Uid: b.uid, Name: "Geral", Type: kind, Icon: 1, Color: "000000"}
		child := &models.TransactionCategory{Uid: b.uid, Name: "Outros", Type: kind, Icon: 1, Color: "000000"}
		created, err := services.TransactionCategories.CreateCategories(b.c, b.uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}})
		if err != nil {
			t.Fatal(err)
		}
		for _, cat := range created {
			if cat.ParentCategoryId != models.LevelOneTransactionCategoryParentId {
				return cat.CategoryId
			}
		}
		t.Fatal("no sub-category")
		return 0
	}
	b.expenseCategory = newCategory(models.CATEGORY_TYPE_EXPENSE)
	b.incomeCateg = newCategory(models.CATEGORY_TYPE_INCOME)

	return b
}

func (b *base) balance(a *models.Account) int64 {
	got, err := services.Accounts.GetAccountByAccountId(b.c, b.uid, a.AccountId)
	if err != nil {
		b.t.Fatal(err)
	}
	return got.Balance
}

// own returns the user's income and expense of 2027, third-party entries left out.
func (b *base) own() (income, expense int64) {
	filter, err := thirdparty.ExcludeFilter(b.c, b.uid)
	if err != nil {
		b.t.Fatal(err)
	}
	in, out, err := services.Transactions.GetAccountsTotalIncomeAndExpense(b.c, b.uid, at(2027, 1, 1).Unix(), at(2027, 12, 31).Unix(), nil, nil, filter, brt, false)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, v := range in {
		income += v.Int64()
	}
	for _, v := range out {
		expense += v.Int64()
	}
	return income, expense
}

func (b *base) summary(now time.Time) *Summary {
	s, err := Default.Summary(b.c, b.uid, now)
	if err != nil {
		b.t.Fatal(err)
	}
	return s
}

func (b *base) expense(accountId, amount int64, when time.Time) int64 {
	tx := &models.Transaction{Uid: b.uid, Type: models.TRANSACTION_DB_TYPE_EXPENSE, CategoryId: b.expenseCategory,
		AccountId: accountId, TransactionTime: when.Unix() * 1000, TimezoneUtcOffset: -180, Amount: amount}
	if err := services.Transactions.CreateTransaction(b.c, tx, nil, nil); err != nil {
		b.t.Fatal(err)
	}
	return tx.TransactionId
}

// want compares the first half of values with the second half.
func want(t *testing.T, what string, all ...any) {
	t.Helper()
	half := len(all) / 2
	if fmt.Sprint(all[:half]...) != fmt.Sprint(all[half:]...) {
		t.Fatalf("%s: got %v, want %v", what, all[:half], all[half:])
	}
}

func TestLentMoneyComesBackWithInterest(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	req := AddRequest{Kind: KindLoan, PrincipalAmount: 100000, SourceAccountId: b.checking.AccountId,
		Terms: Terms{Person: "Pessoa Teste", InterestMode: InterestMonthly, InterestRateBp: 1000, Count: 2, DueDay: 5, FirstDueYear: 2027, FirstDueMonth: 3}}
	added, err := Default.Add(b.c, b.uid, req, "loan-key-1", now)
	if err != nil {
		t.Fatal(err)
	}
	id := added.View.LoanId
	want(t, "total", added.View.Total, int64(120000))
	want(t, "balance after lending", b.balance(b.checking), int64(400000))

	again, err := Default.Add(b.c, b.uid, req, "loan-key-1", now)
	if err != nil || !again.Replayed || again.View.LoanId != id {
		t.Fatalf("replay: %+v %v", again, err)
	}
	want(t, "replay books nothing", b.balance(b.checking), int64(400000))

	s := b.summary(now)
	want(t, "reminder", len(s.Reminders), 1)
	want(t, "reminder state", s.Reminders[0].State, StateLate)
	want(t, "unlinked", len(s.Unlinked), 0)

	_, err = Default.AddPayment(b.c, b.uid, PaymentRequest{Id: id, Amount: 120001, AccountId: b.checking.AccountId}, "", now)
	want(t, "above what is owed", errors.Is(err, ErrAmountAboveOwed), true)
	_, err = Default.AddPayment(b.c, b.uid, PaymentRequest{Id: id, Amount: 100, AccountId: b.card.AccountId}, "", now)
	want(t, "into a card", errors.Is(err, ErrAccountNotAllowed), true)

	payment := PaymentRequest{Id: id, Amount: 110000, AccountId: b.checking.AccountId}
	paid, err := Default.AddPayment(b.c, b.uid, payment, "pay-key-01", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "parts", paid.Event.PrincipalPart, paid.Event.InterestPart, int64(100000), int64(10000))
	want(t, "entries", len(paid.Entries), 2)
	if again, err := Default.AddPayment(b.c, b.uid, payment, "pay-key-01", now); err != nil || !again.Replayed || again.View.Received != 110000 {
		t.Fatalf("payment replay: %+v %v", again, err)
	}
	want(t, "balance", b.balance(b.checking), int64(510000))
	income, expense := b.own()
	want(t, "only the interest is the user's", income, expense, int64(10000), int64(0))

	// less than what was received, and then exactly what is left after a new interest
	_, _, err = Default.Modify(b.c, b.uid, ModifyRequest{Id: id, Terms: Terms{Person: "Pessoa Teste"}}, now)
	want(t, "total below received", errors.Is(err, ErrTotalBelowReceived), true)

	if _, err := Default.AddInterest(b.c, b.uid, InterestRequest{Id: id, Amount: 500}, "int-key-01", now); err != nil {
		t.Fatal(err)
	}
	if again, err := Default.AddInterest(b.c, b.uid, InterestRequest{Id: id, Amount: 500}, "int-key-01", now); err != nil || again.View.Total != 120500 {
		t.Fatalf("interest replay: %+v %v", again, err)
	}

	lost, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: id}, "off-key-01", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "only interest was left: nothing booked", len(lost.Entries), 0)
	want(t, "written off", lost.View.State, lost.View.WrittenOffAmount, StateWrittenOff, int64(10500))
	_, err = Default.AddPayment(b.c, b.uid, payment, "", now)
	want(t, "no payment after giving up", errors.Is(err, ErrLoanWrittenOff), true)
}

func TestWriteOffTurnsTheLossIntoSpending(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	// an entry made on the normal screen, on the card, marked without a name
	entryId := b.expense(b.card.AccountId, 30000, now)
	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourceTransactionId: entryId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	id := added.View.LoanId
	want(t, "principal and incomplete", added.View.PrincipalAmount, added.View.Incomplete, int64(30000), true)
	income, expense := b.own()
	want(t, "the linked entry is not the user's spending", income, expense, int64(0), int64(0))

	_, err = Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourceTransactionId: entryId}, "", now)
	want(t, "linked twice", errors.Is(err, ErrSourceAlreadyUsed), true)

	if _, err := Default.AddPayment(b.c, b.uid, PaymentRequest{Id: id, Amount: 10000, AccountId: b.checking.AccountId}, "", now); err != nil {
		t.Fatal(err)
	}

	_, err = Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: id}, "", now)
	want(t, "the source is a card: an account must be chosen", errors.Is(err, ErrAccountNotAllowed), true)

	checking, card := b.balance(b.checking), b.balance(b.card)
	lost, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: id, AccountId: b.checking.AccountId}, "off-key-02", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "entries", len(lost.Entries), 2)
	want(t, "balances unchanged", b.balance(b.checking), b.balance(b.card), checking, card)
	income, expense = b.own()
	want(t, "the unrecovered principal is spending", income, expense, int64(0), int64(20000))
	want(t, "no unlinked", len(b.summary(now).Unlinked), 0)

	if _, err := Default.Delete(b.c, b.uid, id, now); err != nil {
		t.Fatal(err)
	}
	want(t, "deleting keeps the ledger", b.balance(b.checking), b.balance(b.card), checking, card)
	s := b.summary(now)
	want(t, "the tagged entry shows as unlinked again", len(s.Loans), len(s.Unlinked), 0, 1)
}

func TestSaleAndReminderOnly(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	sale, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindSale, PrincipalAmount: 5000, Terms: Terms{Person: "Cliente Teste"}}, "sale-key-1", now)
	if err != nil {
		t.Fatal(err)
	}
	reminder, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 7000, Terms: Terms{Person: "Pessoa Teste"}}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "nothing booked", len(sale.Entries)+len(reminder.Entries), 0)
	want(t, "to receive", b.summary(now).TotalRemaining, int64(12000))

	for _, id := range []int64{sale.View.LoanId, reminder.View.LoanId} {
		if _, err := Default.AddPayment(b.c, b.uid, PaymentRequest{Id: id, Amount: 1000, AccountId: b.checking.AccountId}, "", now); err != nil {
			t.Fatal(err)
		}
	}
	income, _ := b.own()
	want(t, "a sale is income, a loan coming back is not", income, int64(1000))

	balance := b.balance(b.checking)
	lost, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: reminder.View.LoanId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "reminder only books nothing", len(lost.Entries), b.balance(b.checking), 0, balance)

	_, err = Default.Add(b.c, b.uid, AddRequest{Kind: KindSale, PrincipalAmount: 1, SourceAccountId: b.checking.AccountId}, "", now)
	want(t, "a sale has no source", errors.Is(err, ErrSourceNotAllowed), true)
}

func TestCardPurchaseInInstallmentsIsMarkedWhole(t *testing.T) {
	b := startBase(t)

	plan := &installments.Plan{Uid: b.uid, Description: "Viagem", TotalAmount: 90000, Count: 3, AccountId: b.card.AccountId,
		CategoryId: b.expenseCategory, NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: -180}
	if err := (installments.XormStore{}).AddPlan(b.c, plan); err != nil {
		t.Fatal(err)
	}
	generate := func(now time.Time) {
		res, err := installments.Default.GenerateDue(b.c, b.uid, now)
		if err != nil || res.Failed != 0 {
			t.Fatalf("generate: %+v %v", res, err)
		}
	}
	generate(at(2027, 1, 15))

	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourcePlanId: plan.PlanId}, "", at(2027, 1, 15))
	if err != nil {
		t.Fatal(err)
	}
	want(t, "principal is the purchase", added.View.PrincipalAmount, int64(90000))
	generate(at(2027, 3, 15))

	_, expense := b.own()
	want(t, "no installment counts as the user's", expense, int64(0))
	want(t, "no unlinked", len(b.summary(at(2027, 3, 15)).Unlinked), 0)

	// a mistake: deleted before anything happened, so the entries go back to unlinked, and linking
	// one of them again takes the whole purchase
	if _, err := Default.Delete(b.c, b.uid, added.View.LoanId, at(2027, 3, 15)); err != nil {
		t.Fatal(err)
	}
	s := b.summary(at(2027, 3, 15))
	want(t, "unlinked", len(s.Unlinked), s.Unlinked[0].PlanId, 3, plan.PlanId)
	if tags, err := Default.PlanShare(b.c, plan, 3, 30000); err != nil || tags.Amount != 0 {
		t.Fatalf("deleted by mistake: %v %v", tags, err)
	}

	again, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourceTransactionId: s.Unlinked[0].TransactionId}, "", at(2027, 3, 15))
	if err != nil {
		t.Fatal(err)
	}
	want(t, "whole purchase again", again.View.SourcePlanId, again.View.PrincipalAmount, plan.PlanId, int64(90000))
}

// tagged reports whether an entry carries the third-party tag.
func (b *base) tagged(transactionId int64) bool {
	filter, err := thirdparty.ExcludeFilter(b.c, b.uid)
	if err != nil {
		b.t.Fatal(err)
	}
	ids, err := services.TransactionTags.GetAllTagIdsOfTransactions(b.c, b.uid, []int64{transactionId})
	if err != nil {
		b.t.Fatal(err)
	}
	return len(filter) > 0 && slices.Contains(ids[transactionId], filter[0].TagIds[0])
}

func (b *base) amount(transactionId int64) int64 {
	tx, err := services.Transactions.GetTransactionByTransactionId(b.c, b.uid, transactionId)
	if err != nil {
		b.t.Fatal(err)
	}
	return tx.Amount
}

// cardTotal is everything charged to the card, tagged or not, as a statement adds it.
func (b *base) cardTotal() (total int64) {
	_, out, err := services.Transactions.GetAccountsTotalIncomeAndExpense(b.c, b.uid, at(2027, 1, 1).Unix(), at(2027, 12, 31).Unix(), nil, nil, nil, brt, false)
	if err != nil {
		b.t.Fatal(err)
	}
	for id, v := range out {
		if id == b.card.AccountId {
			total += v.Int64()
		}
	}
	return total
}

func TestOnlyTheLentPartOfAnExpenseIsMarked(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)
	entryId := b.expense(b.card.AccountId, 100000, now)
	// marked whole on the entry form, then told that the friend owes only part of it
	if err := tagExisting(b.c, b.uid, []int64{entryId}); err != nil {
		t.Fatal(err)
	}
	card := b.balance(b.card)

	_, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 100001, SourceTransactionId: entryId}, "", now)
	want(t, "above the expense", errors.Is(err, ErrPrincipalAboveExpense), true)

	req := AddRequest{Kind: KindLoan, PrincipalAmount: 40000, SourceTransactionId: entryId}
	added, err := Default.Add(b.c, b.uid, req, "part-key-01", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Default.Add(b.c, b.uid, req, "part-key-01", now); err != nil {
		t.Fatal(err)
	}

	part := added.View.SourceTransactionId
	want(t, "split", part != entryId, b.amount(entryId), b.amount(part), true, int64(60000), int64(40000))
	want(t, "only the part is marked", b.tagged(entryId), b.tagged(part), false, true)
	want(t, "balance and statement unchanged", b.balance(b.card), b.cardTotal(), card, int64(100000))
	_, expense := b.own()
	want(t, "the rest is the user's spending", expense, int64(60000))
	want(t, "no unlinked", len(b.summary(now).Unlinked), 0)

	_, err = Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourceTransactionId: part}, "", now)
	want(t, "the part is taken", errors.Is(err, ErrSourceAlreadyUsed), true)

	// a second person owes another part of the same expense
	if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 20000, SourceTransactionId: entryId}, "", now); err != nil {
		t.Fatal(err)
	}
	_, expense = b.own()
	want(t, "two people", expense, b.cardTotal(), int64(40000), int64(100000))

	_, _, err = Default.Modify(b.c, b.uid, ModifyRequest{Id: added.View.LoanId, PrincipalAmount: 30000}, now)
	want(t, "locked", errors.Is(err, ErrPrincipalLocked), true)

	// the same amount may be sent back, and a loan without entries or payments can change
	reminder, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 100}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	_, changed, err := Default.Modify(b.c, b.uid, ModifyRequest{Id: reminder.View.LoanId, PrincipalAmount: 300}, now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "changed", changed.View.PrincipalAmount, int64(300))
}

func TestPartOfAPurchaseInInstallments(t *testing.T) {
	b := startBase(t)

	plan := &installments.Plan{Uid: b.uid, Description: "Viagem", TotalAmount: 100000, Count: 3, AccountId: b.card.AccountId,
		CategoryId: b.expenseCategory, NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: -180}
	if err := (installments.XormStore{}).AddPlan(b.c, plan); err != nil {
		t.Fatal(err)
	}
	generate := func(now time.Time) {
		res, err := installments.Default.GenerateDue(b.c, b.uid, now)
		if err != nil || res.Failed != 0 || len(res.Errors) != 0 {
			t.Fatalf("generate: %+v %v", res, err)
		}
	}
	generate(at(2027, 1, 15))

	_, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 100001, SourcePlanId: plan.PlanId}, "", at(2027, 1, 15))
	want(t, "above the purchase", errors.Is(err, ErrPrincipalAboveExpense), true)

	card := b.balance(b.card)
	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 50000, SourcePlanId: plan.PlanId}, "plan-key-1", at(2027, 1, 15))
	if err != nil {
		t.Fatal(err)
	}
	want(t, "posted one split", b.balance(b.card), b.cardTotal(), card, int64(33334))
	if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan}, "plan-key-1", at(2027, 1, 15)); err != nil {
		t.Fatal(err)
	}

	generate(at(2027, 3, 15))
	want(t, "statement total is the purchase", b.cardTotal(), int64(100000))
	_, expense := b.own()
	want(t, "the user's half", expense, int64(50000))
	want(t, "no unlinked", len(b.summary(at(2027, 3, 15)).Unlinked), 0)

	// deleted by mistake and linked again: nothing is split twice, and the parts are linked again
	if _, err := Default.Delete(b.c, b.uid, added.View.LoanId, at(2027, 3, 15)); err != nil {
		t.Fatal(err)
	}
	unlinked := b.summary(at(2027, 3, 15)).Unlinked
	want(t, "parts show as unlinked parts of the purchase", len(unlinked), unlinked[0].PlanId, unlinked[2].PlanId, 3, plan.PlanId, plan.PlanId)
	// linking one of the parts takes the whole purchase
	relinked, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 50000, SourceTransactionId: unlinked[0].TransactionId}, "", at(2027, 3, 15))
	if err != nil {
		t.Fatal(err)
	}
	want(t, "whole purchase", relinked.View.SourcePlanId, plan.PlanId)
	_, err = Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourceTransactionId: unlinked[1].TransactionId}, "", at(2027, 3, 15))
	want(t, "another part is not a second loan", errors.Is(err, ErrSourceAlreadyUsed), true)
	_, expense = b.own()
	want(t, "not split twice", expense, b.cardTotal(), int64(50000), int64(100000))
	want(t, "linked again", len(b.summary(at(2027, 3, 15)).Unlinked), 0)
}

func TestASavingsBoxCannotLendWhatItDoesNotHave(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	box := &models.Account{Uid: b.uid, Name: "Caixinha", Category: models.ACCOUNT_CATEGORY_SAVINGS_BOX, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT,
		Icon: 1, Color: "000000", Currency: "BRL", Balance: 10000}
	if err := services.Accounts.CreateAccounts(b.c, box, at(2026, 1, 5).Unix(), nil, nil, brt); err != nil {
		t.Fatal(err)
	}

	_, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 10001, SourceAccountId: box.AccountId}, "", now)
	want(t, "more than the box has", errors.Is(err, savings.ErrNotEnoughMoney), true)

	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 10000, SourceAccountId: box.AccountId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	// giving up from the emptied box nets to zero, so it is allowed
	if _, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: added.View.LoanId}, "", now); err != nil {
		t.Fatal(err)
	}
	want(t, "box", b.balance(box), int64(0))
}

func TestAWrittenOffLoanKeepsItsTerms(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindSale, PrincipalAmount: 10000, Terms: Terms{InterestMode: InterestTotal, TotalAmount: 11000, Count: 2}}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	id := added.View.LoanId
	if _, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: id}, "", now); err != nil {
		t.Fatal(err)
	}

	same := Terms{Person: "Pessoa Teste", InterestMode: InterestTotal, TotalAmount: 11000, Count: 2}
	if _, _, err := Default.Modify(b.c, b.uid, ModifyRequest{Id: id, Terms: same}, now); err != nil {
		t.Fatal(err)
	}

	for name, req := range map[string]ModifyRequest{
		"principal": {Id: id, PrincipalAmount: 9000, Terms: same},
		"interest":  {Id: id, Terms: Terms{Count: 2}},
		"count":     {Id: id, Terms: Terms{InterestMode: InterestTotal, TotalAmount: 11000, Count: 3}},
		"due day":   {Id: id, Terms: Terms{InterestMode: InterestTotal, TotalAmount: 11000, Count: 2, DueDay: 5, FirstDueYear: 2027, FirstDueMonth: 4}},
	} {
		_, _, err := Default.Modify(b.c, b.uid, req, now)
		want(t, name, errors.Is(err, ErrLoanWrittenOff), true)
	}
}

// race sends a request whose copy, with the same key, commits after it passed its checks.
func race(t *testing.T, what string, send func() (*Change, error)) {
	t.Helper()

	var winner *Change
	beforeCommit = func() {
		beforeCommit = nil
		var err error
		if winner, err = send(); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	defer func() { beforeCommit = nil }()

	loser, err := send()
	if err != nil {
		t.Fatalf("%s: the copy that lost got %v", what, err)
	}
	want(t, what, winner.Replayed, loser.Replayed, loser.View.LoanId, false, true, winner.View.LoanId)
}

func TestConcurrentCopiesOfARequestAreReplayed(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	for name, req := range map[string]AddRequest{
		"part of an entry": {Kind: KindLoan, PrincipalAmount: 400, SourceTransactionId: b.expense(b.checking.AccountId, 1000, now)},
		"whole entry":      {Kind: KindLoan, SourceTransactionId: b.expense(b.checking.AccountId, 1000, now)},
		"new expense":      {Kind: KindLoan, PrincipalAmount: 500, SourceAccountId: b.checking.AccountId},
	} {
		race(t, name, func() (*Change, error) {
			return Default.Add(b.c, b.uid, req, "race-"+strings.ReplaceAll(name, " ", "-"), now)
		})
	}
	want(t, "one loan each", len(b.summary(now).Loans), 3)

	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 1000, SourceAccountId: b.checking.AccountId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	id := added.View.LoanId
	balance := b.balance(b.checking)

	race(t, "interest", func() (*Change, error) {
		return Default.AddInterest(b.c, b.uid, InterestRequest{Id: id, Amount: 100}, "race-interest", now)
	})
	race(t, "payment", func() (*Change, error) {
		return Default.AddPayment(b.c, b.uid, PaymentRequest{Id: id, Amount: 600, AccountId: b.checking.AccountId}, "race-payment", now)
	})
	race(t, "write off", func() (*Change, error) {
		return Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: id}, "race-write-off", now)
	})
	want(t, "booked once", b.balance(b.checking), balance+600)
}
