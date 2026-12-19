package migrations

import (
	"context"
	"path/filepath"
	"testing"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// TestInstallmentStructsFitMigratedTables checks that the xorm structs of the installments module
// read and write the tables created by the migrations, with ids set by the caller.
func TestInstallmentStructsFitMigratedTables(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	plan := &installments.Plan{
		PlanId: 1001, Uid: 7, Description: "Geladeira", TotalAmount: 359900, Count: 18, AlreadyPaid: 10,
		AccountId: 2, CategoryId: 3, NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: -180,
	}
	if _, err := engine.Insert(plan); err != nil {
		t.Fatalf("insert plan: %v", err)
	}

	entry := &installments.Entry{EntryId: 2001, Uid: 7, PlanId: 1001, Number: 11, Amount: 19994, DueUnixTime: 1}
	if _, err := engine.Insert(entry); err != nil {
		t.Fatalf("insert entry: %v", err)
	}

	duplicate := &installments.Entry{EntryId: 2002, Uid: 7, PlanId: 1001, Number: 11, Amount: 19994, DueUnixTime: 1}
	if _, err := engine.Insert(duplicate); err == nil {
		t.Fatal("second entry for installment 11 was accepted")
	}

	got := &installments.Plan{}
	if found, err := engine.ID(int64(1001)).Get(got); err != nil || !found {
		t.Fatalf("get plan: found=%v err=%v", found, err)
	}
	if got.Description != "Geladeira" || got.Count != 18 || got.TimezoneUtcOffset != -180 {
		t.Fatalf("plan read back wrong: %+v", got)
	}

	var downPayment, goalId int64
	if _, err := engine.SQL("SELECT down_payment_amount, goal_id FROM finance_installment_plan WHERE plan_id = 1001").Get(&downPayment, &goalId); err != nil {
		t.Fatal(err)
	}
	if downPayment != 0 || goalId != 0 {
		t.Fatalf("defaults: down_payment_amount=%d goal_id=%d, want 0 and 0", downPayment, goalId)
	}
}
