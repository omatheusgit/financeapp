package referencecases

import (
	"context"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/bills"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/finance/schedules"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// Case 1 — "Parcela 10 de 18: o próximo mês cria só a 11, mesmo rodando a tarefa duas vezes."
func TestCase01InstallmentTenOfEighteenCreatesOnlyEleven(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso01")
	account := b.account(u.Uid, "Cartão Fictício", true, 0)
	category := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Casa")

	// Geladeira de R$ 3.600,00 em 18x, 10 já pagas antes de usar o app; a 11ª vence em 10/01/2027.
	plan := &installments.Plan{
		Uid: u.Uid, Description: "Geladeira", TotalAmount: 360000, Count: 18, AlreadyPaid: 10,
		AccountId: account.AccountId, CategoryId: category.CategoryId,
		NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: brtOffset,
	}
	if err := (installments.XormStore{}).AddPlan(b.ctx, plan); err != nil {
		t.Fatal(err)
	}

	run := day(2027, time.January, 15)
	first, err := installments.Default.GenerateDue(b.ctx, u.Uid, run)
	if err != nil {
		t.Fatal(err)
	}
	second, err := installments.Default.GenerateDue(b.ctx, u.Uid, run)
	if err != nil {
		t.Fatal(err)
	}

	if first.Created != 1 || second.Created != 0 || second.Skipped != 1 {
		t.Fatalf("first run %+v, second run %+v; want 1 created, then 0 created and 1 skipped", first, second)
	}

	created, err := (installments.XormStore{}).CreatedNumbers(b.ctx, plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 1 || created[0] != 11 {
		t.Fatalf("created installments %v, want [11]", created)
	}

	expense, _, _ := b.monthTotals(u.Uid, 2027, time.January)
	if expense != 20000 {
		t.Fatalf("January expense %d, want 20000 (one installment of R$ 200,00)", expense)
	}
	if got := b.balance(u.Uid, account.AccountId); got != -20000 {
		t.Fatalf("card balance %d, want -20000", got)
	}

	progress, err := installments.ComputeProgress(plan, created)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Paid != 11 || progress.NextNumber != 12 || progress.Remaining != 7*20000 {
		t.Fatalf("progress %+v, want 11 paid, next 12 and R$ 1.400,00 remaining", progress)
	}
}

// cardService wires the card module to the real base, as cards.Default does.
func cardService() *cards.Service {
	return &cards.Service{Store: cards.XormStore{}, Accounts: cards.BaseAccounts{}, Ledger: cards.BaseLedger{}, Transfers: cards.BaseTransfers{}}
}

func statement(t *testing.T, b *base, uid, accountId int64, year, month int, now time.Time) *cards.StatementView {
	t.Helper()
	list, e := cardService().ListStatements(b.ctx, uid, accountId, [][2]int{{year, month}}, now, brt)
	if e != nil {
		t.Fatal(e)
	}
	if len(list) != 1 || list[0].StatementView == nil {
		t.Fatalf("statements %+v, want one statement", list)
	}
	return list[0].StatementView
}

// Case 2 — "Compra antes e depois do fechamento: cai na fatura certa."
func TestCase02PurchaseBeforeAndAfterClosingLandsInTheRightStatement(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso02")
	card := b.account(u.Uid, "Cartão Fictício", true, 0)
	food := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Restaurante")

	// Fecha dia 3, vence dia 10. A fatura de janeiro/2027 cobre 04/12/2026 a 03/01/2027.
	if _, e := cardService().SaveSettings(b.ctx, u.Uid, card.AccountId, 3, 10); e != nil {
		t.Fatal(e)
	}

	b.expense(u.Uid, card.AccountId, food.CategoryId, 12000, time.Date(2027, time.January, 3, 23, 30, 0, 0, brt), "no dia do fechamento, à noite")
	b.expense(u.Uid, card.AccountId, food.CategoryId, 4550, time.Date(2027, time.January, 4, 0, 10, 0, 0, brt), "logo depois do fechamento")
	b.expense(u.Uid, card.AccountId, food.CategoryId, 3000, time.Date(2026, time.December, 4, 0, 0, 0, 0, brt), "primeiro minuto do período")

	now := day(2027, time.January, 20)
	jan := statement(t, b, u.Uid, card.AccountId, 2027, 1, now)
	feb := statement(t, b, u.Uid, card.AccountId, 2027, 2, now)

	if jan.Amount != 15000 {
		t.Errorf("January statement %d, want 15000 (120,00 + 30,00)", jan.Amount)
	}
	if feb.Amount != 4550 {
		t.Errorf("February statement %d, want 4550", feb.Amount)
	}
	if jan.Status != cards.StatusClosed || feb.Status != cards.StatusOpen {
		t.Errorf("statuses %s/%s, want closed/open", jan.Status, feb.Status)
	}
}

// Case 3 — "Pagar fatura: o saldo cai; o total de gastos não muda."
func TestCase03PayingTheStatementMovesBalanceNotSpending(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso03")
	checking := b.account(u.Uid, "Conta Corrente Fictícia", false, 500000)
	card := b.account(u.Uid, "Cartão Fictício", true, 0)
	market := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")
	b.category(u.Uid, models.CATEGORY_TYPE_TRANSFER, "Fatura do Cartão de Crédito")

	if _, e := cardService().SaveSettings(b.ctx, u.Uid, card.AccountId, 3, 10); e != nil {
		t.Fatal(e)
	}
	b.expense(u.Uid, card.AccountId, market.CategoryId, 45000, day(2026, time.December, 20), "compra no cartão")

	decBefore, _, _ := b.monthTotals(u.Uid, 2026, time.December)
	janBefore, _, _ := b.monthTotals(u.Uid, 2027, time.January)

	payDay := day(2027, time.January, 8)
	view, e := cardService().MarkPaid(b.ctx, u.Uid, cards.MarkPaidRequest{
		AccountId: card.AccountId, Year: 2027, Month: 1, PaidAmount: 45000, PaidUnixTime: payDay.Unix(),
		CreateTransfer: true, SourceAccountId: checking.AccountId,
	}, payDay, brt)
	if e != nil {
		t.Fatal(e)
	}
	if !view.PaymentTransferCreated || view.Status != cards.StatusPaid {
		t.Fatalf("statement after payment %+v, want paid with a created transfer", view)
	}

	if got := b.balance(u.Uid, checking.AccountId); got != 455000 {
		t.Errorf("checking balance %d, want 455000 (5.000,00 - 450,00)", got)
	}
	if got := b.balance(u.Uid, card.AccountId); got != 0 {
		t.Errorf("card balance %d, want 0 after paying the statement", got)
	}

	decAfter, _, _ := b.monthTotals(u.Uid, 2026, time.December)
	janAfter, _, _ := b.monthTotals(u.Uid, 2027, time.January)
	if decAfter != decBefore || janAfter != janBefore {
		t.Errorf("spending changed: December %d -> %d, January %d -> %d", decBefore, decAfter, janBefore, janAfter)
	}
	if got := statement(t, b, u.Uid, card.AccountId, 2027, 1, payDay).Amount; got != 45000 {
		t.Errorf("statement amount %d after payment, want 45000", got)
	}
	// The payment on 08/01 falls in the February period; it is not a purchase.
	if got := statement(t, b, u.Uid, card.AccountId, 2027, 2, payDay).Amount; got != 0 {
		t.Errorf("February statement %d, want 0 (the payment is not a purchase)", got)
	}
}

// baseTemplateLookup reads scheduled templates through the base service, like the override API.
type baseTemplateLookup struct{}

func (baseTemplateLookup) GetTemplate(ctx context.Context, uid, templateId int64) (*models.TransactionTemplate, error) {
	return services.TransactionTemplates.GetTemplateByTemplateId(core.NewNullContext(), uid, templateId)
}

// withLocalUTC runs fn with time.Local set to UTC, the zone of the production container.
func withLocalUTC(t *testing.T, fn func()) {
	t.Helper()
	saved := time.Local
	time.Local = time.UTC
	defer func() { time.Local = saved }()
	fn()
}

// Case 4 — "Salário pulado em um mês: volta normalmente no seguinte."
func TestCase04SkippedSalaryComesBackNextMonth(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso04")
	checking := b.account(u.Uid, "Conta Corrente Fictícia", false, 0)
	salary := b.category(u.Uid, models.CATEGORY_TYPE_INCOME, "Salário")

	// Salário fictício de R$ 4.000,00 todo dia 5, às 09:00 de Brasília (12:00 UTC).
	template := &models.TransactionTemplate{
		Uid: u.Uid, TemplateType: models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE, Name: "Salário",
		Type: models.TRANSACTION_TYPE_INCOME, CategoryId: salary.CategoryId, AccountId: checking.AccountId,
		ScheduledFrequencyType: models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY, ScheduledFrequency: "5",
		ScheduledAt: 12 * 60, ScheduledTimezoneUtcOffset: brtOffset, Amount: 400000,
	}
	if err := services.TransactionTemplates.CreateTemplate(b.c, template); err != nil {
		t.Fatal(err)
	}

	hook := &schedules.Hook{Store: schedules.XormStore{}}
	services.ScheduledTransactionHookInstance = hook

	// Fevereiro/2027 é pulado.
	override := &schedules.Override{Uid: u.Uid, TemplateId: template.TemplateId, ReferenceYear: 2027, ReferenceMonth: 2, Action: schedules.ActionSkip}
	if err := schedules.AddOverride(b.ctx, schedules.XormStore{}, baseTemplateLookup{}, override); err != nil {
		t.Fatal(err)
	}

	for _, month := range []time.Month{time.January, time.February, time.March} {
		runAt := time.Date(2027, month, 5, 12, 0, 0, 0, time.UTC)
		// The base job builds the run window with time.Local; run it twice to check idempotency.
		for i := 0; i < 2; i++ {
			withLocalUTC(t, func() {
				if err := services.Transactions.CreateScheduledTransactions(b.c, runAt.Unix(), 15*time.Minute); err != nil {
					t.Fatal(err)
				}
			})
		}
	}

	want := map[time.Month]int64{time.January: 400000, time.February: 0, time.March: 400000}
	for month, amount := range want {
		_, income, _ := b.monthTotals(u.Uid, 2027, month)
		if income != amount {
			t.Errorf("income in %s %d, want %d", month, income, amount)
		}
	}
	if got := b.balance(u.Uid, checking.AccountId); got != 800000 {
		t.Errorf("checking balance %d, want 800000 (two salaries)", got)
	}
}

// Case 5 — "Gasto retroativo: aparece no mês certo e corrige o saldo."
func TestCase05RetroactiveExpenseLandsInItsMonth(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso05")
	checking := b.account(u.Uid, "Conta Corrente Fictícia", false, 300000)
	pharmacy := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Farmácia")

	b.expense(u.Uid, checking.AccountId, pharmacy.CategoryId, 5000, day(2026, time.December, 15), "gasto de dezembro")
	decBefore, _, _ := b.monthTotals(u.Uid, 2026, time.December)

	// Lançado em dezembro, mas a compra foi em 28/10/2026.
	b.expense(u.Uid, checking.AccountId, pharmacy.CategoryId, 8990, day(2026, time.October, 28), "esquecido de outubro")

	oct, _, octByCategory := b.monthTotals(u.Uid, 2026, time.October)
	nov, _, _ := b.monthTotals(u.Uid, 2026, time.November)
	dec, _, _ := b.monthTotals(u.Uid, 2026, time.December)

	if oct != 8990 || octByCategory[pharmacy.CategoryId] != 8990 {
		t.Errorf("October expense %d (Farmácia %d), want 8990", oct, octByCategory[pharmacy.CategoryId])
	}
	if nov != 0 || dec != decBefore {
		t.Errorf("November %d and December %d (was %d); the retroactive expense must not land there", nov, dec, decBefore)
	}
	if got := b.balance(u.Uid, checking.AccountId); got != 300000-5000-8990 {
		t.Errorf("balance %d, want %d", got, 300000-5000-8990)
	}
}

// Case 6 — "Limite de R$ 500, gasto de R$ 450: mostra 90% usado."
func TestCase06LimitOf500With450SpentShows90Percent(t *testing.T) {
	b := newBase(t, "")
	u := b.user("caso06")
	checking := b.account(u.Uid, "Conta Corrente Fictícia", false, 200000)
	market := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Mercado")
	transport := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Transporte")

	svc := &limits.Service{Store: limits.XormStore{}, Categories: limits.BaseCategories{}, Spending: limits.BaseSpending{}}
	if _, err := svc.Save(b.ctx, u.Uid, &limits.SaveRequest{CategoryId: market.ParentCategoryId, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 12}); err != nil {
		t.Fatal(err)
	}

	b.expense(u.Uid, checking.AccountId, market.CategoryId, 30000, day(2026, time.December, 2), "feira")
	b.expense(u.Uid, checking.AccountId, market.CategoryId, 15000, day(2026, time.December, 16), "mercado")
	b.expense(u.Uid, checking.AccountId, transport.CategoryId, 9900, day(2026, time.December, 16), "outra categoria")
	b.expense(u.Uid, checking.AccountId, market.CategoryId, 7000, day(2027, time.January, 1), "outro mês")

	status, err := svc.Status(b.ctx, u.Uid, 2026, 12, brt)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Items) != 1 {
		t.Fatalf("limit items %+v, want one", status.Items)
	}

	item := status.Items[0]
	if item.Limit != 50000 || item.Spent != 45000 || item.Remaining != 5000 || item.Percent != 90 {
		t.Errorf("limit status %+v, want limit 50000, spent 45000, remaining 5000, 90%%", item)
	}
	if item.Level != limits.ComputeLevel(45000, 50000) {
		t.Errorf("level %v, want %v", item.Level, limits.ComputeLevel(45000, 50000))
	}
}

// Case 7 — "Usuário Pessoal busca dado da Empresa: negado."
// There is no second login for the company (the owner keeps company entries in his own login),
// so the rule that protects data is that one login never reads another login's data. Every
// finance module and the base ledger are checked with the other user's ids.
func TestCase07OneUserCannotReadAnotherUsersData(t *testing.T) {
	b := newBase(t, "")
	owner := b.user("empresa")
	other := b.user("pessoal")

	checking := b.account(owner.Uid, "Conta PJ Fictícia", false, 100000)
	card := b.account(owner.Uid, "Cartão PJ Fictício", true, 0)
	tools := b.category(owner.Uid, models.CATEGORY_TYPE_EXPENSE, "Ferramentas")
	tx := b.expense(owner.Uid, card.AccountId, tools.CategoryId, 9900, day(2026, time.December, 10), "assinatura")

	if _, e := cardService().SaveSettings(b.ctx, owner.Uid, card.AccountId, 3, 10); e != nil {
		t.Fatal(e)
	}
	limitSvc := &limits.Service{Store: limits.XormStore{}, Categories: limits.BaseCategories{}, Spending: limits.BaseSpending{}}
	if _, err := limitSvc.Save(b.ctx, owner.Uid, &limits.SaveRequest{CategoryId: tools.ParentCategoryId, Amount: 20000, ValidFromYear: 2026, ValidFromMonth: 12}); err != nil {
		t.Fatal(err)
	}
	goal, err := goals.Default.AddGoal(b.ctx, owner.Uid, goals.GoalInput{Name: "Reserva PJ", TargetAmount: 1000000, Color: "000000"})
	if err != nil {
		t.Fatal(err)
	}
	bill, e := bills.Default.AddBill(b.ctx, owner.Uid, bills.BillInput{Name: "DAS", ExpectedAmount: 7600, DueDay: 20, AccountId: checking.AccountId, CategoryId: tools.CategoryId, StartYear: 2026, StartMonth: 12, Active: true})
	if e != nil {
		t.Fatal(e)
	}
	plan := &installments.Plan{Uid: owner.Uid, Description: "Notebook", TotalAmount: 600000, Count: 10, AccountId: card.AccountId, CategoryId: tools.CategoryId, NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: brtOffset}
	if err := (installments.XormStore{}).AddPlan(b.ctx, plan); err != nil {
		t.Fatal(err)
	}

	now := day(2026, time.December, 18)
	deny := func(name string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: the other user was not denied", name)
		}
	}

	_, err = services.Accounts.GetAccountByAccountId(b.c, other.Uid, checking.AccountId)
	deny("base account", err)
	_, err = services.Transactions.GetTransactionByTransactionId(b.c, other.Uid, tx.TransactionId)
	deny("base transaction", err)
	deny("base transaction modify", services.Transactions.ModifyTransaction(b.c, &models.Transaction{TransactionId: tx.TransactionId, Uid: other.Uid, Type: tx.Type, AccountId: tx.AccountId, CategoryId: tx.CategoryId, Amount: 1, TransactionTime: tx.TransactionTime, TimezoneUtcOffset: brtOffset}, false, 0, nil, nil, nil, nil))
	deny("base transaction delete", services.Transactions.DeleteTransaction(b.c, other.Uid, tx.TransactionId))
	if got := b.balance(owner.Uid, card.AccountId); got != -9900 {
		t.Errorf("owner card balance %d after the other user's attempts, want -9900", got)
	}

	if _, e := cardService().ListStatements(b.ctx, other.Uid, card.AccountId, [][2]int{{2027, 1}}, now, brt); e == nil {
		t.Errorf("card statements: the other user was not denied")
	}
	if _, e := cardService().SaveSettings(b.ctx, other.Uid, card.AccountId, 5, 15); e == nil {
		t.Errorf("card settings: the other user was not denied")
	}
	if list, err := cardService().ListCards(b.ctx, other.Uid, 2027, 1, now, brt); err != nil || len(list) != 0 {
		t.Errorf("card list of the other user %v (err %v), want empty", list, err)
	}

	if _, err := limitSvc.Save(b.ctx, other.Uid, &limits.SaveRequest{CategoryId: tools.ParentCategoryId, Amount: 1, ValidFromYear: 2026, ValidFromMonth: 12}); err == nil {
		t.Errorf("limit on another user's category: not denied")
	}
	if status, err := limitSvc.Status(b.ctx, other.Uid, 2026, 12, brt); err != nil || len(status.Items) != 0 {
		t.Errorf("limit status of the other user %+v (err %v), want empty", status, err)
	}

	_, err = goals.Default.GetGoal(b.ctx, other.Uid, goal.GoalId, now)
	deny("goal", err)
	deny("goal delete", goals.Default.DeleteGoal(b.ctx, other.Uid, goal.GoalId, now))
	_, err = goals.Default.AddContribution(b.ctx, other.Uid, goal.GoalId, 0, 1000, 0)
	deny("goal contribution", err)

	if e := bills.Default.DeleteBill(b.ctx, other.Uid, bill.BillId); e == nil {
		t.Errorf("bill delete: the other user was not denied")
	}
	if list, e := bills.Default.ListBills(b.ctx, other.Uid); e != nil || len(list) != 0 {
		t.Errorf("bills of the other user %v (err %v), want empty", list, e)
	}

	if plans, err := (installments.XormStore{}).ListActivePlans(b.ctx, other.Uid); err != nil || len(plans) != 0 {
		t.Errorf("installment plans of the other user %v (err %v), want empty", plans, err)
	}
	if res, err := installments.Default.GenerateDue(b.ctx, other.Uid, day(2027, time.January, 15)); err != nil || res.Created != 0 {
		t.Errorf("generate for the other user %+v (err %v), want nothing created", res, err)
	}

	if _, err := services.Transactions.GetTransactionByTransactionId(b.c, owner.Uid, tx.TransactionId); err != nil {
		t.Errorf("the owner can no longer read the transaction: %v", err)
	}
}

