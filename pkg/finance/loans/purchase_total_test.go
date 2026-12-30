package loans

import (
	"errors"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
)

// editTotal corrects the total of a purchase, as modify.json does.
func (b *base) editTotal(plan *installments.Plan, total int64) error {
	changed := *plan
	changed.TotalAmount = total
	return (installments.XormStore{}).UpdatePlan(b.c, &changed)
}

func (b *base) purchase(total int64) *installments.Plan {
	plan := &installments.Plan{Uid: b.uid, Description: "Viagem", TotalAmount: total, Count: 3, AccountId: b.card.AccountId,
		CategoryId: b.expenseCategory, NextDueYear: 2027, NextDueMonth: 2, DueDay: 10, TimezoneUtcOffset: -180}
	if err := (installments.XormStore{}).AddPlan(b.c, plan); err != nil {
		b.t.Fatal(err)
	}
	return plan
}

// lentAbove returns the lent amount the refusal carries.
func lentAbove(t *testing.T, err error) int64 {
	var apiErr *errs.Error
	if !errors.As(err, &apiErr) || apiErr.Code() != ErrPurchaseBelowLent.Code() {
		t.Fatalf("got %v, want %v", err, ErrPurchaseBelowLent)
	}
	return apiErr.Context.(map[string]any)["lentAmount"].(int64)
}

func TestAPurchaseIsNeverWorthLessThanWhatWasLent(t *testing.T) {
	b := startBase(t)
	now := at(2027, 1, 15)
	plan := b.purchase(90000)

	added, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 60000, SourcePlanId: plan.PlanId}, "", now)
	if err != nil {
		t.Fatal(err)
	}

	want(t, "below", lentAbove(t, b.editTotal(plan, 59999)), int64(60000))
	stored, err := (installments.XormStore{}).GetPlan(b.c, b.uid, plan.PlanId)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "nothing saved", stored.TotalAmount, int64(90000))
	want(t, "equal", b.editTotal(plan, 60000), nil)

	// a payment does not lower what was lent, and giving up does not either
	if _, err := Default.AddPayment(b.c, b.uid, PaymentRequest{Id: added.View.LoanId, Amount: 10000, AccountId: b.checking.AccountId}, "", now); err != nil {
		t.Fatal(err)
	}
	if _, err := Default.WriteOff(b.c, b.uid, WriteOffRequest{Id: added.View.LoanId, AccountId: b.checking.AccountId}, "", now); err != nil {
		t.Fatal(err)
	}
	stored.TotalAmount = 60000
	want(t, "still held", lentAbove(t, b.editTotal(stored, 59999)), int64(60000))

	// the advice of the message: the record goes first, and the purchase is recorded again
	if _, err := Default.Delete(b.c, b.uid, added.View.LoanId, now); err != nil {
		t.Fatal(err)
	}
	want(t, "a deleted record with history still splits, so it holds", lentAbove(t, b.editTotal(stored, 30000)), int64(60000))

	// a new record on the same purchase takes the deleted one's place: only its amount counts
	if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 50000, SourcePlanId: plan.PlanId}, "", now); err != nil {
		t.Fatal(err)
	}
	want(t, "replaced", lentAbove(t, b.editTotal(stored, 49999)), int64(50000))
	want(t, "replaced, equal", b.editTotal(stored, 50000), nil)

	// a record deleted before anything happened was a mistake and holds nothing
	mistake := b.purchase(90000)
	wrong, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourcePlanId: mistake.PlanId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Default.Delete(b.c, b.uid, wrong.View.LoanId, now); err != nil {
		t.Fatal(err)
	}
	want(t, "a mistake does not hold the total", b.editTotal(mistake, 30000), nil)

	again := b.purchase(30000)
	relinked, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourcePlanId: again.PlanId}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "registered again", relinked.View.PrincipalAmount, int64(30000))
}

// Raising the total keeps what was lent: the difference is the user's own, in every installment.
func TestARaisedPurchaseTotalIsTheUsersOwnShare(t *testing.T) {
	b := startBase(t)
	plan := b.purchase(90000)

	if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, SourcePlanId: plan.PlanId}, "", at(2027, 1, 15)); err != nil {
		t.Fatal(err)
	}
	want(t, "raised", b.editTotal(plan, 120000), nil)

	res, err := installments.Default.GenerateDue(b.c, b.uid, at(2027, 4, 15))
	if err != nil || res.Created != 3 || len(res.Errors) != 0 {
		t.Fatalf("generate: %+v %v", res, err)
	}
	_, expense := b.own()
	want(t, "own share, card, owed", expense, b.cardTotal(), b.summary(at(2027, 4, 15)).TotalRemaining, int64(30000), int64(120000), int64(90000))
}
