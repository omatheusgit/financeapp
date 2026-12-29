package goals

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Kinds of the place of a goal (ADR-0023).
const (
	PlacePending = "pending"
	PlaceAccount = "account"
	PlaceJar     = "jar"
)

// JarValue is what a savings box shows (recorded balance plus estimated yield) and what
// redeeming it today would pay after taxes.
type JarValue struct {
	Value int64
	Net   int64
}

// Jars reads the savings boxes.
type Jars interface {
	BoxAccountIds(ctx context.Context, uid int64) ([]int64, error)
	JarValue(ctx context.Context, uid, accountId int64, now time.Time) (JarValue, error)
}

// PlaceAmount is what a goal noted in one account.
type PlaceAmount struct {
	AccountId int64 `json:"accountId,string"`
	Amount    int64 `json:"amount"`
}

// GoalRef names a goal.
type GoalRef struct {
	Id   int64  `json:"id,string"`
	Name string `json:"name"`
}

// state is what is needed to tell where the money of every goal of a user is.
type state struct {
	goals    []*Goal
	contribs map[int64][]*Contribution
	txs      map[int64]*models.Transaction
	accounts map[int64]*models.Account
	jars     map[int64]bool
}

// load reads the goals and their contributions, and the accounts and boxes when a goal, a
// contribution or one of "places" points to an account.
func (s *Service) load(ctx context.Context, uid int64, places ...int64) (*state, error) {
	goals, err := s.Store.ListGoals(ctx, uid)
	if err != nil {
		return nil, err
	}

	all, err := s.Store.ListAllContributions(ctx, uid)
	if err != nil {
		return nil, err
	}

	st := &state{goals: goals, contribs: map[int64][]*Contribution{}, txs: map[int64]*models.Transaction{},
		accounts: map[int64]*models.Account{}, jars: map[int64]bool{}}

	ids := make([]int64, 0)
	for _, c := range all {
		st.contribs[c.GoalId] = append(st.contribs[c.GoalId], c)
		if c.TransactionId > 0 {
			ids = append(ids, c.TransactionId)
		}
	}
	for _, list := range st.contribs {
		sort.Slice(list, func(i, j int) bool {
			if list[i].CreatedUnixTime != list[j].CreatedUnixTime {
				return list[i].CreatedUnixTime < list[j].CreatedUnixTime
			}
			return list[i].ContributionId < list[j].ContributionId
		})
	}

	if len(ids) > 0 {
		txs, err := s.Ledger.GetTransactions(ctx, uid, ids)
		if err != nil {
			return nil, err
		}
		for _, tx := range txs {
			st.txs[tx.TransactionId] = tx
		}
	}

	needed := len(all) > 0 || slices.ContainsFunc(places, func(id int64) bool { return id > 0 }) ||
		slices.ContainsFunc(goals, func(g *Goal) bool { return g.AccountId > 0 })
	if !needed {
		return st, nil
	}

	accounts, err := s.Ledger.ListAccounts(ctx, uid)
	if err != nil {
		return nil, err
	}
	for _, a := range accounts {
		if !a.Deleted {
			st.accounts[a.AccountId] = a
		}
	}

	if s.Jars != nil {
		boxes, err := s.Jars.BoxAccountIds(ctx, uid)
		if err != nil {
			return nil, err
		}
		for _, id := range boxes {
			st.jars[id] = st.accounts[id] != nil
		}
	}

	return st, nil
}

// noted is the initial amount plus every contribution of the goal.
func (st *state) noted(g *Goal) int64 {
	total := g.InitialAmount
	for _, c := range st.contribs[g.GoalId] {
		total += c.Amount
	}

	return total
}

// accountOf is the account where the money of a contribution sits, 0 when nowhere (money that
// already left in an expense or installment is not put aside anywhere).
func (st *state) accountOf(c *Contribution) int64 {
	if c.TransactionId <= 0 {
		return c.AccountId
	}

	tx := st.txs[c.TransactionId]
	switch {
	case tx == nil:
		return c.AccountId
	case tx.Type == models.TRANSACTION_DB_TYPE_EXPENSE && c.Amount > 0:
		return 0
	case c.AccountId > 0:
		return c.AccountId
	case tx.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT && c.Amount > 0:
		return tx.RelatedAccountId
	default:
		return tx.AccountId
	}
}

