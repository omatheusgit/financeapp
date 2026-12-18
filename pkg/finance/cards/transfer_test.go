package cards

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type fakeTransfers struct {
	created    map[int64]PaymentTransfer
	deleted    []int64
	nextId     int64
	categoryId int64
	failCreate error
}

func (f *fakeTransfers) DefaultCategoryId(_ context.Context, _ int64) (int64, error) {
	return f.categoryId, nil
}

func (f *fakeTransfers) CreateTransfer(_ context.Context, p PaymentTransfer) (int64, error) {
	if f.failCreate != nil {
		return 0, f.failCreate
	}
	f.nextId++
	id := 5000 + f.nextId
	f.created[id] = p
	return id, nil
}

func (f *fakeTransfers) DeleteTransfer(_ context.Context, uid, transactionId int64) error {
	p, ok := f.created[transactionId]
	if !ok || p.Uid != uid {
		return errs.ErrTransactionNotFound
	}
	delete(f.created, transactionId)
	f.deleted = append(f.deleted, transactionId)
	return nil
}

var payNow = date(2027, time.January, 8)

func payReq(source int64) MarkPaidRequest {
	return MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 4500, PaidUnixTime: payNow.Unix(), CreateTransfer: true, SourceAccountId: source}
}

func configuredService(t *testing.T) (*Service, *fakeStore, *fakeTransfers) {
	t.Helper()
	svc, store := newService()
	if _, e := svc.SaveSettings(context.Background(), userA, cardA, 3, 10); e != nil {
		t.Fatal(e)
	}
	return svc, store, svc.Transfers.(*fakeTransfers)
}

func TestMarkPaidCreatesTransferOnce(t *testing.T) {
	svc, store, transfers := configuredService(t)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		view, e := svc.MarkPaid(ctx, userA, payReq(11), payNow, brt)
		if e != nil {
			t.Fatalf("call %d: %v", i, e)
		}
		if len(transfers.created) != 1 {
			t.Fatalf("call %d: %d transfers created, want 1", i, len(transfers.created))
		}
		if view.Status != StatusPaid || !view.PaymentTransferCreated || view.PaymentTransactionId != 5001 {
			t.Fatalf("call %d: view = %+v", i, view)
		}
	}

	p := transfers.created[5001]
	want := PaymentTransfer{Uid: userA, SourceAccountId: 11, CardAccountId: cardA, CategoryId: 300, Amount: 4500, UnixTime: payNow.Unix(), TimezoneUtcOffset: -180, Comment: "Pagamento da fatura 01/2027"}
	if p != want {
		t.Fatalf("transfer = %+v, want %+v", p, want)
	}
	if len(store.statements) != 1 || !store.statements[0].PaymentTransferCreated || store.statements[0].PaymentTransactionId != 5001 {
		t.Fatalf("rows = %+v", store.statements)
	}

	// A plain "mark paid" or a link request keeps the created transfer too.
	if _, e := svc.MarkPaid(ctx, userA, MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 1, PaidUnixTime: payNow.Unix(), PaymentTransactionId: 900}, payNow, brt); e != nil {
		t.Fatal(e)
	}
	if row := store.statements[0]; row.PaymentTransactionId != 5001 || row.PaidAmount != 4500 || len(transfers.created) != 1 {
		t.Fatalf("created transfer replaced: %+v", row)
	}
}

func TestMarkPaidTransferRejects(t *testing.T) {
	cases := []struct {
		name string
		uid  int64
		req  func() MarkPaidRequest
		want *errs.Error
	}{
		{"other currency", userA, func() MarkPaidRequest { return payReq(12) }, errs.ErrAccountCurrencyInvalid},
		{"hidden source", userA, func() MarkPaidRequest { return payReq(13) }, errs.ErrCannotAddTransactionToHiddenAccount},
		{"parent source", userA, func() MarkPaidRequest { return payReq(14) }, errs.ErrCannotAddTransactionToParentAccount},
		{"other user's source", userA, func() MarkPaidRequest { return payReq(21) }, errs.ErrAccountNotFound},
		{"missing source", userA, func() MarkPaidRequest { return payReq(999) }, errs.ErrAccountNotFound},
		{"card as source", userA, func() MarkPaidRequest { return payReq(cardA) }, errs.ErrTransactionSourceAndDestinationIdCannotBeEqual},
		{"other user's card", userB, func() MarkPaidRequest { return payReq(21) }, errs.ErrAccountNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store, transfers := configuredService(t)
			if _, e := svc.MarkPaid(context.Background(), tc.uid, tc.req(), payNow, brt); e != tc.want {
				t.Fatalf("err = %v, want %v", e, tc.want)
			}
			if len(transfers.created) != 0 || len(store.statements) != 0 {
				t.Fatalf("created = %d, rows = %d", len(transfers.created), len(store.statements))
			}
		})
	}

	invalid := []struct {
		name string
		mod  func(r *MarkPaidRequest)
	}{
		{"no source", func(r *MarkPaidRequest) { r.SourceAccountId = 0 }},
		{"zero amount", func(r *MarkPaidRequest) { r.PaidAmount = 0 }},
		{"link and create", func(r *MarkPaidRequest) { r.PaymentTransactionId = 900 }},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			svc, store, transfers := configuredService(t)
			r := payReq(11)
			tc.mod(&r)
			if _, e := svc.MarkPaid(context.Background(), userA, r, payNow, brt); e == nil {
				t.Fatal("accepted")
			}
			if len(transfers.created) != 0 || len(store.statements) != 0 {
				t.Fatalf("created = %d, rows = %d", len(transfers.created), len(store.statements))
			}
		})
	}
}

