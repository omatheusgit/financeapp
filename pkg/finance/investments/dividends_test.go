package investments

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/userdata"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

func TestSummarizeDividends(t *testing.T) {
	d := func(day, status, currency string, amount int64) DividendView {
		return DividendView{Dividend: Dividend{Date: day, Status: status, Currency: currency, Amount: amount}}
	}
	cases := []struct {
		name                     string
		in                       []DividendView
		year, average, expected  int64
		oldest, beforeLast, last int64
		skipped                  []string
	}{
		{"none", nil, 0, 0, 0, 0, 0, 0, []string{}},
		{"months and year", []DividendView{
			d("2026-03-31", DividendReceived, "BRL", 1), // 13 months ago: in no month
			d("2026-04-01", DividendReceived, "BRL", 100),
			d("2026-12-31", DividendReceived, "BRL", 200), // last year: not in the year total
			d("2027-02-10", DividendReceived, "BRL", 300),
			d("2027-03-01", DividendReceived, "BRL", 400),
			d("2027-03-02", DividendReceived, "BRL", 1),
		}, 701, 234, 0, 100, 300, 401, []string{}},
		{"expected and other currencies", []DividendView{
			d("2027-01-10", DividendExpected, "BRL", 50), d("2027-05-10", DividendExpected, "BRL", 60),
			d("2027-03-10", DividendReceived, "USD", 70), d("2027-03-11", DividendReceived, "USD", 80),
		}, 0, 0, 110, 0, 0, 0, []string{"USD"}},
	}
	now := time.Date(2027, 3, 15, 10, 0, 0, 0, brt)
	for _, c := range cases {
		got := SummarizeDividends(c.in, "BRL", now)
		if got.YearTotal != c.year || got.YearAverage != c.average || got.ExpectedTotal != c.expected ||
			got.Months[0] != (DividendMonth{2026, 4, c.oldest}) || got.Months[10] != (DividendMonth{2027, 2, c.beforeLast}) ||
			got.Months[11] != (DividendMonth{2027, 3, c.last}) || !reflect.DeepEqual(got.SkippedCurrencies, c.skipped) {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

// yieldCategory is the income category a received dividend goes to.
func (b *base) yieldCategory() {
	b.t.Helper()
	parent := &models.TransactionCategory{Uid: b.uid, Name: "Rendimentos", Type: models.CATEGORY_TYPE_INCOME, Icon: 1, Color: "000000"}
	child := &models.TransactionCategory{Uid: b.uid, Name: "Rendimentos", Type: models.CATEGORY_TYPE_INCOME, Icon: 1, Color: "000000"}
	if _, err := services.TransactionCategories.CreateCategories(b.c, b.uid, map[*models.TransactionCategory][]*models.TransactionCategory{nil: {parent}, parent: {child}}); err != nil {
		b.t.Fatal(err)
	}
}

// income checks the checking account: its balance, and how many incomes it has.
func (b *base) income(balance int64, count int) {
	b.t.Helper()
	transactions, err := savings.BaseLedger{}.AccountTransactions(b.c, b.uid, b.checking.AccountId)
	if err != nil {
		b.t.Fatal(err)
	}
	got := 0
	for _, tx := range transactions {
		if tx.Type == models.TRANSACTION_DB_TYPE_INCOME {
			got++
		}
	}
	if a := b.account(b.checking.AccountId); a.Balance != balance || got != count {
		b.t.Fatalf("balance %d with %d incomes, want %d with %d", a.Balance, got, balance, count)
	}
}

func TestDividendMoney(t *testing.T) {
	b := startBase(t)
	view := b.cdb(b.checking.AccountId, 100000, 0, "")
	if _, _, err := Default.AddDividend(b.c, b.uid, DividendInput{AccountId: view.AccountId, Amount: 1, Date: b.now.Format("2006-01-02"),
		ToAccountId: b.checking.AccountId, Status: DividendReceived}, "", b.now); !errors.Is(err, savings.ErrYieldCategoryMissing) {
		t.Fatalf("without the category: %v", err)
	}
	b.yieldCategory()
	id, checking := view.AccountId, b.checking.AccountId
	today := b.now.Format("2006-01-02")
	backdated := b.now.AddDate(0, -8, 0).Format("2006-01-02")

	in := DividendInput{AccountId: id, Amount: 1200, Date: backdated, ToAccountId: checking, Status: DividendReceived}
	first, _, err := Default.AddDividend(b.c, b.uid, in, "dividend-key-1", b.now)
	if err != nil {
		t.Fatal(err)
	}
	replay, replayed, err := Default.AddDividend(b.c, b.uid, in, "dividend-key-1", b.now)
	if err != nil || !replayed || replay.DividendId != first.DividendId {
		t.Fatalf("replay: %+v %v %v", replay, replayed, err)
	}
	b.income(401200, 1)
	tx, err := services.Transactions.GetTransactionByTransactionId(b.c, b.uid, first.TransactionId)
	if err != nil || utils.FormatUnixTimeToLongDate(utils.GetUnixTimeFromTransactionTime(tx.TransactionTime), brt) != backdated ||
		tx.Comment != "Provento de CDB Exemplo" {
		t.Fatalf("income: %+v %v", tx, err)
	}
	// Dated on its day: the money is there four months ago, before the CDB was bought.
	if past, err := services.Transactions.GetBalanceAt(b.c, b.uid, b.account(checking), b.now.AddDate(0, -4, 0).Unix()); err != nil || past != 501200 {
		t.Fatalf("balance before the dividend: %d %v", past, err)
	}

	// Expected moves nothing, can be edited, and is received once.
	future := DividendInput{AccountId: id, Amount: 500, Date: b.now.AddDate(0, 1, 0).Format("2006-01-02"), ToAccountId: checking, Status: DividendExpected}
	expected, _, err := Default.AddDividend(b.c, b.uid, future, "", b.now)
	if err != nil {
		t.Fatal(err)
	}
	future.Amount = 700
	if _, err := Default.ModifyDividend(b.c, b.uid, expected.DividendId, future, b.now); err != nil {
		t.Fatal(err)
	}
	b.income(401200, 1)
	for range 2 {
		got, _, err := Default.ReceiveDividend(b.c, b.uid, expected.DividendId, ReceiptInput{}, "receipt-key-1", b.now)
		if err != nil || got.Status != DividendReceived || got.Amount != 700 || got.Date != today {
			t.Fatalf("receive: %+v %v", got, err)
		}
	}
	b.income(401900, 2)
	if _, _, err := Default.ReceiveDividend(b.c, b.uid, expected.DividendId, ReceiptInput{}, "receipt-key-2", b.now); !errors.Is(err, ErrDividendNotExpected) {
		t.Fatalf("receive twice: %v", err)
	}
	if _, err := Default.ModifyDividend(b.c, b.uid, expected.DividendId, future, b.now); !errors.Is(err, ErrDividendNotExpected) {
		t.Fatalf("modify received: %v", err)
	}

	// Outside the app: no money. The holding never changes.
	outside := int64(0)
	other, _, err := Default.AddDividend(b.c, b.uid, future, "", b.now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Default.ReceiveDividend(b.c, b.uid, other.DividendId, ReceiptInput{Amount: 900, ToAccountId: &outside}, "", b.now); err != nil {
		t.Fatal(err)
	}
	b.income(401900, 2)
	holding, err := Default.Get(b.c, b.uid, id)
	if err != nil {
		t.Fatal(err)
	}
	b.check(holding, 100000, 100000)
	if _, err := Default.DeleteDividend(b.c, b.uid, first.DividendId); err != nil {
		t.Fatal(err)
	}
	b.income(400700, 1)
	if _, err := Default.DeleteDividend(b.c, b.uid, first.DividendId); !errors.Is(err, ErrDividendNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
	if _, err := Default.DeleteDividend(b.c, b.uid+1, expected.DividendId); !errors.Is(err, ErrDividendNotFound) {
		t.Fatalf("other user: %v", err)
	}

	// Deleting the holding keeps the received ones and drops the expected.
	if _, _, err := Default.AddDividend(b.c, b.uid, future, "", b.now); err != nil {
		t.Fatal(err)
	}
	if _, err := Default.Delete(b.c, b.uid, id, DeleteInput{}, b.now); err != nil {
		t.Fatal(err)
	}
	list, err := Default.Dividends(b.c, b.uid, "BRL", b.now)
	if err != nil || len(list.Dividends) != 2 || list.ExpectedTotal != 0 || !list.Dividends[0].HoldingDeleted ||
		list.Dividends[0].HoldingName != "CDB Exemplo" {
		t.Fatalf("after deleting the holding: %+v %v", list, err)
	}
	if _, err := Default.DeleteDividend(b.c, b.uid, expected.DividendId); err != nil {
		t.Fatal(err)
	}
	b.income(400000, 0)

	if err := userdata.Purge(b.c, b.uid); err != nil {
		t.Fatal(err)
	}
	if list, err := Default.Dividends(b.c, b.uid, "BRL", b.now); err != nil || len(list.Dividends) != 0 {
		t.Fatalf("after purge: %+v %v", list, err)
	}
}

// The income may have been edited or deleted in the ledger; deleting the dividend still works.
func TestDeleteDividendAfterItsIncomeChanged(t *testing.T) {
	cases := []struct {
		name   string
		change func(*base, *models.Transaction) error
	}{
		{"deleted", func(b *base, tx *models.Transaction) error {
			return services.Transactions.DeleteTransaction(b.c, b.uid, tx.TransactionId)
		}},
		{"amount edited", func(b *base, tx *models.Transaction) error {
			tx.Amount, tx.TransactionTime = 450, utils.GetMinTransactionTimeFromUnixTime(utils.GetUnixTimeFromTransactionTime(tx.TransactionTime))
			return services.Transactions.ModifyTransaction(b.c, tx, false, 0, nil, nil, nil, nil)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := startBase(t)
			b.yieldCategory()
			id := b.cdb(0, 100000, 0, "").AccountId
			d, _, err := Default.AddDividend(b.c, b.uid, DividendInput{AccountId: id, Amount: 300, Date: b.now.Format("2006-01-02"),
				ToAccountId: b.checking.AccountId, Status: DividendReceived}, "", b.now)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := services.Transactions.GetTransactionByTransactionId(b.c, b.uid, d.TransactionId)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.change(b, tx); err != nil {
				t.Fatal(err)
			}
			if _, err := Default.DeleteDividend(b.c, b.uid, d.DividendId); err != nil {
				t.Fatal(err)
			}
			b.income(500000, 0)
		})
	}
}

func TestDividendRefusals(t *testing.T) {
	b := startBase(t)
	id := b.cdb(0, 100000, 0, "").AccountId
	otherHolding := b.cdb(0, 100000, 0, "").AccountId
	today, tomorrow := b.now.Format("2006-01-02"), b.now.AddDate(0, 0, 1).Format("2006-01-02")
	ok := DividendInput{AccountId: id, Amount: 100, Date: today, Status: DividendReceived}

	cases := []struct {
		name   string
		change func(*DividendInput)
		want   error
	}{
		{"zero", func(in *DividendInput) { in.Amount = 0 }, nil},
		{"too much", func(in *DividendInput) { in.Amount = MaxAmount + 1 }, nil},
		{"bad date", func(in *DividendInput) { in.Date = "01/02/2027" }, nil},
		{"received in the future", func(in *DividendInput) { in.Date = tomorrow }, nil},
		{"status", func(in *DividendInput) { in.Status = "paid" }, nil},
		{"no holding", func(in *DividendInput) { in.AccountId = b.checking.AccountId }, ErrHoldingNotFound},
		{"into a holding", func(in *DividendInput) { in.ToAccountId = otherHolding }, ErrAccountNotUsable},
	}
	for _, c := range cases {
		in := ok
		c.change(&in)
		_, _, err := Default.AddDividend(b.c, b.uid, in, "", b.now)
		if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if list, err := Default.Dividends(b.c, b.uid, "BRL", b.now); err != nil || len(list.Dividends) != 0 {
		t.Fatalf("something was stored: %+v %v", list, err)
	}
}

// A box takes a dividend as a deposit of its day, not as one of its own yields.
func TestDividendIntoABox(t *testing.T) {
	b := startBase(t)
	b.yieldCategory()
	id := b.cdb(0, 100000, 0, "").AccountId
	account := &models.Account{Uid: b.uid, Name: "Caixinha", Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT,
		Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT, Icon: 1, Color: "000000", Currency: "BRL"}
	if err := services.Accounts.CreateAccounts(b.c, account, b.now.Unix(), nil, nil, brt); err != nil {
		t.Fatal(err)
	}
	if _, err := savings.Default.SaveBox(b.c, b.uid, savings.BoxInput{AccountId: account.AccountId}, b.now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Default.AddDividend(b.c, b.uid, DividendInput{AccountId: id, Amount: 300, Date: b.now.Format("2006-01-02"),
		ToAccountId: account.AccountId, Status: DividendReceived}, "", b.now); err != nil {
		t.Fatal(err)
	}
	movements, err := savings.Default.BoxMovements(b.c, b.uid, account.AccountId)
	if err != nil || len(movements) != 1 || movements[0].Kind != savings.MovementDeposit || movements[0].Amount != 300 {
		t.Fatalf("movements: %+v %v", movements, err)
	}
}

func TestEvolutionWithDividends(t *testing.T) {
	cases := []struct {
		name        string
		destination string
		status      string
		daysAgo     int
		takenOut    int64
	}{
		{"outside the app", "outside", DividendReceived, 0, 1000},
		{"account not counted", "checking", DividendReceived, 0, 1000},
		{"expected", "outside", DividendExpected, 0, 0},
		{"before the holding", "outside", DividendReceived, 200, 0},
		// The box counts the income as money put in, so the two cancel.
		{"into a counted box", "box", DividendReceived, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := startBase(t)
			b.yieldCategory()
			id := b.cdb(0, 100000, 0, "").AccountId
			in := DividendInput{AccountId: id, Amount: 1000, Date: b.now.AddDate(0, 0, -c.daysAgo).Format("2006-01-02"), Status: c.status}
			if c.destination != "outside" {
				in.ToAccountId = b.checking.AccountId
			}
			if _, _, err := Default.AddDividend(b.c, b.uid, in, "", b.now); err != nil {
				t.Fatal(err)
			}
			// An IPCA of zero makes its equivalent the net money put in.
			fake := fakeEvolution{}
			for i := 12; i > 0; i-- {
				month := time.Date(b.now.Year(), b.now.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC)
				fake.ipca = append(fake.ipca, rates.Rate{RateDate: month.Format("2006-01-02")})
			}
			if c.destination == "box" {
				fake.boxes = []savings.BoxView{box(in.ToAccountId, savings.ClassReserve, "BRL")}
				fake.movements = map[int64][]savings.Movement{in.ToAccountId: {{UnixTime: b.now.Unix(), Kind: savings.MovementDeposit, Amount: 1000}}}
			}
			result, err := Default.Evolution(context.Background(), fake.sources(), b.uid, b.now)
			if err != nil {
				t.Fatal(err)
			}
			today := result.Points[11]
			value, invested := int64(100000), int64(100000)
			if c.destination == "box" {
				value, invested = 101000, 101000
			}
			if show(today.Value) != value || today.Invested != invested || show(today.IpcaValue) != 100000-c.takenOut {
				t.Fatalf("value %d invested %d ipca %d", show(today.Value), today.Invested, show(today.IpcaValue))
			}
		})
	}
}
