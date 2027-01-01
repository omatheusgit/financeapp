package loans

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// "É fiado" on a new card purchase links the plan before any installment exists: the job creates
// them month by month, and none of the lent part may count as the user's spending in its month.
func TestInstallmentsPostedInLaterMonthsAreNotTheUsersSpending(t *testing.T) {
	for _, tc := range []struct {
		name            string
		principal, mine int64 // mine is the user's share of each installment
	}{
		{"whole purchase", 0, 0},
		{"part of it", 30000, 20000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := startBase(t)
			linkedAt := at(2027, 1, 15)

			plan := &installments.Plan{Uid: b.uid, Description: "Viagem", TotalAmount: 90000, Count: 3, AccountId: b.card.AccountId,
				CategoryId: b.expenseCategory, NextDueYear: 2027, NextDueMonth: 2, DueDay: 10, TimezoneUtcOffset: -180}
			if err := (installments.XormStore{}).AddPlan(b.c, plan); err != nil {
				t.Fatal(err)
			}
			if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: tc.principal, SourcePlanId: plan.PlanId}, "", linkedAt); err != nil {
				t.Fatal(err)
			}
			balance := b.balance(b.card)

			// the projection learns the lent part before the installment exists
			others, err := Default.PlanOthers(b.c, plan, 1, 30000)
			if err != nil {
				t.Fatal(err)
			}
			want(t, "lent part to come", others, 30000-tc.mine)

			for posted, month := range []int{2, 3, 4} {
				// every user at once, as the background job runs it
				res, err := installments.Default.GenerateDue(b.c, 0, at(2027, month, 15))
				if err != nil || res.Created != 1 || len(res.Errors) != 0 {
					t.Fatalf("month %d: %+v %v", month, res, err)
				}

				// Home and Reports
				filter, err := thirdparty.ExcludeFilter(b.c, b.uid)
				if err != nil {
					t.Fatal(err)
				}
				from, to := limits.MonthRange(2027, month, brt)
				monthTotal := func(mineOnly bool) (total int64) {
					f := filter
					if !mineOnly {
						f = nil
					}
					_, out, err := services.Transactions.GetAccountsTotalIncomeAndExpense(b.c, b.uid, from, to, nil, nil, f, brt, false)
					if err != nil {
						t.Fatal(err)
					}
					for _, v := range out {
						total += v.Int64()
					}
					return total
				}
				want(t, "reports, own and all", monthTotal(true), monthTotal(false), tc.mine, int64(30000))

				spent, _, err := limits.BaseSpending{}.ExpenseByCategory(b.c, b.uid, 2027, month, brt)
				if err != nil {
					t.Fatal(err)
				}
				want(t, "limits", spent[b.expenseCategory], tc.mine)

				history, err := forecast.BaseHistory{}.MonthTotals(b.c, b.uid, 2027, month, "BRL", time.FixedZone("brt", -3*3600))
				if err != nil {
					t.Fatal(err)
				}
				want(t, "forecast history", history.Expense, tc.mine)

				tagged, err := thirdparty.AccountTotal(b.c, b.uid, b.card.AccountId, time.Unix(from, 0), time.Unix(to, 0))
				if err != nil {
					t.Fatal(err)
				}
				want(t, "lent part on the card", tagged, 30000-tc.mine)

				// the card still owes the whole installment
				want(t, "card balance", balance-b.balance(b.card), int64(posted+1)*30000)

				// correcting the purchase between two installments keeps the split
				stored, err := (installments.XormStore{}).GetPlan(b.c, b.uid, plan.PlanId)
				if err != nil {
					t.Fatal(err)
				}
				changed, err := installments.ApplyChange(stored, &installments.AddPlanRequest{Description: "Viagem corrigida",
					TotalAmount: stored.TotalAmount, Count: stored.Count, AlreadyPaid: stored.AlreadyPaid, AccountId: stored.AccountId,
					CategoryId: stored.CategoryId, NextDueYear: stored.NextDueYear, NextDueMonth: stored.NextDueMonth,
					DueDay: 12, TimezoneUtcOffset: stored.TimezoneUtcOffset}, true)
				if err != nil {
					t.Fatal(err)
				}
				if err := (installments.XormStore{}).UpdatePlan(b.c, changed); err != nil {
					t.Fatal(err)
				}
			}

			want(t, "no unlinked", len(b.summary(at(2027, 4, 15)).Unlinked), 0)
		})
	}
}