func TestMarkPaidTransferFailureRollsBack(t *testing.T) {
	cases := []struct {
		name       string
		categoryId int64
		failCreate error
		want       *errs.Error
	}{
		{"no transfer category", 0, nil, errs.ErrTransactionCategoryNotFound},
		{"base service refuses", 300, errs.ErrCannotAddTransactionToHiddenAccount, errs.ErrCannotAddTransactionToHiddenAccount},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store, transfers := configuredService(t)
			transfers.categoryId = tc.categoryId
			transfers.failCreate = tc.failCreate

			if _, e := svc.MarkPaid(context.Background(), userA, payReq(11), payNow, brt); e != tc.want {
				t.Fatalf("err = %v, want %v", e, tc.want)
			}
			row := store.statements[0]
			if row.Status == StatusPaid || row.PaymentTransferCreated || row.PaymentTransactionId != 0 || row.PaidAmount != 0 {
				t.Fatalf("row not rolled back: %+v", row)
			}

			// It works once the cause is gone.
			transfers.categoryId, transfers.failCreate = 300, nil
			if _, e := svc.MarkPaid(context.Background(), userA, payReq(11), payNow, brt); e != nil || len(transfers.created) != 1 {
				t.Fatalf("retry: err = %v, created = %d", e, len(transfers.created))
			}
		})
	}
}

func TestUnmarkDeletesOnlyCreatedTransfer(t *testing.T) {
	cases := []struct {
		name          string
		req           MarkPaidRequest
		deletesStored bool
	}{
		{"created by the module", payReq(11), true},
		{"linked by the user", MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 4500, PaidUnixTime: payNow.Unix(), PaymentTransactionId: 900}, false},
		{"no transfer", MarkPaidRequest{AccountId: cardA, Year: 2027, Month: 1, PaidAmount: 4500, PaidUnixTime: payNow.Unix()}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store, transfers := configuredService(t)
			ctx := context.Background()

			// Another statement's transfer must survive.
			other := payReq(11)
			other.Month = 2
			otherView, e := svc.MarkPaid(ctx, userA, other, payNow, brt)
			if e != nil || otherView.PaymentTransactionId == 0 {
				t.Fatalf("other statement: err = %v, view = %+v", e, otherView)
			}

			view, e := svc.MarkPaid(ctx, userA, tc.req, payNow, brt)
			if e != nil {
				t.Fatal(e)
			}
			storedId := view.PaymentTransactionId

			view, e = svc.Unmark(ctx, userA, cardA, 2027, 1, payNow, brt)
			if e != nil {
				t.Fatal(e)
			}
			if view.Status == StatusPaid || view.PaymentTransactionId != 0 || view.PaymentTransferCreated {
				t.Fatalf("view = %+v", view)
			}

			var want []int64
			if tc.deletesStored {
				want = []int64{storedId}
			}
			if len(transfers.deleted) != len(want) || (len(want) == 1 && transfers.deleted[0] != want[0]) {
				t.Fatalf("deleted = %v, want %v", transfers.deleted, want)
			}
			if _, ok := transfers.created[otherView.PaymentTransactionId]; !ok {
				t.Fatal("other statement's transfer was deleted")
			}
			row, _ := store.GetStatement(ctx, userA, cardA, 2027, 1)
			if row.PaymentTransferCreated || row.PaymentTransactionId != 0 || row.PaidAmount != 0 {
				t.Fatalf("row = %+v", row)
			}

			// Unmarking twice deletes nothing more.
			if _, e := svc.Unmark(ctx, userA, cardA, 2027, 1, payNow, brt); e != nil || len(transfers.deleted) != len(want) {
				t.Fatalf("second unmark: err = %v, deleted = %v", e, transfers.deleted)
			}
		})
	}
}

