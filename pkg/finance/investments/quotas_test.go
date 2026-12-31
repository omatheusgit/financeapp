package investments

import (
	"errors"
	"math"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const quota = QuantityScale

func TestAveragePrice(t *testing.T) {
	cases := []struct {
		name                     string
		invested, quantity, want int64
	}{
		{"exact", 100000, 10 * quota, 10000},
		{"half rounds up", 5, 2 * quota, 3},
		{"below half rounds down", 10, 3 * quota, 3},
		{"fraction of a quota", 100, quota / 2, 200},
		{"unknown quantity", 100000, 0, 0},
		{"nothing invested", 0, quota, 0},
		{"large values do not overflow", MaxAmount, MaxQuantityMicro, 10000},
		{"does not fit", math.MaxInt64, 1, 0},
	}
	for _, tc := range cases {
		if got := averagePrice(tc.invested, tc.quantity); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestPrincipalOfSales(t *testing.T) {
	row := func(id int64, kind models.TransactionDbType, unixTime, amount int64) *models.Transaction {
		return &models.Transaction{TransactionId: id, AccountId: 1, Type: kind, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(unixTime), Amount: amount}
	}
	buy := row(1, models.TRANSACTION_DB_TYPE_TRANSFER_IN, 10, 1000)
	sold := row(2, models.TRANSACTION_DB_TYPE_TRANSFER_OUT, 20, 900)
	sale := &Event{Kind: EventRedeem, Priced: true, CostAmount: 500, Amount: 900, TransactionId: 2, UnixTime: 20}
	outside := func(kind string, unixTime, amount int64) *Event {
		return &Event{Kind: kind, External: true, UnixTime: unixTime, Amount: amount}
	}

	cases := []struct {
		name         string
		transactions []*models.Transaction
		events       []*Event
		want         int64
	}{
		{"takes the cost, not the money", []*models.Transaction{buy, sold}, []*Event{sale}, 500},
		{"deleted transfer undoes the sale", []*models.Transaction{buy}, []*Event{sale}, 1000},
		{"dated before its purchase", nil, []*Event{
			{Kind: EventRedeem, External: true, Priced: true, CostAmount: 500, Amount: 900, UnixTime: 5}, outside(EventOpening, 10, 1000)}, 500},
		{"withdrawal made outside the module", []*models.Transaction{buy, sold, row(3, models.TRANSACTION_DB_TYPE_TRANSFER_OUT, 30, 800),
			row(4, models.TRANSACTION_DB_TYPE_TRANSFER_IN, 40, 100)}, []*Event{sale}, 100},
		{"cost above what is left", []*models.Transaction{sold}, []*Event{sale}, 0},
	}
	for _, tc := range cases {
		if got := Principal(tc.transactions, 1, tc.events); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func (b *base) quotas(holdingType string, from, amount, quantity int64) int64 {
	b.t.Helper()
	view, _, err := Default.Create(b.c, b.uid, NewInput{Details: Details{Type: holdingType, QuantityMicro: quantity},
		Name: "Cotas Exemplo", Currency: "BRL", Amount: amount, FromAccountId: from}, "", b.now)
	if err != nil {
		b.t.Fatal(err)
	}
	return view.AccountId
}

// Each step runs on the position the previous one left. Money moves from the checking account and
// from outside the app, which must give the same numbers.
func TestQuotasAtAverageCost(t *testing.T) {
	steps := []struct {
		name                                  string
		kind                                  string
		amount, quantity                      int64
		err                                   error
		held, invested, value, averagePriceOf int64
	}{
		{"buy at another price", EventDeposit, 60000, 5 * quota, nil, 15 * quota, 160000, 180000, 10667},
		{"partial sale at a gain", EventRedeem, 70000, 5 * quota, nil, 10 * quota, 106667, 140000, 10667},
		{"partial sale at a loss", EventRedeem, 16000, 2 * quota, nil, 8 * quota, 85334, 64000, 10667},
		{"more than held", EventRedeem, 100, 9 * quota, ErrRedeemTooMuch, 8 * quota, 85334, 64000, 10667},
		{"money beyond the value without quantity", EventRedeem, 64001, 0, ErrRedeemTooMuch, 8 * quota, 85334, 64000, 10667},
		{"sell everything above the value", EventRedeem, 100000, 8 * quota, nil, 0, 0, 0, 0},
		{"sell with nothing held", EventRedeem, 100, quota, ErrRedeemTooMuch, 0, 0, 0, 0},
		{"buy again", EventDeposit, 30000, 2 * quota, nil, 2 * quota, 30000, 30000, 15000},
		{"buy without quantity raises the cost only", EventDeposit, 1000, 0, nil, 2 * quota, 31000, 31000, 15500},
		{"whole value without quantity sells every quota", EventRedeem, 31000, 0, nil, 0, 0, 0, 0},
		{"fraction", EventDeposit, 1000, quota / 3, nil, 333333, 1000, 1000, 3000},
	}

	b := startBase(t)
	for _, from := range []int64{b.checking.AccountId, 0} {
		id := b.quotas(TypeFii, from, 100000, 10*quota)
		checking := b.account(b.checking.AccountId).Balance
		for i, step := range steps {
			in := MoveInput{AccountId: id, OtherAccountId: from, Amount: step.amount, QuantityMicro: step.quantity}
			move := Default.Deposit
			if step.kind == EventRedeem {
				move = Default.Redeem
			}
			key := ""
			if step.err == nil {
				key = "quota-" + utils.Int64ToString(from) + "-" + utils.IntToString(i)
			}
			// The second call replays the key and changes nothing.
			for range 2 {
				_, _, err := move(b.c, b.uid, in, key, b.now)
				if !errors.Is(err, step.err) {
					t.Fatalf("%s: err %v, want %v", step.name, err, step.err)
				}
			}
			view, err := Default.Get(b.c, b.uid, id)
			if err != nil {
				t.Fatal(err)
			}
			if view.QuantityMicro != step.held || view.Invested != step.invested || view.Value != step.value || view.AveragePrice != step.averagePriceOf {
				t.Fatalf("%s (from %d): held %d invested %d value %d average %d", step.name, from,
					view.QuantityMicro, view.Invested, view.Value, view.AveragePrice)
			}
			if step.err == nil && from != 0 {
				if step.kind == EventRedeem {
					checking += step.amount
				} else {
					checking -= step.amount
				}
			}
			if got := b.account(b.checking.AccountId).Balance; got != checking {
				t.Fatalf("%s: checking %d, want %d", step.name, got, checking)
			}
		}
		b.noIncomeOrExpense()
	}
}

// A holding noted before the quantity existed, or without it, keeps the money-only behaviour.
func TestUnknownQuantity(t *testing.T) {
	b := startBase(t)
	id := b.quotas(TypeEtf, 0, 100000, 0)

	view, _, err := Default.Deposit(b.c, b.uid, MoveInput{AccountId: id, Amount: 20000, QuantityMicro: 2 * quota}, "", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.check(view, 120000, 120000)
	if _, _, err := Default.Redeem(b.c, b.uid, MoveInput{AccountId: id, Amount: 120001, QuantityMicro: quota}, "", b.now); !errors.Is(err, ErrRedeemTooMuch) {
		t.Fatalf("redeem too much: %v", err)
	}
	view, _, err = Default.Redeem(b.c, b.uid, MoveInput{AccountId: id, Amount: 50000, QuantityMicro: quota}, "", b.now)
	if err != nil {
		t.Fatal(err)
	}
	b.check(view, 70000, 70000)
	if view.QuantityMicro != 0 || view.AveragePrice != 0 {
		t.Fatalf("quantity %d average %d", view.QuantityMicro, view.AveragePrice)
	}

	// The owner tells the total, and from then on trades are priced.
	view, err = Default.Modify(b.c, b.uid, id, "ETF Exemplo", Details{Type: TypeEtf, QuantityMicro: 7 * quota}, brt)
	if err != nil || view.QuantityMicro != 7*quota || view.AveragePrice != 10000 {
		t.Fatalf("modify: %+v %v", view, err)
	}
	view, err = Default.Modify(b.c, b.uid, id, "ETF Exemplo", Details{Type: TypeEtf, QuantityMicro: keepQuantity}, brt)
	if err != nil || view.QuantityMicro != 7*quota {
		t.Fatalf("modify without quantity: %+v %v", view, err)
	}
	b.check(view, 70000, 70000)
	view, err = Default.Modify(b.c, b.uid, id, "Fundo Exemplo", Details{Type: TypeFund, QuantityMicro: keepQuantity}, brt)
	if err != nil || view.QuantityMicro != 0 {
		t.Fatalf("modify to a fund: %+v %v", view, err)
	}
}

func TestQuantityRejected(t *testing.T) {
	b := startBase(t)
	cdb := b.cdb(0, 100000, 0, "").AccountId
	fii := b.quotas(TypeFii, 0, 100000, 10*quota)

	cases := []struct {
		name string
		in   MoveInput
	}{
		{"quantity on a cdb", MoveInput{AccountId: cdb, Amount: 100, QuantityMicro: quota}},
		{"negative", MoveInput{AccountId: fii, Amount: 100, QuantityMicro: -1}},
		{"above the limit", MoveInput{AccountId: fii, Amount: 100, QuantityMicro: MaxQuantityMicro + 1}},
		{"total above the limit", MoveInput{AccountId: fii, Amount: 100, QuantityMicro: MaxQuantityMicro}},
		{"value above the limit", MoveInput{AccountId: fii, Amount: MaxAmount, QuantityMicro: 1}},
	}
	for _, tc := range cases {
		if _, _, err := Default.Deposit(b.c, b.uid, tc.in, "", b.now); err == nil {
			t.Errorf("%s: accepted", tc.name)
		}
	}
	for _, id := range []int64{cdb, fii} {
		view, err := Default.Get(b.c, b.uid, id)
		if err != nil {
			t.Fatal(err)
		}
		b.check(view, 100000, 100000)
	}
}
