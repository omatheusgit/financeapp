package goals

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

var brt = time.FixedZone("BRT", -3*3600)

func at(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, brt) }

func TestComputeProgressAmounts(t *testing.T) {
	cases := []struct {
		name          string
		target        int64
		initial       int64
		contributions int64
		wantSaved     int64
		wantRemaining int64
		wantPercent   int
		wantReached   bool
	}{
		{"empty", 800000, 0, 0, 0, 800000, 0, false},
		{"initial only", 800000, 150000, 0, 150000, 650000, 18, false},
		{"initial plus contributions", 800000, 150000, 250000, 400000, 400000, 50, false},
		{"percent floors", 30000, 0, 9999, 9999, 20001, 33, false},
		{"exactly reached", 800000, 300000, 500000, 800000, 0, 100, true},
		{"over target", 800000, 0, 900000, 900000, 0, 100, true},
		{"withdrawal", 800000, 150000, -50000, 100000, 700000, 12, false},
		{"withdrawn below zero", 800000, 0, -1000, -1000, 801000, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &Goal{TargetAmount: tc.target, InitialAmount: tc.initial}
			p := ComputeProgress(g, tc.contributions, at(2027, 3, 10))
			if p.Saved != tc.wantSaved || p.Remaining != tc.wantRemaining || p.Percent != tc.wantPercent || p.Reached != tc.wantReached {
				t.Fatalf("got saved=%d remaining=%d percent=%d reached=%v, want %d %d %d %v",
					p.Saved, p.Remaining, p.Percent, p.Reached, tc.wantSaved, tc.wantRemaining, tc.wantPercent, tc.wantReached)
			}
			if p.HasTargetDate || p.MonthlyNeeded != 0 || p.MonthsLeft != 0 {
				t.Fatalf("goal without target date has date fields: %+v", p)
			}
		})
	}
}

func TestComputeProgressMonthlyNeeded(t *testing.T) {
	now := at(2027, 3, 10)

	cases := []struct {
		name          string
		target        time.Time
		saved         int64
		wantMonths    int
		wantMonthly   int64
		wantOverdue   bool
		wantHasTarget bool
	}{
		{"target later this month", at(2027, 3, 31), 0, 1, 100000, false, true},
		{"target today", at(2027, 3, 10), 0, 1, 100000, false, true},
		{"target earlier this month", at(2027, 3, 1), 0, 1, 100000, true, true},
		{"target in a past month", at(2026, 12, 15), 40000, 1, 60000, true, true},
		{"next month", at(2027, 4, 5), 0, 2, 50000, false, true},
		{"rounds up to the centavo", at(2027, 5, 20), 0, 3, 33334, false, true},
		{"next year", at(2028, 2, 1), 40000, 12, 5000, false, true},
		{"reached needs nothing", at(2027, 8, 1), 100000, 6, 0, false, true},
		{"reached and past is not overdue", at(2026, 1, 1), 120000, 1, 0, false, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &Goal{TargetAmount: 100000, TargetUnixTime: tc.target.Unix(), CreatedUnixTime: at(2026, 1, 1).Unix()}
			p := ComputeProgress(g, tc.saved, now)
			if p.HasTargetDate != tc.wantHasTarget || p.MonthsLeft != tc.wantMonths || p.MonthlyNeeded != tc.wantMonthly || p.Overdue != tc.wantOverdue {
				t.Fatalf("got hasTarget=%v months=%d monthly=%d overdue=%v, want %v %d %d %v",
					p.HasTargetDate, p.MonthsLeft, p.MonthlyNeeded, p.Overdue, tc.wantHasTarget, tc.wantMonths, tc.wantMonthly, tc.wantOverdue)
			}
		})
	}
}

