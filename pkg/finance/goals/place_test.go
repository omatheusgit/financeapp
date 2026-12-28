package goals

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

const (
	checking int64 = 11
	wallet   int64 = 12
	jarId    int64 = 13
	dollars  int64 = 14
	card     int64 = 15
)

// bank is a fake of the base ledger, the savings boxes and everything that writes to them.
type bank struct {
	*fakeLedger
	boxes   map[int64]JarValue
	nextTx  int64
	failBox error
	removed []string
}

func (b *bank) BoxAccountIds(context.Context, int64) ([]int64, error) {
	var ids []int64
	for id := range b.boxes {
		ids = append(ids, id)
	}
	return ids, nil
}

func (b *bank) JarValue(_ context.Context, _, id int64, _ time.Time) (JarValue, error) {
	return b.boxes[id], nil
}

func (b *bank) account(id int64, category models.AccountCategory, currency string, balance int64) {
	b.accounts[id] = alice
	b.details[id] = &models.Account{AccountId: id, Uid: alice, Category: category, Currency: currency, Balance: balance, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}
}

func (b *bank) DefaultCategoryId(context.Context, int64, string) (int64, error) { return 5, nil }

func (b *bank) Create(_ context.Context, t savings.NewTransaction) (int64, error) {
	b.nextTx += 2
	out, in := b.nextTx, b.nextTx+1
	at := t.UnixTime * 1000
	b.txs[out] = &models.Transaction{TransactionId: out, Uid: t.Uid, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, AccountId: t.OtherAccountId, RelatedAccountId: t.BoxAccountId, Amount: t.Amount, RelatedId: in, TransactionTime: at}
	b.txs[in] = &models.Transaction{TransactionId: in, Uid: t.Uid, Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, AccountId: t.BoxAccountId, Amount: t.Amount, RelatedId: out, TransactionTime: at}
	b.details[t.OtherAccountId].Balance -= t.Amount
	b.details[t.BoxAccountId].Balance += t.Amount
	return in, nil
}

func (b *bank) Delete(context.Context, int64, int64) error {
	b.removed = append(b.removed, "transaction")
	return nil
}

func (b *bank) SaveBox(_ context.Context, _ int64, in savings.BoxInput, _ time.Time) (*savings.BoxView, error) {
	if b.failBox != nil {
		return nil, b.failBox
	}
	b.boxes[in.AccountId] = JarValue{Value: in.InitialBalance, Net: in.InitialBalance}
	b.details[in.AccountId].Balance = in.InitialBalance
	return &savings.BoxView{Expected: in.InitialBalance}, nil
}

func (b *bank) DeleteBox(_ context.Context, _, id int64, _ savings.DeleteInput, _ time.Time) (int64, error) {
	delete(b.boxes, id)
	b.removed = append(b.removed, "box")
	return 0, nil
}

func (b *bank) CreateSavingsAccount(_ context.Context, _ int64, a NewAccount, _ time.Time) (int64, error) {
	b.account(90, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, a.Currency, 0)
	return 90, nil
}

func (b *bank) DeleteAccount(_ context.Context, _, id int64) error {
	delete(b.accounts, id)
	delete(b.details, id)
	b.removed = append(b.removed, "account")
	return nil
}

func newBank() (*Service, *fakeStore, *bank) {
	s, store := newTestService()
	b := &bank{fakeLedger: s.Ledger.(*fakeLedger), boxes: map[int64]JarValue{jarId: {Value: 50000, Net: 48000}}, nextTx: 1000}
	b.details = map[int64]*models.Account{}
	b.account(checking, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "BRL", 100000)
	b.account(wallet, models.ACCOUNT_CATEGORY_CASH, "BRL", 100000)
	b.account(jarId, models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, "BRL", 50000)
	b.account(dollars, models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, "USD", 100000)
	b.account(card, models.ACCOUNT_CATEGORY_CREDIT_CARD, "BRL", -100)
	s.Jars, s.Writer, s.Boxes, s.Accounts = b, b, b, b
	return s, store, b
}

func yes() *bool           { v := true; return &v }
func no() *bool            { v := false; return &v }
func cents(v int64) *int64 { return &v }

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func get(t *testing.T, s *Service, id int64) *GoalWithProgress {
	t.Helper()
	return must[*GoalWithProgress](t)(s.GetGoal(context.Background(), alice, id, time.Now()))
}

func goalWith(t *testing.T, s *Service, in GoalInput) *Goal {
	t.Helper()
	if in.Name == "" {
		in.Name = "Meta"
	}
	if in.TargetAmount == 0 {
		in.TargetAmount = 80000
	}
	return must[*Goal](t)(s.AddGoal(context.Background(), alice, in))
}

