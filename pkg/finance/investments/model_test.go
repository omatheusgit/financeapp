package investments

import (
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

func TestDetailsValidate(t *testing.T) {
	cdb := Details{Type: TypeCdb, Indexer: IndexerCdiPercent, RateBp: 10000, Liquidity: LiquidityDaily}
	cases := []struct {
		name   string
		change func(*Details)
		ok     bool
	}{
		{"cdb", func(*Details) {}, true},
		{"unknown type", func(d *Details) { d.Type = "stocks" }, false},
		{"rate without indexer", func(d *Details) { d.Indexer = IndexerNone }, false},
		{"cdi without rate", func(d *Details) { d.RateBp = 0 }, false},
		{"selic flat", func(d *Details) { d.Indexer, d.RateBp = IndexerSelic, 0 }, true},
		{"negative rate", func(d *Details) { d.RateBp = -1 }, false},
		{"bad date", func(d *Details) { d.MaturityDate = "30/12/2028" }, false},
		{"good date", func(d *Details) { d.MaturityDate = "2028-12-30" }, true},
		{"bad liquidity", func(d *Details) { d.Liquidity = "weekly" }, false},
		{"quantity on cdb", func(d *Details) { d.QuantityMicro = QuantityScale }, false},
		{"quantity on fii", func(d *Details) { d.Type, d.QuantityMicro = TypeFii, 10*QuantityScale }, true},
		{"negative quantity", func(d *Details) { d.Type, d.QuantityMicro = TypeEtf, -1 }, false},
	}
	for _, tc := range cases {
		d := cdb
		tc.change(&d)
		if err := d.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: err = %v", tc.name, err)
		}
	}
}

func TestPrincipal(t *testing.T) {
	transfer := func(kind models.TransactionDbType, unixTime, amount int64) *models.Transaction {
		return &models.Transaction{AccountId: 1, Type: kind, TransactionTime: utils.GetMinTransactionTimeFromUnixTime(unixTime), Amount: amount}
	}
	external := func(kind string, unixTime, amount int64) *Event {
		return &Event{Kind: kind, External: true, UnixTime: unixTime, Amount: amount}
	}

	cases := []struct {
		name         string
		transactions []*models.Transaction
		events       []*Event
		want         int64
	}{
		{"nothing", nil, nil, 0},
		{"transfers", []*models.Transaction{transfer(models.TRANSACTION_DB_TYPE_TRANSFER_IN, 10, 1000), transfer(models.TRANSACTION_DB_TYPE_TRANSFER_OUT, 20, 300)}, nil, 700},
		{"yields and typed income are not principal", []*models.Transaction{
			transfer(models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, 5, 999), transfer(models.TRANSACTION_DB_TYPE_INCOME, 15, 50)},
			[]*Event{external(EventOpening, 10, 1000), {Kind: EventValue, Amount: 200, UnixTime: 30}}, 1000},
		{"redeeming past the principal takes yield", []*models.Transaction{transfer(models.TRANSACTION_DB_TYPE_TRANSFER_OUT, 20, 1100)},
			[]*Event{external(EventOpening, 10, 1000), external(EventDeposit, 30, 500)}, 500},
		{"external redemption", nil, []*Event{external(EventOpening, 10, 1000), external(EventRedeem, 20, 400)}, 600},
		{"event with a transfer counts once", []*models.Transaction{transfer(models.TRANSACTION_DB_TYPE_TRANSFER_IN, 10, 1000)},
			[]*Event{{Kind: EventOpening, Amount: 1000, UnixTime: 10}}, 1000},
	}
	for _, tc := range cases {
		if got := Principal(tc.transactions, 1, tc.events); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