func (st *state) timeOf(c *Contribution) int64 {
	if tx := st.txs[c.TransactionId]; tx != nil {
		return utils.GetUnixTimeFromTransactionTime(tx.TransactionTime)
	}

	return c.CreatedUnixTime
}

// buckets splits what a goal noted by account, with the contributions dated before "before"
// (0 = all). A withdrawal comes out of its own account when the goal has money there, else of
// the goal's place and then of the others: old withdrawals name the destination, not the source.
func (st *state) buckets(g *Goal, before int64) map[int64]int64 {
	result := map[int64]int64{}
	if g.AccountId > 0 {
		result[g.AccountId] = g.InitialAmount
	}

	var withdrawals []*Contribution
	for _, c := range st.contribs[g.GoalId] {
		if before > 0 && st.timeOf(c) >= before {
			continue
		}
		if c.Amount < 0 {
			withdrawals = append(withdrawals, c)
		} else if id := st.accountOf(c); id > 0 {
			result[id] += c.Amount
		}
	}

	for _, c := range withdrawals {
		left := -c.Amount
		order := []int64{st.accountOf(c), g.AccountId}
		others := make([]int64, 0, len(result))
		for id := range result {
			others = append(others, id)
		}
		sort.Slice(others, func(i, j int) bool { return others[i] < others[j] })

		for _, id := range append(order, others...) {
			take := min(left, result[id])
			if take > 0 {
				result[id] -= take
				left -= take
			}
		}
	}

	for id, amount := range result {
		if amount <= 0 {
			delete(result, id)
		}
	}

	return result
}

// uses says whether the goal keeps, or says it keeps, money in the account.
func (st *state) uses(g *Goal, accountId int64) bool {
	return g.Status == StatusActive && (g.AccountId == accountId || st.buckets(g, 0)[accountId] > 0)
}

// owns says whether the goal shows the value of its savings box: it asked to and no other
// active goal uses that box.
func (st *state) owns(g *Goal) bool {
	if !g.WholeJar || g.Status != StatusActive || !st.jars[g.AccountId] {
		return false
	}

	for _, other := range st.goals {
		if other.GoalId != g.GoalId && st.uses(other, g.AccountId) {
			return false
		}
	}

	return true
}

// owner is the goal, other than goalId, that owns the whole box, or nil.
func (st *state) owner(accountId, goalId int64) *Goal {
	for _, g := range st.goals {
		if g.GoalId != goalId && g.AccountId == accountId && st.owns(g) {
			return g
		}
	}

	return nil
}

// notedByAccount adds what the active goals noted in each account; whole box owners noted nothing.
func (st *state) notedByAccount(before int64) map[int64]int64 {
	result := map[int64]int64{}
	for _, g := range st.goals {
		if g.Status != StatusActive || st.owns(g) {
			continue
		}
		for id, amount := range st.buckets(g, before) {
			result[id] += amount
		}
	}

	return result
}

// Reservations returns what the active goals noted in each account: in total and the part
// added since monthStart (negative when more was taken out).
func (s *Service) Reservations(ctx context.Context, uid, monthStart int64) (map[int64]int64, map[int64]int64, error) {
	st, err := s.load(ctx, uid)
	if err != nil {
		return nil, nil, err
	}

	total := st.notedByAccount(0)
	month := map[int64]int64{}
	for id, amount := range total {
		month[id] = amount
	}
	for id, amount := range st.notedByAccount(monthStart) {
		month[id] -= amount
	}

	return total, month, nil
}