func input(g *Goal) GoalInput {
	return GoalInput{Name: g.Name, TargetAmount: g.TargetAmount, InitialAmount: g.InitialAmount, AccountId: g.AccountId, Status: g.Status, DisplayOrder: g.DisplayOrder}
}

func TestWholeJarShowsTheJarAndKeepsTheNotedHistory(t *testing.T) {
	ctx := context.Background()
	s, _, b := newBank()
	g := goalWith(t, s, GoalInput{AccountId: jarId, InitialAmount: 1000, WholeJar: yes()})
	must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, 7000, jarId))

	got := get(t, s, g.GoalId)
	if got.PlaceKind != PlaceJar || got.Progress.Source != SourceJar || got.Progress.Saved != 50000 || got.Progress.NetValue != 48000 || got.Progress.Noted != 8000 {
		t.Fatalf("jar progress: %+v", got.Progress)
	}

	// Unlinking returns to the noted value.
	in := input(g)
	in.WholeJar = no()
	must[*Goal](t)(s.UpdateGoal(ctx, alice, g.GoalId, in))
	if p := get(t, s, g.GoalId).Progress; p.Source != SourceNoted || p.Saved != 8000 {
		t.Fatalf("unlinked: %+v", p)
	}

	// Deleting the box unlinks; the goal keeps what it showed, and the money stays.
	in.WholeJar = yes()
	must[*Goal](t)(s.UpdateGoal(ctx, alice, g.GoalId, in))
	delete(b.boxes, jarId)
	if err := s.LeaveJar(ctx, alice, jarId, 0, 50000); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, g.GoalId); got.WholeJar || got.PlaceKind != PlaceAccount || got.Progress.Saved != 50000 || b.details[jarId].Balance != 50000 {
		t.Fatalf("box deleted: %+v", got)
	}
}

func TestJarReachedOnlyAfterTaxes(t *testing.T) {
	cases := []struct {
		name    string
		jar     JarValue
		reached bool
		missing int64
	}{
		{"gross reaches, net does not", JarValue{Value: 80000, Net: 79999}, false, 1},
		{"net reaches", JarValue{Value: 81000, Net: 80000}, true, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, whole := range []bool{true, false} {
				s, _, b := newBank()
				b.boxes[jarId] = tc.jar
				b.details[jarId].Balance = tc.jar.Value
				in := GoalInput{AccountId: jarId, WholeJar: &whole}
				if !whole {
					in.InitialAmount = 80000
				}
				p := get(t, s, goalWith(t, s, in).GoalId).Progress
				if p.Reached != tc.reached || p.MissingAfterTax != tc.missing {
					t.Fatalf("whole=%v: %+v", whole, p)
				}
			}
		})
	}
}

func TestSharedPlaceKeepsNotedValuesAndReportsShortfall(t *testing.T) {
	s, _, b := newBank()
	b.details[checking].Balance = 50000
	beach := goalWith(t, s, GoalInput{Name: "Praia", TargetAmount: 30000, AccountId: checking, InitialAmount: 30000})
	car := goalWith(t, s, GoalInput{Name: "Carro", AccountId: checking, InitialAmount: 40000})

	got := get(t, s, beach.GoalId)
	if got.Progress.Saved != 30000 || got.Progress.Shortfall != 20000 || got.Progress.Reached {
		t.Fatalf("beach: %+v", got.Progress)
	}
	if len(got.SharedWith) != 1 || got.SharedWith[0].Id != car.GoalId {
		t.Fatalf("shared with: %+v", got.SharedWith)
	}
	if p := get(t, s, car.GoalId).Progress; p.Saved != 40000 || p.Shortfall != 20000 {
		t.Fatalf("car: %+v", p)
	}

	b.details[checking].Balance = 70000
	if p := get(t, s, beach.GoalId).Progress; !p.Reached || p.Shortfall != 0 {
		t.Fatalf("covered: %+v", p)
	}
}

func TestDepositNeedsTheMoneyInTheSource(t *testing.T) {
	s, _, b := newBank()
	b.details[checking].Balance = 100
	g := goalWith(t, s, GoalInput{Name: "Praia", AccountId: jarId, WholeJar: yes()})

	_, _, err := s.Deposit(context.Background(), alice, DepositInput{GoalId: g.GoalId, AccountId: jarId, FromAccountId: checking, Amount: 101, Now: time.Now()})
	if !errors.Is(err, savings.ErrNotEnoughMoney) || b.details[checking].Balance != 100 {
		t.Fatalf("err = %v, balance = %d", err, b.details[checking].Balance)
	}
}

