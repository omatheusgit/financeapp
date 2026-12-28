package referencecases

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// Not a reference case: the goal and savings box flows of ADR-0023 against the real base.
func TestGoalWithItsOwnBoxOnTheRealBase(t *testing.T) {
	b := newBase(t, "")
	u := b.user("goaljar")
	checking := b.account(u.Uid, "Conta", false, 100000)
	now := time.Now().In(brt)
	balance := func(id int64) int64 {
		a, err := services.Accounts.GetAccountByAccountId(b.c, u.Uid, id)
		if err != nil {
			return -1
		}
		return a.Balance
	}
	goal := goals.GoalInput{Name: "PS5", TargetAmount: 300000}
	jar := goals.JarInput{FromAccountId: checking.AccountId, TransferAmount: 30000,
		Box: savings.BoxInput{InitialBalance: 20000}}

	// Without a transfer category the transfer fails and nothing is left behind.
	if _, err := goals.Default.AddGoalWithJar(b.ctx, u.Uid, goal, jar, "", now); err == nil {
		t.Fatal("expected an error")
	}
	accounts, err := services.Accounts.GetAllAccountsByUid(b.c, u.Uid)
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := savings.XormStore{}.ListBoxes(b.ctx, u.Uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || len(boxes) != 0 || balance(checking.AccountId) != 100000 {
		t.Fatalf("left behind: %d accounts, %d boxes", len(accounts), len(boxes))
	}

	b.category(u.Uid, models.CATEGORY_TYPE_TRANSFER, "Transferência")
	created, err := goals.Default.AddGoalWithJar(b.ctx, u.Uid, goal, jar, "goal-jar-0001", now)
	if err != nil {
		t.Fatal(err)
	}
	again, err := goals.Default.AddGoalWithJar(b.ctx, u.Uid, goal, jar, "goal-jar-0001", now)
	if err != nil || !again.Replayed || again.Goal.GoalId != created.Goal.GoalId {
		t.Fatalf("replay: %+v %v", again, err)
	}
	if balance(created.AccountId) != 50000 || balance(checking.AccountId) != 70000 {
		t.Fatalf("balances %d and %d", balance(created.AccountId), balance(checking.AccountId))
	}

	noted, err := goals.Default.AddGoal(b.ctx, u.Uid, goals.GoalInput{Name: "Praia", TargetAmount: 100000, AccountId: checking.AccountId})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := goals.Default.AddContribution(b.ctx, u.Uid, noted.GoalId, 0, 25000, checking.AccountId); err != nil {
		t.Fatal(err)
	}

	list, err := goals.Default.ListGoals(b.ctx, u.Uid, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].PlaceKind != goals.PlaceJar || list[0].Progress.Saved != 50000 || list[1].Progress.Saved != 25000 {
		t.Fatalf("goals: %+v %+v", list[0].Progress, list[1].Progress)
	}

	safe, err := forecast.Default.SafeToSpend(b.ctx, u.Uid, now, brt)
	if err != nil {
		t.Fatal(err)
	}
	if safe.ReservedForGoals != 25000 || safe.SafeToSpend != 45000 {
		t.Fatalf("reserved %d, safe %d", safe.ReservedForGoals, safe.SafeToSpend)
	}

	// Removing the box unlinks its goal, which keeps what it showed; the account keeps the money.
	if _, err := savings.Default.DeleteBox(b.ctx, u.Uid, created.AccountId, savings.DeleteInput{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	after, err := goals.Default.GetGoal(b.ctx, u.Uid, created.Goal.GoalId, now)
	if err != nil || after.WholeJar || after.Progress.Saved != 50000 || balance(created.AccountId) != 50000 {
		t.Fatalf("after deleting the box: %+v %v", after, err)
	}
}