func TestComputeProgressMonthUsesClientTimezone(t *testing.T) {
	// 2027-04-01 01:00 UTC is still 2027-03-31 in Brazil.
	target := time.Date(2027, 4, 1, 1, 0, 0, 0, time.UTC)
	g := &Goal{TargetAmount: 100000, TargetUnixTime: target.Unix()}

	if p := ComputeProgress(g, 0, at(2027, 3, 10)); p.MonthsLeft != 1 {
		t.Fatalf("BRT months = %d, want 1", p.MonthsLeft)
	}
	if p := ComputeProgress(g, 0, time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC)); p.MonthsLeft != 2 {
		t.Fatalf("UTC months = %d, want 2", p.MonthsLeft)
	}
}

func TestComputeProgressOnTrack(t *testing.T) {
	// Created in January 2027 with 0 saved, target 120000 in January 2028 (12 months):
	// the straight line expects 10000 per elapsed month.
	created := at(2027, 1, 5).Unix()
	target := at(2028, 1, 5).Unix()

	cases := []struct {
		name    string
		initial int64
		saved   int64 // sum of contributions
		now     time.Time
		want    bool
	}{
		{"creation month", 0, 0, at(2027, 1, 20), true},
		{"behind after three months", 0, 29999, at(2027, 4, 10), false},
		{"exactly on the line", 0, 30000, at(2027, 4, 10), true},
		{"ahead", 0, 50000, at(2027, 4, 10), true},
		{"initial plus contributions on the line", 60000, 30000, at(2027, 7, 1), true},
		{"initial alone falls behind", 60000, 0, at(2027, 7, 1), false},
		{"withdrew below initial in creation month", 60000, -1, at(2027, 1, 20), false},
		{"target month not reached", 0, 119999, at(2028, 1, 2), false},
		{"overdue", 0, 119999, at(2028, 2, 1), false},
		{"reached", 0, 120000, at(2028, 2, 1), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &Goal{TargetAmount: 120000, InitialAmount: tc.initial, TargetUnixTime: target, CreatedUnixTime: created}
			if p := ComputeProgress(g, tc.saved, tc.now); p.OnTrack != tc.want {
				t.Fatalf("onTrack = %v, want %v (%+v)", p.OnTrack, tc.want, p)
			}
		})
	}
}

func validGoal() *Goal {
	return &Goal{Uid: 7, Name: "Viagem", TargetAmount: 800000, Status: StatusActive}
}

