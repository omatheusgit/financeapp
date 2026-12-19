package taxrules

import (
	"testing"
	"time"
)

func d(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 12, 0, 0, 0, time.UTC) }

func TestIofTable(t *testing.T) {
	// Decreto 6.306/2007, Anexo: one row per day.
	want := map[int]int{0: 96, 1: 96, 2: 93, 3: 90, 4: 86, 10: 66, 15: 50, 16: 46, 20: 33, 28: 6, 29: 3, 30: 0, 31: 0, 400: 0}
	for days, pct := range want {
		got, norm := IofPercent(Regressive, days, d(2027, 3, 1))
		if got != pct || norm == "" {
			t.Fatalf("day %d: got %d (%q), want %d", days, got, norm, pct)
		}
	}

	for _, p := range []string{Savings, Lca} {
		if got, norm := IofPercent(p, 5, d(2027, 3, 1)); got != 0 || norm != "" {
			t.Fatalf("%s pays IOF: %d %q", p, got, norm)
		}
	}
	if got, _ := IofPercent(Lci, 5, d(2027, 3, 1)); got != 83 {
		t.Fatalf("LCI day 5: %d", got)
	}

	// The table falls every day, never rises.
	for i := 1; i < len(IofRules[0].Percent); i++ {
		if IofRules[0].Percent[i] >= IofRules[0].Percent[i-1] {
			t.Fatalf("table not decreasing at day %d", i+1)
		}
	}
}

func TestCompute(t *testing.T) {
	cases := []struct {
		name         string
		product      string
		deposit, at  time.Time
		gain         int64
		wantDays     int
		wantIofPct   int
		wantIrBp     int
		wantIof      int64
		wantIr       int64
		wantNextBp   int
		wantNextDate string
		wantFreeDate string
	}{
		// 10 days: IOF 66% of 10.00 = 6.60; IR 22.5% of 3.40 = 0.765 -> 0.77
		{"CDB redeemed on day 10", Regressive, d(2027, 1, 1), d(2027, 1, 11), 1000, 10, 66, 2250, 660, 77, 2000, "2027-07-01", "2027-01-31"},
		{"CDB day 30: no IOF", Regressive, d(2027, 1, 1), d(2027, 1, 31), 1000, 30, 0, 2250, 0, 225, 2000, "2027-07-01", "2027-01-31"},
		{"CDB day 180 still 22.5%", Regressive, d(2027, 1, 1), d(2027, 6, 30), 10000, 180, 0, 2250, 0, 2250, 2000, "2027-07-01", "2027-01-31"},
		{"CDB day 181 is 20%", Regressive, d(2027, 1, 1), d(2027, 7, 1), 10000, 181, 0, 2000, 0, 2000, 1750, "2027-12-28", "2027-01-31"},
		{"CDB day 361 is 17.5%", Regressive, d(2027, 1, 1), d(2027, 12, 28), 10000, 361, 0, 1750, 0, 1750, 1500, "2028-12-22", "2027-01-31"},
		{"CDB day 721 is 15%", Regressive, d(2027, 1, 1), d(2028, 12, 22), 10000, 721, 0, 1500, 0, 1500, 0, "", "2027-01-31"},
		{"poupança is exempt", Savings, d(2027, 1, 1), d(2027, 1, 11), 1000, 10, 0, 0, 0, 0, 0, "", ""},
		// Lei 15.588/2026, art. 38: titles issued until 31/12/2026 stay exempt.
		{"LCA issued in 2026 stays exempt", Lca, d(2026, 12, 31), d(2027, 6, 1), 10000, 152, 0, 0, 0, 0, 0, "", ""},
		{"LCA issued in 2027 pays 5%", Lca, d(2027, 1, 1), d(2027, 6, 1), 10000, 151, 0, 500, 0, 500, 0, "", ""},
		// LCI in 2027, day 5: IOF 83% of 10.00 = 8.30; IR 5% of 1.70 = 0.085 -> 0.09
		{"LCI issued in 2027 on day 5", Lci, d(2027, 2, 1), d(2027, 2, 6), 1000, 5, 83, 500, 830, 9, 0, "", "2027-03-03"},
		{"no gain, no tax", Regressive, d(2027, 1, 1), d(2027, 1, 2), 0, 1, 96, 2250, 0, 0, 2000, "2027-07-01", "2027-01-31"},
		{"redeemed before deposit counts as day 0", Regressive, d(2027, 1, 2), d(2027, 1, 1), 100, 0, 96, 2250, 96, 1, 2000, "2027-07-02", "2027-02-01"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Compute(tc.product, tc.deposit, tc.at, tc.gain)
			if got.DaysHeld != tc.wantDays || got.IofPercent != tc.wantIofPct || got.IrRateBp != tc.wantIrBp ||
				got.Iof != tc.wantIof || got.Ir != tc.wantIr || got.NextIrRateBp != tc.wantNextBp ||
				got.NextIrDate != tc.wantNextDate || got.IofFreeDate != tc.wantFreeDate {
				t.Fatalf("got %+v", got)
			}
			if got.IrNorm == "" {
				t.Fatal("income tax rule without norm")
			}
		})
	}
}

// Every product has exactly one income tax rule for any issue date, so a change of law never
// leaves a gap or an overlap.
func TestIrRulesCoverEveryIssueDate(t *testing.T) {
	for _, p := range []string{Regressive, Savings, Lci, Lca} {
		for _, issue := range []time.Time{d(2010, 1, 1), d(2026, 12, 31), d(2027, 1, 1), d(2040, 1, 1)} {
			n := 0
			for i := range IrRules {
				if has(IrRules[i].Products, p) && within(date(issue), IrRules[i].IssuedFrom, IrRules[i].IssuedTo) {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("%s issued %s: %d rules", p, issue.Format(DateLayout), n)
			}
		}
	}
}
