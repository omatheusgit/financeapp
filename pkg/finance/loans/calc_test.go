package loans

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestInterest(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      string
		principal int64
		rateBp    int
		total     int64
		count     int
		want      int64
		wantErr   bool
	}{
		{"none", InterestNone, 100000, 500, 0, 3, 0, false},
		{"10% a month for 3 months", InterestMonthly, 100000, 1000, 0, 3, 30000, false},
		{"100% a year for 6 months", InterestYearly, 100000, 10000, 0, 6, 50000, false},
		{"rounds half up", InterestMonthly, 50, 100, 0, 1, 1, false},
		{"rounds down below half", InterestMonthly, 49, 100, 0, 1, 0, false},
		{"custom total", InterestTotal, 100000, 0, 115000, 1, 15000, false},
		{"total below principal", InterestTotal, 100000, 0, 99999, 1, 0, true},
		{"negative rate", InterestMonthly, 100000, -1, 0, 1, 0, true},
		{"above the largest amount", InterestMonthly, MaxAmount, 1, 0, 60, 0, true},
		{"unknown mode", "compound", 100000, 1, 0, 1, 0, true},
		{"no principal", InterestNone, 0, 0, 0, 1, 0, true},
		{"too many installments", InterestNone, 100, 0, 0, 61, 0, true},
	} {
		got, err := Interest(tc.mode, tc.principal, tc.rateBp, tc.total, tc.count)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("%s: got %d, %v", tc.name, got, err)
		}
	}
}

func TestTerms(t *testing.T) {
	for _, tc := range []struct {
		name  string
		terms Terms
		ok    bool
	}{
		{"quick mark without a name", Terms{}, true},
		{"due day with its first month", Terms{Count: 3, DueDay: 31, FirstDueYear: 2027, FirstDueMonth: 1}, true},
		{"due day without a month", Terms{DueDay: 5}, false},
		{"due day 32", Terms{DueDay: 32, FirstDueYear: 2027, FirstDueMonth: 1}, false},
		{"negative count", Terms{Count: -1}, false},
		{"61 installments", Terms{Count: 61}, false},
		{"less than a centavo per installment", Terms{Count: 60}, true},
		{"long name", Terms{Person: strings.Repeat("a", MaxPersonLength+1)}, false},
	} {
		loan := &Loan{PrincipalAmount: 100}
		if err := tc.terms.apply(loan); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}

	if err := (Terms{Count: 3}).apply(&Loan{PrincipalAmount: 2}); err == nil {
		t.Error("2 centavos in 3 parts must fail")
	}
}

func pay(amount int64) *Event   { return &Event{Kind: EventPayment, Amount: amount} }
func extra(amount int64) *Event { return &Event{Kind: EventInterest, Amount: amount} }

func TestCompute(t *testing.T) {
	today := time.Date(2027, 2, 28, 15, 0, 0, 0, time.UTC)
	monthly := Loan{PrincipalAmount: 10000, InstallmentCount: 3, DueDay: 31, FirstDueYear: 2027, FirstDueMonth: 1, Status: StatusOpen}
	noDate := Loan{PrincipalAmount: 30000, InstallmentCount: 3, Status: StatusOpen}
	lost := noDate
	lost.Status = StatusWrittenOff

	for _, tc := range []struct {
		name   string
		loan   Loan
		events []*Event
		want   string // total/received/remaining state: amount-paid-date-state ...
	}{
		{"leftover cents first, day clamped", monthly, nil,
			"10000/0/10000 late: 3334-0-2027-01-31-late 3333-0-2027-02-28-due_today 3333-0-2027-03-31-upcoming"},
		{"partial payment fills in order", monthly, []*Event{pay(5000)},
			"10000/5000/5000 due_today: 3334-3334-2027-01-31-paid 3333-1666-2027-02-28-due_today 3333-0-2027-03-31-upcoming"},
		{"all paid", monthly, []*Event{pay(10000)},
			"10000/10000/0 received: 3334-3334-2027-01-31-paid 3333-3333-2027-02-28-paid 3333-3333-2027-03-31-paid"},
		{"extra interest spares paid parts", noDate, []*Event{pay(20000), extra(1001)},
			"31001/20000/11001 open: 10000-10000--paid 10000-10000--paid 11001-0--upcoming"},
		{"extra interest split over the open parts", noDate, []*Event{pay(5000), extra(1000)},
			"31000/5000/26000 open: 10334-5000--partial 10333-0--upcoming 10333-0--upcoming"},
		{"extra interest after everything was paid", noDate, []*Event{pay(30000), extra(500)},
			"30500/30000/500 open: 10000-10000--paid 10000-10000--paid 10500-10000--partial"},
		{"written off leaves nothing to receive", lost, []*Event{pay(10000)},
			"30000/10000/0 written_off: 10000-10000--paid 10000-0--written_off 10000-0--written_off"},
	} {
		totals, list, err := Compute(&tc.loan, tc.events, today)
		if err != nil {
			t.Fatal(err)
		}

		got := fmt.Sprintf("%d/%d/%d %s:", totals.Total, totals.Received, totals.Remaining, loanState(&tc.loan, totals, list))
		for _, i := range list {
			got += fmt.Sprintf(" %d-%d-%s-%s", i.Amount, i.PaidAmount, i.DueDate, i.State)
		}
		if got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
}

func TestSplitPayment(t *testing.T) {
	for _, tc := range []struct{ principal, received, amount, wantPrincipal, wantInterest int64 }{
		{1000, 0, 400, 400, 0},
		{1000, 800, 500, 200, 300},
		{1000, 1000, 100, 0, 100},
		{1000, 1200, 100, 0, 100},
	} {
		p, i := SplitPayment(tc.principal, tc.received, tc.amount)
		if p != tc.wantPrincipal || i != tc.wantInterest {
			t.Errorf("%+v: got %d %d", tc, p, i)
		}
	}
}

func TestInstallmentShare(t *testing.T) {
	for _, tc := range []struct {
		principal, total int64
		count            int
		want             string
	}{
		{50000, 100000, 3, "[16667 16666 16667]"},
		{100000, 100000, 3, "[33334 33333 33333]"},
		{1, 100, 3, "[0 0 1]"},
		{200, 100, 2, "[50 50]"},
		{MaxAmount - 1, MaxAmount, 1, "[99999999998]"},
	} {
		var shares []int64
		for n := 1; n <= tc.count; n++ {
			share, err := InstallmentShare(tc.principal, tc.total, tc.count, n)
			if err != nil {
				t.Fatal(err)
			}
			shares = append(shares, share)
		}
		if got := fmt.Sprint(shares); got != tc.want {
			t.Errorf("%+v: got %s", tc, got)
		}
	}
}
