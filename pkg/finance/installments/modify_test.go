package installments

import (
	"context"
	"testing"
	"time"
)

func requestFor(p *Plan) AddPlanRequest {
	return AddPlanRequest{
		Description: p.Description, TotalAmount: p.TotalAmount, Count: p.Count, AlreadyPaid: p.AlreadyPaid,
		AccountId: p.AccountId, CategoryId: p.CategoryId, GoalId: p.GoalId, GoalName: p.GoalName,
		NextDueYear: p.NextDueYear, NextDueMonth: p.NextDueMonth, DueDay: p.DueDay, TimezoneUtcOffset: p.TimezoneUtcOffset,
	}
}

func TestApplyChange(t *testing.T) {
	cases := []struct {
		name       string
		hasEntries bool
		change     func(*AddPlanRequest)
		wantErr    bool
	}{
		{"nothing posted: amount and count are free", false, func(r *AddPlanRequest) { r.TotalAmount, r.Count, r.AlreadyPaid = 100000, 5, 1 }, false},
		{"posted: name, account, category and due day change", true, func(r *AddPlanRequest) { r.Description, r.AccountId, r.CategoryId, r.DueDay = "Fridge", 20, 30, 25 }, false},
		{"posted: total is frozen", true, func(r *AddPlanRequest) { r.TotalAmount++ }, true},
		{"posted: count is frozen", true, func(r *AddPlanRequest) { r.Count++ }, true},
		{"posted: already paid is frozen", true, func(r *AddPlanRequest) { r.AlreadyPaid++ }, true},
		{"posted: next due month is frozen", true, func(r *AddPlanRequest) { r.NextDueMonth = 3 }, true},
		{"blank name is refused", false, func(r *AddPlanRequest) { r.Description = "  " }, true},
		{"invalid plan is refused", false, func(r *AddPlanRequest) { r.AlreadyPaid = r.Count + 1 }, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stored := storeFridgePlan(7)
			before := *stored
			req := requestFor(stored)
			tc.change(&req)

			_, err := ApplyChange(stored, &req, tc.hasEntries)

			if (err != nil) != tc.wantErr {
				t.Fatalf("ApplyChange() error = %v, want error %v", err, tc.wantErr)
			}
			if *stored != before {
				t.Fatalf("stored plan was modified")
			}
		})
	}
}

// Editing and deleting never touch what was posted, and only reach the owner's plans.
func TestXormStoreUpdateAndDelete(t *testing.T) {
	newXormStoreDB(t)
	ctx := context.Background()
	store := XormStore{}

	plan := storeFridgePlan(7)
	if err := store.AddPlan(ctx, plan); err != nil {
		t.Fatalf("add plan: %v", err)
	}

	if has, err := store.HasEntries(ctx, 7, plan.PlanId); err != nil || has {
		t.Fatalf("HasEntries before posting = %v, %v", has, err)
	}

	entry := &Entry{Uid: 7, PlanId: plan.PlanId, Number: 11, Amount: 19995, TransactionId: 99, CreatedUnixTime: time.Now().Unix()}
	if claimed, err := store.ClaimEntry(ctx, entry); err != nil || !claimed {
		t.Fatalf("claim: %v, %v", claimed, err)
	}

	if has, err := store.HasEntries(ctx, 7, plan.PlanId); err != nil || !has {
		t.Fatalf("HasEntries after posting = %v, %v", has, err)
	}

	plan.Description = "Geladeira nova"
	plan.GoalId = 0
	if err := store.UpdatePlan(ctx, plan); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := store.GetPlan(ctx, 7, plan.PlanId)
	if err != nil || got == nil || got.Description != "Geladeira nova" {
		t.Fatalf("GetPlan after update = %+v, %v", got, err)
	}

	if deleted, err := store.DeletePlan(ctx, 8, plan.PlanId); err != nil || deleted {
		t.Fatalf("another user deleted the plan: %v, %v", deleted, err)
	}

	if deleted, err := store.DeletePlan(ctx, 7, plan.PlanId); err != nil || !deleted {
		t.Fatalf("delete: %v, %v", deleted, err)
	}

	if got, err := store.GetPlan(ctx, 7, plan.PlanId); err != nil || got != nil {
		t.Fatalf("deleted plan still returned: %+v, %v", got, err)
	}

	if plans, err := store.ListActivePlans(ctx, 0); err != nil || len(plans) != 0 {
		t.Fatalf("deleted plan is still generated: %d, %v", len(plans), err)
	}

	if has, err := store.HasEntries(ctx, 7, plan.PlanId); err != nil || !has {
		t.Fatalf("posted entry was removed: %v, %v", has, err)
	}
}
