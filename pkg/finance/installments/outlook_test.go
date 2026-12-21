package installments

import "testing"

func outlookPlan(id int64, desc string, total int64, count, paid, y, m int) *Plan {
	return &Plan{PlanId: id, Description: desc, TotalAmount: total, Count: count, AlreadyPaid: paid, NextDueYear: y, NextDueMonth: m, DueDay: 10, AccountId: 1, CategoryId: 1}
}

func TestBuildOutlook(t *testing.T) {
	plans := []*Plan{
		outlookPlan(1, "Geladeira", 3599_00, 18, 10, 2026, 12), // 8 left: parcels 11..18, Dec/26..Jul/27
		outlookPlan(2, "Celular", 1200_00, 3, 0, 2026, 12),     // Dec..Feb, 400 each
	}

	o, err := BuildOutlook(plans, nil, 2026, 12, 6)
	if err != nil {
		t.Fatal(err)
	}

	if len(o.Months) != 6 || o.Months[0].Year != 2026 || o.Months[0].Month != 12 || o.Months[2].Year != 2027 || o.Months[2].Month != 2 {
		t.Fatalf("months = %+v", o.Months)
	}

	// Dec: Geladeira 199.94 (parcel 11, the cents leftover go first) + Celular 400.
	if o.Months[0].Total != 19994+40000 || len(o.Months[0].Items) != 2 {
		t.Errorf("dec total = %d items %d", o.Months[0].Total, len(o.Months[0].Items))
	}
	// Mar: only the fridge.
	if o.Months[3].Total != 19993 && o.Months[3].Total != 19994 {
		t.Errorf("mar total = %d", o.Months[3].Total)
	}
	if o.Peak == nil || o.Peak.Month != 12 {
		t.Errorf("peak = %+v", o.Peak)
	}
	// Pending: 8 fridge parcels + 3 phone parcels.
	var fridgeParts int64
	parts, _ := Split(3599_00, 18)
	for _, p := range parts[10:] {
		fridgeParts += p
	}
	if o.TotalPending != fridgeParts+1200_00 {
		t.Errorf("pending = %d, want %d", o.TotalPending, fridgeParts+1200_00)
	}
	// Celular ends in Feb/27 (inside the window); the fridge ends in Jul/27 (outside 6 months).
	if len(o.Endings) != 1 || o.Endings[0].PlanId != 2 || o.Endings[0].LastMonth != 2 || o.Endings[0].LastYear != 2027 {
		t.Errorf("endings = %+v", o.Endings)
	}
}

func TestBuildOutlookSkipsCreatedAndOverdue(t *testing.T) {
	plan := outlookPlan(1, "TV", 300_00, 3, 0, 2026, 10) // Oct, Nov, Dec at 100
	o, err := BuildOutlook([]*Plan{plan}, map[int64][]int{1: {2}}, 2026, 12, 2)
	if err != nil {
		t.Fatal(err)
	}
	// Parcel 1 (Oct) is overdue and ungenerated, parcel 2 is created: only parcel 3 (Dec) counts.
	if o.TotalPending != 100_00 || o.Months[0].Total != 100_00 || o.Months[1].Total != 0 {
		t.Errorf("outlook = %+v", o)
	}
}

func TestBuildOutlookEmpty(t *testing.T) {
	o, err := BuildOutlook(nil, nil, 2026, 12, 3)
	if err != nil || o.Peak != nil || o.TotalPending != 0 || len(o.Months) != 3 {
		t.Errorf("outlook = %+v err %v", o, err)
	}
}