// views computes the progress and the place of every goal.
func (s *Service) views(ctx context.Context, uid int64, st *state, now time.Time) ([]GoalWithProgress, error) {
	currency, err := s.Ledger.DefaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	jarValues := map[int64]JarValue{}
	jarValue := func(id int64) (JarValue, error) {
		if v, ok := jarValues[id]; ok {
			return v, nil
		}
		v, err := s.Jars.JarValue(ctx, uid, id, now)
		if err == nil {
			jarValues[id] = v
		}
		return v, err
	}

	sums := st.notedByAccount(0)
	short := map[int64]int64{}
	for id, sum := range sums {
		var have int64
		if st.jars[id] {
			v, err := jarValue(id)
			if err != nil {
				return nil, err
			}
			have = v.Value
		} else if a := st.accounts[id]; a != nil {
			have = a.Balance
		}
		short[id] = max(sum-max(have, 0), 0)
	}

	result := make([]GoalWithProgress, 0, len(st.goals))
	for _, g := range st.goals {
		view := GoalWithProgress{Goal: g, PlaceKind: PlacePending, Currency: currency, SharedWith: []GoalRef{}, Places: []PlaceAmount{}}
		noted := st.noted(g)
		buckets := st.buckets(g, 0)

		var shortfall int64
		for id, amount := range buckets {
			view.Places = append(view.Places, PlaceAmount{AccountId: id, Amount: amount})
			if g.Status == StatusActive {
				shortfall += short[id]
			}
		}
		sort.Slice(view.Places, func(i, j int) bool { return view.Places[i].AccountId < view.Places[j].AccountId })

		var jar JarValue
		if a := st.accounts[g.AccountId]; a != nil {
			view.PlaceKind, view.Currency = PlaceAccount, a.Currency
			if st.jars[g.AccountId] {
				view.PlaceKind = PlaceJar
				if jar, err = jarValue(g.AccountId); err != nil {
					return nil, err
				}
			}
			for _, other := range st.goals {
				if other.GoalId != g.GoalId && st.uses(other, g.AccountId) {
					view.SharedWith = append(view.SharedWith, GoalRef{Id: other.GoalId, Name: other.Name})
				}
			}
		}

		if st.owns(g) {
			view.Progress = progressOf(g, jar.Value, jar.Net >= g.TargetAmount, g.LinkedAmount, g.LinkedUnixTime, now)
			view.Progress.Source = SourceJar
		} else {
			reached := noted >= g.TargetAmount && shortfall == 0 &&
				(g.Status != StatusActive || view.PlaceKind != PlaceJar || jar.Net >= g.TargetAmount)
			view.Progress = progressOf(g, noted, reached, g.InitialAmount, g.CreatedUnixTime, now)
			view.Progress.Source = SourceNoted
		}

		view.Progress.Noted, view.Progress.Shortfall = noted, shortfall
		if view.PlaceKind == PlaceJar {
			view.Progress.NetValue = jar.Net
			view.Progress.MissingAfterTax = max(g.TargetAmount-jar.Net, 0)
		}

		result = append(result, view)
	}

	sort.SliceStable(result, func(i, j int) bool {
		if result[i].DisplayOrder != result[j].DisplayOrder {
			return result[i].DisplayOrder < result[j].DisplayOrder
		}
		return result[i].GoalId < result[j].GoalId
	})

	return result, nil
}

// checkPlace returns the account when it can hold the money of a goal: an existing asset
// account without sub accounts.
func (st *state) checkPlace(accountId int64) (*models.Account, error) {
	a := st.accounts[accountId]
	if a == nil {
		return nil, errAccountNotFound
	}
	if a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || !a.Category.IsAsset() || a.Category == models.ACCOUNT_CATEGORY_MEAL_VOUCHER {
		return nil, ErrPlaceNotAllowed
	}

	return a, nil
}

// checkCurrency refuses an account in another currency than the money the goal already has.
// previous is the place the goal had.
func (s *Service) checkCurrency(ctx context.Context, uid int64, st *state, g *Goal, previous int64, account *models.Account) error {
	currency := ""
	for _, c := range st.contribs[g.GoalId] {
		if a := st.accounts[st.accountOf(c)]; a != nil {
			currency = a.Currency
			break
		}
	}

	if currency == "" && st.noted(g) != 0 {
		if a := st.accounts[previous]; a != nil {
			currency = a.Currency
		} else {
			var err error
			if currency, err = s.Ledger.DefaultCurrency(ctx, uid); err != nil {
				return err
			}
		}
	}

	if currency != "" && currency != account.Currency {
		return ErrCurrencyMismatch
	}

	return nil
}

// jarShare is the pending change of a box owner to a noted amount.
type jarShare struct {
	owner  *Goal
	amount int64
	adjust int64
}

// planShare is what has to happen to the owner of the box before goalId puts "joining" there.
// It returns nil when nobody owns the box.
func (s *Service) planShare(ctx context.Context, uid int64, st *state, accountId, goalId, joining int64, ownerAmount *int64, now time.Time) (*jarShare, error) {
	owner := st.owner(accountId, goalId)
	if owner == nil {
		return nil, nil
	}
	if ownerAmount == nil {
		return nil, ErrJarShareRequired
	}

	v, err := s.Jars.JarValue(ctx, uid, accountId, now)
	if err != nil {
		return nil, err
	}
	if *ownerAmount < 0 || *ownerAmount > MaxAmount || joining < 0 || *ownerAmount+joining > v.Value {
		return nil, ErrJarShareTooBig
	}

	return &jarShare{owner: owner, amount: *ownerAmount, adjust: *ownerAmount - st.noted(owner)}, nil
}