func TestGoalValidate(t *testing.T) {
	cases := []struct {
		name   string
		modify func(g *Goal)
		ok     bool
	}{
		{"valid", func(g *Goal) {}, true},
		{"with everything", func(g *Goal) {
			g.Icon, g.Color, g.InitialAmount, g.TargetUnixTime, g.AccountId, g.DisplayOrder = 3, "ff6600", 1000, at(2027, 12, 1).Unix(), 9, 2
		}, true},
		{"blank name", func(g *Goal) { g.Name = "   " }, false},
		{"long name", func(g *Goal) { g.Name = strings.Repeat("a", 256) }, false},
		{"zero target", func(g *Goal) { g.TargetAmount = 0 }, false},
		{"negative target", func(g *Goal) { g.TargetAmount = -1 }, false},
		{"target too large", func(g *Goal) { g.TargetAmount = MaxAmount + 1 }, false},
		{"negative initial", func(g *Goal) { g.InitialAmount = -1 }, false},
		{"initial above target is allowed", func(g *Goal) { g.InitialAmount = 900000 }, true},
		{"bad color", func(g *Goal) { g.Color = "red" }, false},
		{"bad status", func(g *Goal) { g.Status = "paused" }, false},
		{"empty status", func(g *Goal) { g.Status = "" }, false},
		{"target date out of range", func(g *Goal) { g.TargetUnixTime = 1000 }, false},
		{"negative order", func(g *Goal) { g.DisplayOrder = -1 }, false},
		{"negative icon", func(g *Goal) { g.Icon = -1 }, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := validGoal()
			tc.modify(g)
			err := g.Validate()
			if (err == nil) != tc.ok {
				t.Fatalf("Validate() = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

func TestValidateContributionAmount(t *testing.T) {
	cases := []struct {
		name   string
		amount int64
		txAmt  int64
		ok     bool
	}{
		{"deposit all", 50000, 50000, true},
		{"deposit part", 20000, 50000, true},
		{"withdraw", -20000, 50000, true},
		{"zero", 0, 50000, false},
		{"more than the transaction", 50001, 50000, false},
		{"withdraw more than the transaction", -50001, 50000, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateContributionAmount(tc.amount, tc.txAmt)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

// fakeStore keeps rows in memory and enforces the (uid, transaction_id) unique key like the database.
type fakeStore struct {
	goals         map[int64]*Goal
	contributions map[int64]*Contribution
	nextId        int64
	keys          map[string]int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{goals: map[int64]*Goal{}, contributions: map[int64]*Contribution{}, nextId: 100, keys: map[string]int64{}}
}

func (s *fakeStore) id() int64 { s.nextId++; return s.nextId }

func (s *fakeStore) ListGoals(_ context.Context, uid int64) ([]*Goal, error) {
	var out []*Goal
	for _, g := range s.goals {
		if g.Uid == uid && !g.Deleted {
			out = append(out, g)
		}
	}
	return out, nil
}

func (s *fakeStore) GetGoal(_ context.Context, uid int64, goalId int64) (*Goal, error) {
	if g, ok := s.goals[goalId]; ok && g.Uid == uid && !g.Deleted {
		return g, nil
	}
	return nil, nil
}

func (s *fakeStore) AddGoal(_ context.Context, g *Goal) error {
	g.GoalId = s.id()
	s.goals[g.GoalId] = g
	return nil
}

func (s *fakeStore) UpdateGoal(_ context.Context, g *Goal) error { s.goals[g.GoalId] = g; return nil }

func (s *fakeStore) DeleteGoal(_ context.Context, uid int64, goalId int64, now int64) error {
	if g, ok := s.goals[goalId]; ok && g.Uid == uid {
		g.Deleted, g.DeletedUnixTime = true, now
	}
	for id, c := range s.contributions {
		if c.Uid == uid && c.GoalId == goalId {
			delete(s.contributions, id)
		}
	}
	return nil
}

func (s *fakeStore) LastContributionTimes(_ context.Context, uid int64) (map[int64]int64, error) {
	result := make(map[int64]int64)
	for _, c := range s.contributions {
		if c.Uid == uid && c.CreatedUnixTime > result[c.GoalId] {
			result[c.GoalId] = c.CreatedUnixTime
		}
	}

	return result, nil
}

func (s *fakeStore) ContributionSums(_ context.Context, uid int64) (map[int64]int64, error) {
	var mine []*Contribution
	for _, c := range s.contributions {
		if c.Uid == uid {
			mine = append(mine, c)
		}
	}
	return SumByGoal(mine), nil
}

func (s *fakeStore) ListContributions(_ context.Context, uid int64, goalId int64) ([]*Contribution, error) {
	var out []*Contribution
	for _, c := range s.contributions {
		if c.Uid == uid && c.GoalId == goalId {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeStore) GetContribution(_ context.Context, uid int64, id int64) (*Contribution, error) {
	if c, ok := s.contributions[id]; ok && c.Uid == uid {
		return c, nil
	}
	return nil, nil
}

func (s *fakeStore) AddContribution(_ context.Context, c *Contribution) error {
	for _, other := range s.contributions {
		if c.TransactionId > 0 && other.Uid == c.Uid && other.TransactionId == c.TransactionId {
			return ErrTransactionAlreadyInGoal
		}
	}
	c.ContributionId = s.id()
	s.contributions[c.ContributionId] = c
	return nil
}

func (s *fakeStore) MoveContributions(_ context.Context, uid int64, ids []int64, accountId int64) error {
	for _, id := range ids {
		if c, ok := s.contributions[id]; ok && c.Uid == uid {
			c.AccountId = accountId
		}
	}
	return nil
}

func (s *fakeStore) DeleteContribution(_ context.Context, uid int64, id int64) error {
	if c, ok := s.contributions[id]; ok && c.Uid == uid {
		delete(s.contributions, id)
	}
	return nil
}

type fakeLedger struct {
	txs      map[int64]*models.Transaction
	accounts map[int64]int64 // account id -> uid
	// details overrides the account that ListAccounts returns for an id.
	details map[int64]*models.Account
}

func (l *fakeLedger) GetTransaction(_ context.Context, uid int64, id int64) (*models.Transaction, error) {
	if tx, ok := l.txs[id]; ok && tx.Uid == uid {
		return tx, nil
	}
	return nil, errs.ErrTransactionNotFound
}

func (l *fakeLedger) GetTransactions(_ context.Context, uid int64, ids []int64) ([]*models.Transaction, error) {
	var out []*models.Transaction
	for _, id := range ids {
		if tx, ok := l.txs[id]; ok && tx.Uid == uid {
			out = append(out, tx)
		}
	}
	return out, nil
}

func (l *fakeLedger) CheckAccount(_ context.Context, uid int64, id int64) error {
	if owner, ok := l.accounts[id]; ok && owner == uid {
		return nil
	}
	return errs.ErrAccountNotFound
}

func (l *fakeLedger) ListAccounts(_ context.Context, uid int64) ([]*models.Account, error) {
	var out []*models.Account
	for id, owner := range l.accounts {
		if owner != uid {
			continue
		}
		if a, ok := l.details[id]; ok {
			out = append(out, a)
			continue
		}
		out = append(out, &models.Account{AccountId: id, Uid: uid, Currency: "BRL", Balance: MaxAmount,
			Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT})
	}
	return out, nil
}

func (l *fakeLedger) DefaultCurrency(context.Context, int64) (string, error) { return "BRL", nil }

func (s *fakeStore) ListAllContributions(_ context.Context, uid int64) ([]*Contribution, error) {
	var out []*Contribution
	for _, c := range s.contributions {
		if c.Uid == uid {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *fakeStore) AddGoalKeyed(ctx context.Context, g *Goal, key string) (int64, bool, error) {
	if id, ok := s.keys[idempotency.ScopeGoalWithJar+key]; ok {
		return id, true, nil
	}
	err := s.AddGoal(ctx, g)
	s.keys[idempotency.ScopeGoalWithJar+key] = g.GoalId
	return g.GoalId, false, err
}

func (s *fakeStore) AddContributionKeyed(ctx context.Context, c *Contribution, scope, key string) (int64, bool, error) {
	if id, ok := s.keys[scope+key]; ok {
		return id, true, nil
	}
	if err := s.AddContribution(ctx, c); err != nil {
		return 0, false, err
	}
	s.keys[scope+key] = c.ContributionId
	return c.ContributionId, false, nil
}

func (s *fakeStore) Replayed(_ context.Context, _ int64, scope, key string) (int64, bool, error) {
	id, ok := s.keys[scope+key]
	return id, ok, nil
}

const (
	alice int64 = 7
	bob   int64 = 8
)

func newTestService() (*Service, *fakeStore) {
	store := newFakeStore()
	ledger := &fakeLedger{
		txs: map[int64]*models.Transaction{
			1: {TransactionId: 1, Uid: alice, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, Amount: 50000, RelatedId: 4, TransactionTime: 1798000000000},
			4: {TransactionId: 4, Uid: alice, Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, Amount: 50000, RelatedId: 1, TransactionTime: 1798000000000},
			5: {TransactionId: 5, Uid: alice, Type: models.TRANSACTION_DB_TYPE_TRANSFER_IN, Amount: 1000, RelatedId: 0},
			2: {TransactionId: 2, Uid: alice, Type: models.TRANSACTION_DB_TYPE_INCOME, Amount: 30000, TransactionTime: 1798100000000},
			3: {TransactionId: 3, Uid: alice, Type: models.TRANSACTION_DB_TYPE_MODIFY_BALANCE, Amount: 10000},
			9: {TransactionId: 9, Uid: bob, Type: models.TRANSACTION_DB_TYPE_EXPENSE, Amount: 10000},
		},
		accounts: map[int64]int64{11: alice, 19: bob},
	}
	return &Service{Store: store, Ledger: ledger}, store
}

func addGoal(t *testing.T, s *Service, uid int64, name string) *Goal {
	t.Helper()
	g, err := s.AddGoal(context.Background(), uid, GoalInput{Name: name, TargetAmount: 800000})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestAddGoalDefaultsAndValidation(t *testing.T) {
	s, _ := newTestService()
	ctx := context.Background()

	first := addGoal(t, s, alice, "  Viagem  ")
	second := addGoal(t, s, alice, "Reserva")
	if first.Name != "Viagem" || first.Status != StatusActive || first.DisplayOrder != 1 || second.DisplayOrder != 2 {
		t.Fatalf("defaults: %+v / %+v", first, second)
	}

	cases := []struct {
		name string
		in   GoalInput
		want *errs.Error
	}{
		{"zero target", GoalInput{Name: "X"}, errs.ErrIncompleteOrIncorrectSubmission},
		{"blank name", GoalInput{Name: " ", TargetAmount: 1}, errs.ErrIncompleteOrIncorrectSubmission},
		{"other user's account", GoalInput{Name: "X", TargetAmount: 1, AccountId: 19}, errs.ErrAccountNotFound},
		{"missing account", GoalInput{Name: "X", TargetAmount: 1, AccountId: 404}, errs.ErrAccountNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.AddGoal(ctx, alice, tc.in)
			var apiErr *errs.Error
			if !errors.As(err, &apiErr) || apiErr.Code() != tc.want.Code() {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	if _, err := s.AddGoal(ctx, alice, GoalInput{Name: "Carro", TargetAmount: 1, AccountId: 11}); err != nil {
		t.Fatalf("own account rejected: %v", err)
	}
}

func TestOwnership(t *testing.T) {
	s, _ := newTestService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	goal := addGoal(t, s, alice, "Viagem")
	c, err := s.AddContribution(ctx, alice, goal.GoalId, 1, 50000, 0)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		call func() error
		want error
	}{
		{"get", func() error { _, err := s.GetGoal(ctx, bob, goal.GoalId, now); return err }, ErrGoalNotFound},
		{"update", func() error {
			_, err := s.UpdateGoal(ctx, bob, goal.GoalId, GoalInput{Name: "X", TargetAmount: 1, Status: StatusActive})
			return err
		}, ErrGoalNotFound},
		{"delete", func() error { return s.DeleteGoal(ctx, bob, goal.GoalId, now) }, ErrGoalNotFound},
		{"list contributions", func() error { _, err := s.ListContributions(ctx, bob, goal.GoalId); return err }, ErrGoalNotFound},
		{"contribute to other user's goal", func() error { _, err := s.AddContribution(ctx, bob, goal.GoalId, 9, 100, 0); return err }, ErrGoalNotFound},
		{"contribute other user's transaction", func() error {
			_, err := s.AddContribution(ctx, alice, goal.GoalId, 9, 100, 0)
			return err
		}, errs.ErrTransactionNotFound},
		{"remove other user's contribution", func() error { return s.RemoveContribution(ctx, bob, c.ContributionId) }, ErrContributionNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	list, err := s.ListGoals(ctx, bob, now)
	if err != nil || len(list) != 0 {
		t.Fatalf("bob sees alice's goals: %v %v", list, err)
	}
	got, err := s.GetGoal(ctx, alice, goal.GoalId, now)
	if err != nil || got.Name != "Viagem" || got.Progress.Saved != 50000 {
		t.Fatalf("alice's goal changed: %+v %v", got, err)
	}
}

func TestAddContributionRules(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name   string
		setup  func(s *Service, goal *Goal, other *Goal)
		txId   int64
		amount int64
		want   error
	}{
		{"deposit", nil, 1, 50000, nil},
		{"withdrawal", nil, 2, -30000, nil},
		{"zero amount", nil, 1, 0, ErrContributionAmountInvalid},
		{"more than the transaction", nil, 1, 50001, ErrContributionAmountInvalid},
		{"balance adjustment", nil, 3, 100, ErrTransactionTypeNotAllowed},
		{"missing transaction", nil, 404, 100, errs.ErrTransactionNotFound},
		{"transfer in side counts as the transfer", nil, 4, 50000, nil},
		{"transfer in without its pair", nil, 5, 100, errs.ErrTransactionNotFound},
		{"transfer linked by its out side, then by its in side", func(s *Service, goal *Goal, _ *Goal) {
			if _, err := s.AddContribution(ctx, alice, goal.GoalId, 1, 100, 0); err != nil {
				t.Fatal(err)
			}
		}, 4, 200, ErrTransactionAlreadyInGoal},
		{"transfer linked by its in side, then by its out side in another goal", func(s *Service, _ *Goal, other *Goal) {
			if _, err := s.AddContribution(ctx, alice, other.GoalId, 4, 100, 0); err != nil {
				t.Fatal(err)
			}
		}, 1, 200, ErrTransactionAlreadyInGoal},
		{"same transaction twice in one goal", func(s *Service, goal *Goal, _ *Goal) {
			if _, err := s.AddContribution(ctx, alice, goal.GoalId, 1, 100, 0); err != nil {
				t.Fatal(err)
			}
		}, 1, 200, ErrTransactionAlreadyInGoal},
		{"transaction already in another goal", func(s *Service, _ *Goal, other *Goal) {
			if _, err := s.AddContribution(ctx, alice, other.GoalId, 1, 100, 0); err != nil {
				t.Fatal(err)
			}
		}, 1, 200, ErrTransactionAlreadyInGoal},
		{"archived goal", func(s *Service, goal *Goal, _ *Goal) {
			if _, err := s.UpdateGoal(ctx, alice, goal.GoalId, GoalInput{Name: goal.Name, TargetAmount: goal.TargetAmount, Status: StatusArchived}); err != nil {
				t.Fatal(err)
			}
		}, 1, 100, ErrGoalArchived},
		{"done goal accepts", func(s *Service, goal *Goal, _ *Goal) {
			if _, err := s.UpdateGoal(ctx, alice, goal.GoalId, GoalInput{Name: goal.Name, TargetAmount: goal.TargetAmount, Status: StatusDone}); err != nil {
				t.Fatal(err)
			}
		}, 1, 100, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newTestService()
			goal := addGoal(t, s, alice, "Viagem")
			other := addGoal(t, s, alice, "Reserva")
			if tc.setup != nil {
				tc.setup(s, goal, other)
			}

			c, err := s.AddContribution(ctx, alice, goal.GoalId, tc.txId, tc.amount, 0)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			wantTxId := tc.txId
			if wantTxId == 4 { // the TRANSFER_IN row of transfer 1 is stored as its TRANSFER_OUT row
				wantTxId = 1
			}
			if tc.want == nil && (c.GoalId != goal.GoalId || c.TransactionId != wantTxId || c.Amount != tc.amount || c.Uid != alice) {
				t.Fatalf("contribution = %+v", c)
			}
		})
	}
}

func TestContributionLifecycle(t *testing.T) {
	s, _ := newTestService()
	ctx := context.Background()
	now := at(2027, 3, 10)

	trip := addGoal(t, s, alice, "Viagem")
	reserve := addGoal(t, s, alice, "Reserva")

	c1, err := s.AddContribution(ctx, alice, trip.GoalId, 1, 50000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddContribution(ctx, alice, trip.GoalId, 2, -10000, 0); err != nil {
		t.Fatal(err)
	}

	views, err := s.ListContributions(ctx, alice, trip.GoalId)
	if err != nil || len(views) != 2 {
		t.Fatalf("list = %v %v", views, err)
	}
	if views[0].TransactionId != 2 || views[0].TransactionTime != 1798100000 || !views[0].TransactionFound {
		t.Fatalf("newest first with transaction data: %+v", views[0])
	}

	goals, _ := s.ListGoals(ctx, alice, now)
	if goals[0].GoalId != trip.GoalId || goals[0].Progress.Saved != 40000 || goals[1].Progress.Saved != 0 {
		t.Fatalf("progress: %+v %+v", goals[0].Progress, goals[1].Progress)
	}

	if err := s.RemoveContribution(ctx, alice, c1.ContributionId); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveContribution(ctx, alice, c1.ContributionId); !errors.Is(err, ErrContributionNotFound) {
		t.Fatalf("second remove err = %v", err)
	}
	if _, err := s.AddContribution(ctx, alice, reserve.GoalId, 1, 50000, 0); err != nil {
		t.Fatalf("removed contribution still blocks its transaction: %v", err)
	}

	// Deleting a goal hides it and frees its transactions for another goal.
	if err := s.DeleteGoal(ctx, alice, trip.GoalId, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetGoal(ctx, alice, trip.GoalId, now); !errors.Is(err, ErrGoalNotFound) {
		t.Fatalf("deleted goal still visible: %v", err)
	}
	if _, err := s.AddContribution(ctx, alice, reserve.GoalId, 2, 30000, 0); err != nil {
		t.Fatalf("deleted goal still holds its transaction: %v", err)
	}
	goals, _ = s.ListGoals(ctx, alice, now)
	if len(goals) != 1 || goals[0].Progress.Saved != 80000 {
		t.Fatalf("after delete: %+v", goals)
	}
}

// TestStructsFitMigratedTables checks the xorm structs against the tables created by the
// migrations, including the unique key that keeps a transaction in at most one goal.
func TestStructsFitMigratedTables(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := migrations.Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	goal := &Goal{GoalId: 1001, Uid: alice, Name: "Viagem", Icon: 3, Color: "ff6600", TargetAmount: 800000, InitialAmount: 150000,
		TargetUnixTime: at(2027, 12, 1).Unix(), AccountId: 11, Status: StatusActive, DisplayOrder: 1}
	if _, err := engine.Insert(goal); err != nil {
		t.Fatalf("insert goal: %v", err)
	}

	got := &Goal{}
	if found, err := engine.Where("uid=? AND goal_id=? AND deleted=?", alice, 1001, false).Get(got); err != nil || !found {
		t.Fatalf("get goal: found=%v err=%v", found, err)
	}
	if got.Name != "Viagem" || got.Color != "ff6600" || got.InitialAmount != 150000 || got.Status != StatusActive {
		t.Fatalf("goal read back wrong: %+v", got)
	}

	if _, err := engine.Insert(&Contribution{ContributionId: 2001, Uid: alice, GoalId: 1001, TransactionId: 5, Amount: 50000}); err != nil {
		t.Fatalf("insert contribution: %v", err)
	}
	if _, err := engine.Insert(&Contribution{ContributionId: 2002, Uid: alice, GoalId: 1002, TransactionId: 5, Amount: 100}); err == nil {
		t.Fatal("second contribution for transaction 5 was accepted")
	}
	if _, err := engine.Insert(&Contribution{ContributionId: 2003, Uid: bob, GoalId: 1003, TransactionId: 5, Amount: 100}); err != nil {
		t.Fatalf("same transaction id for another user rejected: %v", err)
	}

	update := &Goal{Deleted: true, DeletedUnixTime: 1}
	if _, err := engine.Cols("deleted", "deleted_unix_time").Where("uid=? AND goal_id=?", alice, 1001).Update(update); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	if found, _ := engine.Where("uid=? AND goal_id=? AND deleted=?", alice, 1001, false).Get(&Goal{}); found {
		t.Fatal("soft-deleted goal still found")
	}
}

func TestAccountOnlyContributions(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestService()
	goal := addGoal(t, s, alice, "Geladeira")

	dep, err := s.AddContribution(ctx, alice, goal.GoalId, 0, 20000, 11)
	if err != nil || dep.AccountId != 11 || dep.TransactionId != 0 || dep.Amount != 20000 {
		t.Fatalf("deposit = %+v, err %v", dep, err)
	}
	// a second account-only contribution on the same goal is allowed
	if _, err := s.AddContribution(ctx, alice, goal.GoalId, 0, 5000, 11); err != nil {
		t.Fatalf("second account-only contribution: %v", err)
	}
	if _, err := s.AddContribution(ctx, alice, goal.GoalId, 0, -3000, 11); err != nil {
		t.Fatalf("account-only withdrawal: %v", err)
	}

	got, err := s.GetGoal(ctx, alice, goal.GoalId, at(2027, 1, 1))
	if err != nil || got.Progress.Saved != 22000 {
		t.Fatalf("saved = %+v, err %v; want 22000", got, err)
	}

	views, err := s.ListContributions(ctx, alice, goal.GoalId)
	if err != nil || len(views) != 3 || views[0].TransactionFound {
		t.Fatalf("views = %+v, err %v", views, err)
	}

	cases := []struct {
		name      string
		txId      int64
		amount    int64
		accountId int64
		want      error
	}{
		{"account required", 0, 100, 0, ErrContributionAccountRequired},
		{"zero amount", 0, 0, 11, ErrContributionAmountInvalid},
		{"too large", 0, MaxAmount + 1, 11, ErrContributionAmountInvalid},
		{"other user's account", 0, 100, 19, errs.ErrAccountNotFound},
		{"transaction with account", 1, 100, 11, nil},
		{"transaction with other user's account", 2, 100, 19, errs.ErrAccountNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.AddContribution(ctx, alice, goal.GoalId, tc.txId, tc.amount, tc.accountId)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	if _, err := s.UpdateGoal(ctx, alice, goal.GoalId, GoalInput{Name: goal.Name, TargetAmount: goal.TargetAmount, Status: StatusArchived}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddContribution(ctx, alice, goal.GoalId, 0, 100, 11); !errors.Is(err, ErrGoalArchived) {
		t.Fatalf("archived goal: err = %v", err)
	}
}

// TestPartialUniqueIndexOnContributions checks the migrated table on SQLite: the partial unique index must
// allow many account-only rows and still reject a transaction counted twice.
func TestPartialUniqueIndexOnContributions(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := migrations.Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	rows := []*Contribution{
		{ContributionId: 1, Uid: alice, GoalId: 1, AccountId: 11, Amount: 100},
		{ContributionId: 2, Uid: alice, GoalId: 1, AccountId: 11, Amount: 200},
		{ContributionId: 3, Uid: alice, GoalId: 1, TransactionId: 5, Amount: 300},
	}
	for _, r := range rows {
		if _, err := engine.Insert(r); err != nil {
			t.Fatalf("insert %d: %v", r.ContributionId, err)
		}
	}
	if _, err := engine.Insert(&Contribution{ContributionId: 4, Uid: alice, GoalId: 2, TransactionId: 5, Amount: 1}); err == nil {
		t.Fatal("transaction 5 counted twice")
	}

	got := &Contribution{}
	if found, err := engine.Where("contribution_id=?", 1).Get(got); err != nil || !found || got.AccountId != 11 {
		t.Fatalf("read back = %+v found=%v err=%v", got, found, err)
	}
}

func TestContributionCanUseARefund(t *testing.T) {
	if err := ValidateContributionAmount(5000, -5000); err != nil {
		t.Fatalf("refund rejected: %v", err)
	}
	if err := ValidateContributionAmount(5001, -5000); err == nil {
		t.Fatal("more than the refund was accepted")
	}
	if err := ValidateContributionAmount(1, 0); err == nil {
		t.Fatal("zero transaction was accepted")
	}
}