func TestTransferDeletedByHandIsCreatedAgain(t *testing.T) {
	svc, store, transfers := configuredService(t)
	ctx := context.Background()

	if _, e := svc.MarkPaid(ctx, userA, payReq(11), payNow, brt); e != nil {
		t.Fatal(e)
	}
	delete(transfers.created, 5001) // the user deletes the transfer in the transaction list

	view, e := svc.MarkPaid(ctx, userA, payReq(11), payNow, brt)
	if e != nil {
		t.Fatal(e)
	}
	if view.PaymentTransactionId != 5002 || len(transfers.created) != 1 || store.statements[0].PaymentTransactionId != 5002 {
		t.Fatalf("view = %+v, created = %v", view, transfers.created)
	}
}

func TestUnmarkFreesStaleClaim(t *testing.T) {
	svc, store, transfers := configuredService(t)
	ctx := context.Background()

	// A request claimed the statement and stopped before creating the transfer.
	store.statements = append(store.statements, &Statement{StatementId: 77, Uid: userA, AccountId: cardA, ReferenceYear: 2027, ReferenceMonth: 1, Status: StatusClosed, PaymentTransferCreated: true})

	if _, e := svc.MarkPaid(ctx, userA, payReq(11), payNow, brt); e == nil {
		t.Fatal("marked paid while another request holds the claim")
	}
	if _, e := svc.Unmark(ctx, userA, cardA, 2027, 1, payNow, brt); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.MarkPaid(ctx, userA, payReq(11), payNow, brt); e != nil || len(transfers.created) != 1 {
		t.Fatalf("after unmark: err = %v, created = %d", e, len(transfers.created))
	}
}

func TestPaymentDoesNotChangeStatementAmount(t *testing.T) {
	svc, _, transfers := configuredService(t)
	ctx := context.Background()

	before, _ := svc.ListCards(ctx, userA, 2027, 1, payNow, brt)
	// Pay inside the statement period, so the transfer falls among the card's transactions.
	req := payReq(11)
	req.PaidUnixTime = date(2026, time.December, 20).Unix()
	if _, e := svc.MarkPaid(ctx, userA, req, payNow, brt); e != nil {
		t.Fatal(e)
	}
	if len(transfers.created) != 1 {
		t.Fatal("no transfer created")
	}
	after, _ := svc.ListCards(ctx, userA, 2027, 1, payNow, brt)

	if before[0].Statement.Amount != 4500 || after[0].Statement.Amount != before[0].Statement.Amount {
		t.Fatalf("amount before = %d, after = %d", before[0].Statement.Amount, after[0].Statement.Amount)
	}
}

func TestPickTransferCategory(t *testing.T) {
	transfer := models.CATEGORY_TYPE_TRANSFER
	parent := func(id int64, hidden bool) *models.TransactionCategory {
		return &models.TransactionCategory{CategoryId: id, Type: transfer, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Hidden: hidden}
	}
	sub := func(id, parentId int64, name string, icon int64, hidden bool) *models.TransactionCategory {
		return &models.TransactionCategory{CategoryId: id, Type: transfer, ParentCategoryId: parentId, Name: name, Icon: icon, Hidden: hidden}
	}

	cases := []struct {
		name       string
		categories []*models.TransactionCategory
		want       int64
	}{
		{"none", nil, 0},
		{"only a primary category", []*models.TransactionCategory{parent(1, false)}, 0},
		{"preset by icon", []*models.TransactionCategory{parent(1, false), sub(2, 1, "Transferência", 900, false), sub(3, 1, "Fatura", 980, false)}, 3},
		{"preset by name", []*models.TransactionCategory{parent(1, false), sub(2, 1, "Transferência", 900, false), sub(3, 1, "Fatura do Cartão de Crédito", 1, false)}, 3},
		{"first visible otherwise", []*models.TransactionCategory{parent(1, false), sub(2, 1, "Oculta", 900, true), sub(3, 1, "Transferência", 900, false)}, 3},
		{"hidden preset skipped", []*models.TransactionCategory{parent(1, false), sub(2, 1, "Transferência", 900, false), sub(3, 1, "Credit Card Repayment", 980, true)}, 2},
		{"hidden parent skipped", []*models.TransactionCategory{parent(1, true), sub(2, 1, "Credit Card Repayment", 980, false), parent(4, false), sub(5, 4, "Outra", 1, false)}, 5},
		{"expense category ignored", []*models.TransactionCategory{{CategoryId: 9, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 8, Icon: 980}}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := PickTransferCategory(tc.categories); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}