// An installment plan linked to a goal adds each posted installment (remainder included) to the
// goal's saved amount, a re-run adds nothing, and the plan check refuses archived or foreign goals.
func TestInstallmentPlanLinkedToGoalAddsProgress(t *testing.T) {
	b := newBase(t, "")
	u := b.user("metaparcela")
	other := b.user("metaparcela2")
	account := b.account(u.Uid, "Cartão Fictício", true, 0)
	category := b.category(u.Uid, models.CATEGORY_TYPE_EXPENSE, "Casa")
	now := day(2027, time.March, 20)

	goal, err := goals.Default.AddGoal(b.ctx, u.Uid, goals.GoalInput{Name: "Geladeira", TargetAmount: 360000, Color: "000000"})
	if err != nil {
		t.Fatal(err)
	}

	saved := func() int64 {
		t.Helper()
		g, err := goals.Default.GetGoal(b.ctx, u.Uid, goal.GoalId, now)
		if err != nil {
			t.Fatal(err)
		}
		return g.Progress.Saved
	}

	// R$ 1.000,01 in 3x: 33334 + 33334 + 33333.
	plan := &installments.Plan{
		Uid: u.Uid, Description: "Geladeira", TotalAmount: 100001, Count: 3, GoalId: goal.GoalId,
		AccountId: account.AccountId, CategoryId: category.CategoryId,
		NextDueYear: 2027, NextDueMonth: 1, DueDay: 10, TimezoneUtcOffset: brtOffset,
	}
	if err := (installments.XormStore{}).AddPlan(b.ctx, plan); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		run         time.Time
		wantCreated int
		wantSaved   int64
	}{
		{day(2027, time.January, 15), 1, 33334},
		{day(2027, time.January, 15), 0, 33334}, // re-run: nothing new
		{day(2027, time.March, 15), 2, 100001},
		{day(2027, time.March, 15), 0, 100001},
	} {
		res, err := installments.Default.GenerateDue(b.ctx, u.Uid, step.run)
		if err != nil {
			t.Fatal(err)
		}
		if res.Created != step.wantCreated || len(res.Errors) != 0 {
			t.Fatalf("run at %s: %+v, want %d created and no errors", step.run.Format("2006-01-02"), res, step.wantCreated)
		}
		if got := saved(); got != step.wantSaved {
			t.Fatalf("saved %d after run at %s, want %d", got, step.run.Format("2006-01-02"), step.wantSaved)
		}
	}

	// The plan check: active goal passes; foreign, missing and archived goals do not.
	lookup := installments.GoalLookup{}
	if err := lookup.CheckGoal(b.ctx, u.Uid, goal.GoalId); err != nil {
		t.Fatalf("active goal refused: %v", err)
	}
	if err := lookup.CheckGoal(b.ctx, other.Uid, goal.GoalId); err == nil {
		t.Fatal("another user's goal accepted")
	}
	if err := lookup.CheckGoal(b.ctx, u.Uid, goal.GoalId+1000); err == nil {
		t.Fatal("missing goal accepted")
	}
	if _, err := goals.Default.UpdateGoal(b.ctx, u.Uid, goal.GoalId, goals.GoalInput{Name: "Geladeira", TargetAmount: 360000, Color: "000000", Status: goals.StatusArchived}); err != nil {
		t.Fatal(err)
	}
	if err := lookup.CheckGoal(b.ctx, u.Uid, goal.GoalId); err == nil {
		t.Fatal("archived goal accepted")
	}
}