func TestSecondGoalInAWholeJarAsksTheOwnerShare(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newBank()
	owner := goalWith(t, s, GoalInput{Name: "PS5", AccountId: jarId, WholeJar: yes()})

	second := GoalInput{Name: "Praia", TargetAmount: 1000, AccountId: jarId, InitialAmount: 10000}
	if _, err := s.AddGoal(ctx, alice, second); !errors.Is(err, ErrJarShareRequired) {
		t.Fatalf("err = %v", err)
	}
	second.JarOwnerAmount = cents(40001)
	if _, err := s.AddGoal(ctx, alice, second); !errors.Is(err, ErrJarShareTooBig) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.AddContribution(ctx, alice, goalWith(t, s, GoalInput{}).GoalId, 0, 100, jarId); !errors.Is(err, ErrJarShareRequired) {
		t.Fatalf("contribution err = %v", err)
	}

	second.JarOwnerAmount = cents(40000)
	joined := must[*Goal](t)(s.AddGoal(ctx, alice, second))
	first := get(t, s, owner.GoalId)
	if first.WholeJar || first.Progress.Source != SourceNoted || first.Progress.Saved != 40000 {
		t.Fatalf("owner: %+v", first.Progress)
	}
	if p := get(t, s, joined.GoalId).Progress; p.Saved != 10000 || p.Shortfall != 0 {
		t.Fatalf("second: %+v", p)
	}

	in := input(&Goal{Name: "PS5", TargetAmount: 80000, AccountId: jarId, Status: StatusActive})
	in.WholeJar = yes()
	if _, err := s.UpdateGoal(ctx, alice, owner.GoalId, in); !errors.Is(err, ErrJarShared) {
		t.Fatalf("relink err = %v", err)
	}
}

func TestPendingGoalTakesThePlaceOfItsFirstDeposit(t *testing.T) {
	ctx := context.Background()

	t.Run("money already there", func(t *testing.T) {
		s, _, b := newBank()
		g := goalWith(t, s, GoalInput{})
		if got := get(t, s, g.GoalId); got.PlaceKind != PlacePending || got.Progress.Saved != 0 {
			t.Fatalf("pending: %+v", got)
		}
		if _, err := s.AddContribution(ctx, alice, g.GoalId, 0, 100, 0); !errors.Is(err, ErrContributionAccountRequired) {
			t.Fatalf("err = %v", err)
		}
		must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, 100, checking))
		if got := get(t, s, g.GoalId); got.AccountId != checking || got.Progress.Saved != 100 || b.details[checking].Balance != 100000 {
			t.Fatalf("after deposit: %+v", got)
		}
	})

	t.Run("transferred, once per key", func(t *testing.T) {
		s, store, b := newBank()
		g := goalWith(t, s, GoalInput{})
		in := DepositInput{GoalId: g.GoalId, AccountId: jarId, FromAccountId: checking, Amount: 2000, WholeJar: true, Key: "deposit-0001"}
		for i := range 2 {
			_, replayed, err := s.Deposit(ctx, alice, in)
			if err != nil || replayed != (i == 1) {
				t.Fatalf("call %d: %v %v", i, replayed, err)
			}
		}
		if len(store.contributions) != 1 || b.details[checking].Balance != 98000 || !get(t, s, g.GoalId).WholeJar {
			t.Fatalf("%d contributions, balance %d", len(store.contributions), b.details[checking].Balance)
		}
	})

	t.Run("old goal with value keeps no place", func(t *testing.T) {
		s, _, _ := newBank()
		g := goalWith(t, s, GoalInput{InitialAmount: 500})
		must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, 100, checking))
		if got := get(t, s, g.GoalId); got.AccountId != 0 || got.Progress.Saved != 600 {
			t.Fatalf("got %+v", got)
		}
	})
}

func TestPlaceAndCurrencyRules(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newBank()

	if _, err := s.AddGoal(ctx, alice, GoalInput{Name: "X", TargetAmount: 1, AccountId: card}); !errors.Is(err, ErrPlaceNotAllowed) {
		t.Fatalf("card err = %v", err)
	}
	if _, err := s.AddGoal(ctx, alice, GoalInput{Name: "X", TargetAmount: 1, AccountId: checking, WholeJar: yes()}); !errors.Is(err, ErrJarRequired) {
		t.Fatalf("not a jar err = %v", err)
	}
	g := goalWith(t, s, GoalInput{AccountId: checking, InitialAmount: 100})
	if _, err := s.AddContribution(ctx, alice, g.GoalId, 0, 100, dollars); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("contribution err = %v", err)
	}
	in := input(g)
	in.AccountId = dollars
	if _, err := s.UpdateGoal(ctx, alice, g.GoalId, in); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("move err = %v", err)
	}
}