// applyShare moves the owner of a box to the noted amount.
func (s *Service) applyShare(ctx context.Context, uid int64, share *jarShare) error {
	if share == nil {
		return nil
	}

	if share.adjust != 0 {
		c := &Contribution{Uid: uid, GoalId: share.owner.GoalId, AccountId: share.owner.AccountId, Amount: share.adjust}
		if err := s.Store.AddContribution(ctx, c); err != nil {
			return err
		}
	}

	owner := *share.owner
	owner.WholeJar = false

	return s.Store.UpdateGoal(ctx, &owner)
}

// LeaveJar unlinks the goals of a deleted box; linking one again is up to the user. When the money
// moved to another account (movedTo), the goals that kept it there follow it. A goal that owned the
// whole box showed its balance, so it notes exactly that, whether it had noted more or less: a
// withdrawal made on the box itself is noted nowhere else. When goals join a box that another one
// owns whole, that goal first notes what it showed. Other goals keep what they noted.
func (s *Service) LeaveJar(ctx context.Context, uid, accountId, movedTo, balance int64) error {
	st, err := s.load(ctx, uid, accountId)
	if err != nil {
		return err
	}

	// Who owned the box is read before any goal changes.
	var owner *Goal
	for _, g := range st.goals {
		if g.Status == StatusActive && g.WholeJar && g.AccountId == accountId && !slices.ContainsFunc(st.goals, func(other *Goal) bool {
			return other.GoalId != g.GoalId && st.uses(other, accountId)
		}) {
			owner = g
		}
	}

	if movedTo != 0 && slices.ContainsFunc(st.goals, func(g *Goal) bool { return st.uses(g, accountId) }) {
		if err := s.freezeOwner(ctx, uid, st, movedTo, balance); err != nil {
			return err
		}
	}

	for _, g := range st.goals {
		changed := false

		// Noted before the contributions move, so the total does not depend on where they are.
		if g == owner {
			place := movedTo
			if place == 0 {
				place = accountId
			}
			if adjust := balance - st.noted(g); adjust != 0 {
				c := &Contribution{Uid: uid, GoalId: g.GoalId, AccountId: place, Amount: adjust}
				if err := s.Store.AddContribution(ctx, c); err != nil {
					return err
				}
			}
		}

		if movedTo != 0 && (g == owner || st.uses(g, accountId)) {
			var ids []int64
			for _, c := range st.contribs[g.GoalId] {
				if st.accountOf(c) == accountId {
					ids = append(ids, c.ContributionId)
				}
			}
			if len(ids) > 0 {
				if err := s.Store.MoveContributions(ctx, uid, ids, movedTo); err != nil {
					return err
				}
			}
			if g.AccountId == accountId {
				g.AccountId, changed = movedTo, true
			}
		}

		if g.WholeJar && (g.AccountId == accountId || g == owner) {
			g.WholeJar, changed = false, true
		}

		if changed {
			if err := s.Store.UpdateGoal(ctx, g); err != nil {
				return err
			}
		}
	}

	return nil
}

// freezeOwner makes the goal that owns the destination box note what it showed before "arriving"
// got there, so that goals joining the box do not take it away.
func (s *Service) freezeOwner(ctx context.Context, uid int64, st *state, accountId, arriving int64) error {
	owner := st.owner(accountId, 0)
	if owner == nil {
		return nil
	}

	v, err := s.Jars.JarValue(ctx, uid, accountId, time.Now())
	if err != nil {
		return err
	}

	share := &jarShare{owner: owner, adjust: max(v.Value-arriving, 0) - st.noted(owner)}
	if err := s.applyShare(ctx, uid, share); err != nil {
		return err
	}
	owner.WholeJar = false // the loop over the goals saves this same value

	return nil
}

// SumByGoal adds up contribution amounts per goal.
func SumByGoal(contributions []*Contribution) map[int64]int64 {
	sums := make(map[int64]int64)
	for _, c := range contributions {
		sums[c.GoalId] += c.Amount
	}

	return sums
}
