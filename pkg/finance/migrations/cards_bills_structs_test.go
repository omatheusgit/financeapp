package migrations

import (
	"context"
	"path/filepath"
	"testing"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// TestCardsAndBillsStructsFitMigratedTables checks that the xorm structs of the cards and bills
// modules read and write the migrated tables, and that the database refuses a second statement
// per card per month and a second occurrence per bill per month.
func TestCardsAndBillsStructsFitMigratedTables(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	inserts := []struct {
		name    string
		row     any
		wantErr bool
	}{
		{"card settings", &cards.Settings{AccountId: 10, Uid: 7, ClosingDay: 25, DueDay: 5}, false},
		{"statement", &cards.Statement{StatementId: 101, Uid: 7, AccountId: 10, ReferenceYear: 2027, ReferenceMonth: 1, ClosingUnixTime: 1, DueUnixTime: 2, Status: cards.StatusPaid, ClosedAmount: 45000, PaidAmount: 45000, PaidUnixTime: 3, PaymentTransactionId: 501, PaymentTransferCreated: true}, false},
		{"second statement for the same card and month", &cards.Statement{StatementId: 102, Uid: 7, AccountId: 10, ReferenceYear: 2027, ReferenceMonth: 1, Status: cards.StatusOpen}, true},
		{"statement for the next month", &cards.Statement{StatementId: 103, Uid: 7, AccountId: 10, ReferenceYear: 2027, ReferenceMonth: 2, Status: cards.StatusOpen}, false},
		{"bill", &bills.Bill{BillId: 201, Uid: 7, Name: "Aluguel", ExpectedAmount: 150000, DueDay: 31, StartYear: 2027, StartMonth: 1, Active: true}, false},
		{"occurrence", &bills.Occurrence{OccurrenceId: 301, Uid: 7, BillId: 201, ReferenceYear: 2027, ReferenceMonth: 2, DueUnixTime: 1, ExpectedAmount: 150000}, false},
		{"second occurrence for the same bill and month", &bills.Occurrence{OccurrenceId: 302, Uid: 7, BillId: 201, ReferenceYear: 2027, ReferenceMonth: 2, DueUnixTime: 1, ExpectedAmount: 150000}, true},
		{"occurrence for the next month", &bills.Occurrence{OccurrenceId: 303, Uid: 7, BillId: 201, ReferenceYear: 2027, ReferenceMonth: 3, DueUnixTime: 1, ExpectedAmount: 150000}, false},
	}

	for _, tc := range inserts {
		_, err := engine.Insert(tc.row)
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: err = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}

	bill := &bills.Bill{}
	if found, err := engine.ID(int64(201)).Get(bill); err != nil || !found {
		t.Fatalf("get bill: found=%v err=%v", found, err)
	}
	if bill.Name != "Aluguel" || !bill.Active || bill.Deleted || bill.EndYear != 0 {
		t.Fatalf("bill read back wrong: %+v", bill)
	}

	st := &cards.Statement{}
	if found, err := engine.ID(int64(101)).Get(st); err != nil || !found {
		t.Fatalf("get statement: found=%v err=%v", found, err)
	}
	if st.Status != cards.StatusPaid || st.PaidAmount != 45000 || st.PaymentTransactionId != 501 || !st.PaymentTransferCreated {
		t.Fatalf("statement read back wrong: %+v", st)
	}
}