func TestConcludeFreezesAndReleases(t *testing.T) {
	ctx := context.Background()
	s, _, b := newBank()
	g := goalWith(t, s, GoalInput{AccountId: jarId, WholeJar: yes()})
	in := input(g)
	in.Status = StatusDone
	must[*Goal](t)(s.UpdateGoal(ctx, alice, g.GoalId, in))
	b.boxes[jarId] = JarValue{}

	got := get(t, s, g.GoalId)
	if got.WholeJar || got.Progress.Saved != 48000 || b.details[jarId].Balance != 50000 {
		t.Fatalf("concluded: %+v", got.Progress)
	}
}

func TestReservations(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newBank()
	g := goalWith(t, s, GoalInput{AccountId: checking, InitialAmount: 1000})
	goalWith(t, s, GoalInput{AccountId: jarId, WholeJar: yes()})
	done := goalWith(t, s, GoalInput{AccountId: wallet, InitialAmount: 9})
	in := input(done)
	in.Status = StatusDone
	must[*Goal](t)(s.UpdateGoal(ctx, alice, done.GoalId, in))

	monthStart := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Unix()
	old := must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, 200, checking))
	old.CreatedUnixTime = monthStart - 1
	must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, 300, checking)).CreatedUnixTime = monthStart + 1
	// An expense already left the account: it counts for the goal and reserves nothing.
	s.Jars.(*bank).txs[50] = &models.Transaction{TransactionId: 50, Uid: alice, Type: models.TRANSACTION_DB_TYPE_EXPENSE, AccountId: checking, Amount: 70, TransactionTime: monthStart * 1000}
	must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 50, 70, 0))

	total, month, err := s.Reservations(ctx, alice, monthStart)
	if err != nil {
		t.Fatal(err)
	}
	if len(total) != 1 || total[checking] != 1500 || month[checking] != 300 {
		t.Fatalf("total %v, month %v", total, month)
	}
	if p := get(t, s, g.GoalId).Progress; p.Saved != 1570 {
		t.Fatalf("saved %d", p.Saved)
	}

	// A withdrawal that names the destination comes out of the goal's place.
	must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, -500, wallet)).CreatedUnixTime = monthStart + 2
	total, month, _ = s.Reservations(ctx, alice, monthStart)
	if total[checking] != 1000 || month[checking] != -200 {
		t.Fatalf("after withdrawal: %v %v", total, month)
	}

	// Deleting the goal moves nothing and releases the reserve.
	if err := s.DeleteGoal(ctx, alice, g.GoalId, time.Now()); err != nil {
		t.Fatal(err)
	}
	if total, _, _ = s.Reservations(ctx, alice, monthStart); len(total) != 0 {
		t.Fatalf("after delete: %v", total)
	}
}

func TestAddGoalWithJar(t *testing.T) {
	ctx := context.Background()
	in := GoalInput{Name: "PS5", TargetAmount: 80000}
	jar := JarInput{FromAccountId: checking, TransferAmount: 3000}

	s, store, b := newBank()
	for i := range 2 {
		c, err := s.AddGoalWithJar(ctx, alice, in, jar, "create-0001", time.Now())
		if err != nil || c.Replayed != (i == 1) || c.AccountId != 90 {
			t.Fatalf("call %d: %+v %v", i, c, err)
		}
	}
	if len(store.goals) != 1 || b.details[checking].Balance != 97000 {
		t.Fatalf("goals %d, balance %d", len(store.goals), b.details[checking].Balance)
	}

	// Nothing is left behind when a step fails.
	s, store, b = newBank()
	b.failBox = errors.New("boom")
	if _, err := s.AddGoalWithJar(ctx, alice, in, jar, "", time.Now()); err == nil {
		t.Fatal("expected an error")
	}
	if len(store.goals) != 0 || b.details[90] != nil {
		t.Fatalf("left: %d goals, account %v", len(store.goals), b.details[90])
	}

	s, store, b = newBank()
	b.failBox = nil
	bad := jar
	bad.FromAccountId = dollars
	if _, err := s.AddGoalWithJar(ctx, alice, in, bad, "", time.Now()); !errors.Is(err, ErrCurrencyMismatch) || len(b.removed) != 0 || len(store.goals) != 0 {
		t.Fatalf("err = %v", err)
	}
	with := in
	with.InitialAmount = 1
	if _, err := s.AddGoalWithJar(ctx, alice, with, JarInput{}, "", time.Now()); !errors.Is(err, ErrJarInitialAmount) {
		t.Fatalf("initial err = %v", err)
	}
}

func TestGoalsFollowTheMoneyOfADeletedBox(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name    string
		balance int64
		saved   int64
	}{
		{"the box held more than noted", 50000, 50000},
		{"money was taken out on the box itself", 2100, 2100},
		{"the box was emptied", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _ := newBank()
			created, err := s.AddGoalWithJar(ctx, alice, GoalInput{Name: "PS5", TargetAmount: 80000},
				JarInput{FromAccountId: checking, TransferAmount: 3000}, "", time.Now())
			if err != nil {
				t.Fatal(err)
			}
			// What a first deposit would have noted.
			if err := store.AddContribution(ctx, &Contribution{Uid: alice, GoalId: created.Goal.GoalId, AccountId: created.AccountId, Amount: 3000}); err != nil {
				t.Fatal(err)
			}

			if err := s.LeaveJar(ctx, alice, created.AccountId, checking, tc.balance); err != nil {
				t.Fatal(err)
			}

			got := get(t, s, created.Goal.GoalId)
			if got.WholeJar || got.AccountId != checking || got.Progress.Saved != tc.saved {
				t.Fatalf("goal after delete: whole=%v account=%d saved=%d", got.WholeJar, got.AccountId, got.Progress.Saved)
			}
		})
	}
}

func TestDeletingABoxKeepsWhatEveryGoalShowed(t *testing.T) {
	ctx := context.Background()

	t.Run("owner that took money out", func(t *testing.T) {
		s, _, b := newBank()
		b.account(wallet, models.ACCOUNT_CATEGORY_SAVINGS_BOX, "BRL", 40000)
		b.boxes[wallet] = JarValue{Value: 40000, Net: 40000}
		g := goalWith(t, s, GoalInput{AccountId: wallet, WholeJar: yes()})
		must[*Contribution](t)(s.AddContribution(ctx, alice, g.GoalId, 0, -10000, wallet))

		if err := s.LeaveJar(ctx, alice, wallet, checking, 40000); err != nil {
			t.Fatal(err)
		}
		if got := get(t, s, g.GoalId); got.Progress.Saved != 40000 {
			t.Fatalf("saved=%d", got.Progress.Saved)
		}
	})

	t.Run("withdrawal not tied to the goal, money kept or moved", func(t *testing.T) {
		for _, movedTo := range []int64{checking, 0} {
			s, _, b := newBank()
			b.account(wallet, models.ACCOUNT_CATEGORY_SAVINGS_BOX, "BRL", 70000)
			b.boxes[wallet] = JarValue{Value: 70000, Net: 70000}
			g := goalWith(t, s, GoalInput{AccountId: wallet, InitialAmount: 100000, WholeJar: yes()})

			if err := s.LeaveJar(ctx, alice, wallet, movedTo, 70000); err != nil {
				t.Fatal(err)
			}
			got := get(t, s, g.GoalId)
			total, _, err := s.Reservations(ctx, alice, 0)
			if err != nil {
				t.Fatal(err)
			}
			place := movedTo
			if place == 0 {
				place = wallet
			}
			if got.Progress.Saved != 70000 || got.AccountId != place || total[place] != 70000 {
				t.Fatalf("movedTo=%d saved=%d account=%d reserved=%d", movedTo, got.Progress.Saved, got.AccountId, total[place])
			}
		}
	})

	t.Run("money arrives in a box another goal owns", func(t *testing.T) {
		s, _, b := newBank()
		b.account(wallet, models.ACCOUNT_CATEGORY_SAVINGS_BOX, "BRL", 40000)
		b.boxes[wallet] = JarValue{Value: 40000, Net: 40000}
		leaving := goalWith(t, s, GoalInput{AccountId: wallet, WholeJar: yes()})
		staying := goalWith(t, s, GoalInput{AccountId: jarId, InitialAmount: 60000, WholeJar: yes()})
		b.boxes[jarId] = JarValue{Value: 90000, Net: 90000} // already with the 400.00 that arrived

		if err := s.LeaveJar(ctx, alice, wallet, jarId, 40000); err != nil {
			t.Fatal(err)
		}
		if a, c := get(t, s, leaving.GoalId), get(t, s, staying.GoalId); a.Progress.Saved != 40000 || c.Progress.Saved != 50000 || c.WholeJar {
			t.Fatalf("leaving=%d staying=%d whole=%v", a.Progress.Saved, c.Progress.Saved, c.WholeJar)
		}
	})
}
