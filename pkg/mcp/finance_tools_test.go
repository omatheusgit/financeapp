package mcp

import (
	"context"
	"encoding/json/v2"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

type fakeForecast struct{ result *forecast.SafeToSpend }

func (f fakeForecast) SafeToSpend(_ context.Context, _ int64, _ time.Time, _ *time.Location) (*forecast.SafeToSpend, error) {
	return f.result, nil
}

type fakeLimits struct {
	status     *limits.MonthStatus
	year, mnth *int
}

func (f fakeLimits) Status(_ context.Context, _ int64, year, month int, _ *time.Location) (*limits.MonthStatus, error) {
	*f.year, *f.mnth = year, month
	return f.status, nil
}

type fakeCards struct{ byMonth map[int][]*cards.CardView }

func (f fakeCards) ListCards(_ context.Context, _ int64, _ int, month int, _ time.Time, _ *time.Location) ([]*cards.CardView, error) {
	return f.byMonth[month], nil
}

type fakeGoals struct{ list []goals.GoalWithProgress }

func (f fakeGoals) ListGoals(_ context.Context, _ int64, _ time.Time) ([]goals.GoalWithProgress, error) {
	return f.list, nil
}

type fakePlans struct{ plans []*installments.Plan }

func (f fakePlans) ListActivePlans(_ context.Context, _ int64) ([]*installments.Plan, error) {
	return f.plans, nil
}

type fakeCategories struct{ names map[int64]string }

func (f fakeCategories) CategoryNames(_ core.Context, _ int64) (map[int64]string, error) {
	return f.names, nil
}

type fakeServices struct {
	MCPAvailableServices
	finance *FinanceServices
}

func (f fakeServices) GetFinanceServices() *FinanceServices { return f.finance }

// fixed "now": 2026-12-21 12:00 in UTC-3.
func setFinanceNow(t *testing.T) {
	t.Helper()
	previous := financeNow
	financeNow = func() time.Time { return time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { financeNow = previous })
}

func newFinanceTestContext() *core.WebContext {
	ginContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	ginContext.Request = httptest.NewRequest("POST", "/mcp", nil)
	ginContext.Request.Header.Set(core.ClientTimezoneNameHeaderName, "Etc/GMT+3")

	return &core.WebContext{Context: ginContext}
}

func TestFormatMoney(t *testing.T) {
	testCases := []struct {
		name     string
		cents    int64
		currency string
		expected string
	}{
		{"zero", 0, "", "R$ 0,00"},
		{"cents only", 5, "BRL", "R$ 0,05"},
		{"thousands", 123456, "BRL", "R$ 1.234,56"},
		{"millions", 123456789012, "", "R$ 1.234.567.890,12"},
		{"negative", -50, "", "-R$ 0,50"},
		{"negative thousands", -100000, "", "-R$ 1.000,00"},
		{"exact group boundary", 100000, "", "R$ 1.000,00"},
		{"other currency", 1000, "USD", "USD 10,00"},
		{"min int64", -9223372036854775808, "", "-R$ 92.233.720.368.547.758,08"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, formatMoney(tc.cents, tc.currency))
		})
	}
}

func TestFinanceToolsRegistration(t *testing.T) {
	initializeMCPContainerTest(t)

	expected := map[string]core.MCPToolType{
		"query_finance_safe_to_spend":   core.MCP_TOOL_TYPE_QUERY_FINANCE_SAFE_TO_SPEND,
		"query_finance_category_limits": core.MCP_TOOL_TYPE_QUERY_FINANCE_CATEGORY_LIMITS,
		"query_finance_card_statements": core.MCP_TOOL_TYPE_QUERY_FINANCE_CARD_STATEMENTS,
		"query_finance_goals":           core.MCP_TOOL_TYPE_QUERY_FINANCE_GOALS,
	}
	found := 0

	for _, tool := range Container.GetMCPTools() {
		toolType, isFinance := expected[tool.Name]

		if !isFinance {
			continue
		}

		found++
		assert.Equal(t, toolType, tool.ToolType, tool.Name)
		assert.True(t, tool.Annotations.ReadOnlyHint, tool.Name)
		assert.False(t, tool.Annotations.DestructiveHint, tool.Name)
		assert.True(t, tool.Annotations.IdempotentHint, tool.Name)
		assert.False(t, tool.Annotations.OpenWorldHint, tool.Name)
		assert.NotNil(t, tool.InputSchema, tool.Name)
		assert.NotNil(t, tool.OutputSchema, tool.Name)
	}

	assert.Equal(t, len(expected), found)
}

func TestFinanceToolHandlersAreReadOnly(t *testing.T) {
	handlers := []MCPToolHandler[MCPTextContent]{
		MCPQueryFinanceSafeToSpendToolHandler,
		MCPQueryFinanceCategoryLimitsToolHandler,
		MCPQueryFinanceCardStatementsToolHandler,
		MCPQueryFinanceGoalsToolHandler,
	}

	for _, handler := range handlers {
		assert.Equal(t, MCP_TOOL_DATA_OPERATION_READ_ONLY, handler.DataOperationType(), handler.Name())
		assert.True(t, handler.IsIdempotent(), handler.Name())
	}
}

func TestQueryFinanceSafeToSpendHandle(t *testing.T) {
	setFinanceNow(t)
	finance := &FinanceServices{Forecast: fakeForecast{&forecast.SafeToSpend{
		Currency: "BRL", Available: 500000, UnpaidBills: 123456, UnpaidStatements: 100000, UnpaidInstallments: 5,
		SafeToSpend: 276539, DaysLeft: 11, PerDay: 25140, SkippedCurrencies: []string{"USD"},
	}}}

	structured, content, err := MCPQueryFinanceSafeToSpendToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{}, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

	assert.Nil(t, err)
	response := structured.(*MCPQueryFinanceSafeToSpendResponse)
	assert.Equal(t, "R$ 5.000,00", response.Available)
	assert.Equal(t, "R$ 1.234,56", response.UnpaidBills)
	assert.Equal(t, "R$ 1.000,00", response.UnpaidStatements)
	assert.Equal(t, "R$ 0,05", response.UnpaidInstallments)
	assert.Equal(t, "R$ 2.765,39", response.SafeToSpend)
	assert.Equal(t, "R$ 251,40", response.PerDay)
	assert.Equal(t, 11, response.DaysLeft)
	assert.Equal(t, []string{"USD"}, response.SkippedCurrencies)
	assert.Len(t, content, 1)

	var decoded map[string]any
	assert.Nil(t, json.Unmarshal([]byte(content[0].Text), &decoded))
	assert.Equal(t, "R$ 2.765,39", decoded["safeToSpend"])
}

func TestQueryFinanceCategoryLimitsHandle(t *testing.T) {
	setFinanceNow(t)
	status := &limits.MonthStatus{Year: 2026, Month: 12, OtherCurrencyExcluded: true, Items: []limits.LimitStatus{
		{CategoryId: 10, Limit: 80000, Spent: 90000, Remaining: -10000, Percent: 112.5, Level: limits.LevelOver},
		{CategoryId: 11, Limit: 50000, Spent: 10000, Remaining: 40000, Percent: 20, Level: limits.LevelOk},
		{CategoryId: 99, Limit: 100, Spent: 0, Remaining: 100, Percent: 0, Level: limits.LevelOk},
	}}
	names := map[int64]string{10: "Mercado", 11: "Lazer"}

	testCases := []struct {
		name          string
		arguments     string
		expectedYear  int
		expectedMonth int
	}{
		{"defaults to the current month in the client time zone", "", 2026, 12},
		{"empty object", "{}", 2026, 12},
		{"explicit year and month", `{"year":2026,"month":3}`, 2026, 3},
		{"only month uses current year", `{"month":1}`, 2026, 1},
		{"only year uses current month", `{"year":2025}`, 2025, 12},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var year, month int
			finance := &FinanceServices{Limits: fakeLimits{status, &year, &month}, Categories: fakeCategories{names}}
			request := &MCPCallToolRequest{}

			if tc.arguments != "" {
				request.Arguments = []byte(tc.arguments)
			}

			structured, _, err := MCPQueryFinanceCategoryLimitsToolHandler.Handle(newFinanceTestContext(), request, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

			assert.Nil(t, err)
			assert.Equal(t, tc.expectedYear, year)
			assert.Equal(t, tc.expectedMonth, month)

			response := structured.(*MCPQueryFinanceCategoryLimitsResponse)
			assert.True(t, response.OtherCurrencyExcluded)
			assert.Len(t, response.Limits, 3)
			assert.Equal(t, &MCPFinanceCategoryLimit{CategoryName: "Mercado", Limit: "R$ 800,00", Spent: "R$ 900,00", Remaining: "-R$ 100,00", Percent: 112.5, Level: "over"}, response.Limits[0])
			assert.Equal(t, "Lazer", response.Limits[1].CategoryName)
			assert.Equal(t, "ok", response.Limits[1].Level)
			assert.Equal(t, "#99", response.Limits[2].CategoryName)
		})
	}
}

func TestQueryFinanceCategoryLimitsHandle_InvalidArguments(t *testing.T) {
	setFinanceNow(t)
	var year, month int
	finance := &FinanceServices{Limits: fakeLimits{&limits.MonthStatus{}, &year, &month}, Categories: fakeCategories{}}

	_, _, err := MCPQueryFinanceCategoryLimitsToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{Arguments: []byte(`{"year":"x"}`)}, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

	assert.NotNil(t, err)
}

func TestQueryFinanceCardStatementsHandle(t *testing.T) {
	setFinanceNow(t)
	// 2026-12-21 and 2026-12-28 12:00 UTC-3.
	closing := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC).Unix()
	due := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC).Unix()
	start := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC).Unix()
	paidAt := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC).Unix()

	finance := &FinanceServices{Cards: fakeCards{map[int][]*cards.CardView{
		12: {
			{AccountId: 1, Name: "Cartao A", Currency: "BRL", Configured: true, ClosingDay: 21, DueDay: 28,
				Statement: &cards.StatementView{Year: 2026, Month: 12, PeriodStartUnixTime: start, ClosingUnixTime: closing, DueUnixTime: due, Amount: 123456, Status: cards.StatusClosed, Overdue: false}},
			{AccountId: 2, Name: "Cartao B", Currency: "BRL"},
		},
		1: {
			{AccountId: 1, Name: "Cartao A", Currency: "BRL", Configured: true, ClosingDay: 21, DueDay: 28,
				Statement: &cards.StatementView{Year: 2027, Month: 1, PeriodStartUnixTime: closing, ClosingUnixTime: closing + 31*86400, DueUnixTime: paidAt, Amount: 5000, Status: cards.StatusPaid, PaidAmount: 5000, PaidUnixTime: paidAt}},
			{AccountId: 2, Name: "Cartao B", Currency: "BRL"},
		},
	}}}

	structured, content, err := MCPQueryFinanceCardStatementsToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{}, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

	assert.Nil(t, err)
	assert.Len(t, content, 1)
	response := structured.(*MCPQueryFinanceCardStatementsResponse)
	assert.Len(t, response.Cards, 2)

	cardA := response.Cards[0]
	assert.Equal(t, "Cartao A", cardA.Name)
	assert.True(t, cardA.Configured)
	assert.Len(t, cardA.Statements, 2)
	assert.Equal(t, &MCPFinanceStatement{
		DueMonth: "2026-12", PeriodStart: "2026-11-22", ClosingDate: "2026-12-21", DueDate: "2026-12-28",
		Amount: "R$ 1.234,56", Status: "closed",
	}, cardA.Statements[0])
	assert.Equal(t, "2027-01", cardA.Statements[1].DueMonth)
	assert.True(t, cardA.Statements[1].Paid)
	assert.Equal(t, "R$ 50,00", cardA.Statements[1].PaidAmount)
	assert.Equal(t, "2027-01-05", cardA.Statements[1].PaidDate)

	cardB := response.Cards[1]
	assert.False(t, cardB.Configured)
	assert.Empty(t, cardB.Statements)
}

func TestQueryFinanceCardStatementsHandle_NoCards(t *testing.T) {
	setFinanceNow(t)
	finance := &FinanceServices{Cards: fakeCards{}}

	structured, content, err := MCPQueryFinanceCardStatementsToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{}, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

	assert.Nil(t, err)
	assert.Equal(t, `{"cards":[]}`, content[0].Text)
	assert.Empty(t, structured.(*MCPQueryFinanceCardStatementsResponse).Cards)
}

func TestQueryFinanceGoalsHandle(t *testing.T) {
	setFinanceNow(t)
	target := time.Date(2027, 6, 30, 12, 0, 0, 0, time.UTC).Unix()

	finance := &FinanceServices{
		Goals: fakeGoals{[]goals.GoalWithProgress{
			{
				Goal:     &goals.Goal{GoalId: 7, Name: "Viagem", Status: goals.StatusActive, TargetAmount: 800000, TargetUnixTime: target},
				Progress: goals.Progress{Saved: 150000, Remaining: 650000, Percent: 18, HasTargetDate: true, MonthsLeft: 7, MonthlyNeeded: 92858, OnTrack: true},
			},
			{
				Goal:     &goals.Goal{GoalId: 8, Name: "Reserva", Status: goals.StatusDone, TargetAmount: 100000},
				Progress: goals.Progress{Saved: 100000, Remaining: 0, Percent: 100, Reached: true},
			},
		}},
		InstallmentPlans: fakePlans{[]*installments.Plan{
			{PlanId: 1, Description: "Geladeira", TotalAmount: 359900, Count: 18, GoalId: 7, NextDueYear: 2027, NextDueMonth: 1},
			{PlanId: 2, Description: "Sem meta", TotalAmount: 1000, Count: 2, GoalId: 0, NextDueYear: 2027, NextDueMonth: 1},
		}},
	}

	structured, content, err := MCPQueryFinanceGoalsToolHandler.Handle(newFinanceTestContext(), &MCPCallToolRequest{}, &models.User{Uid: 1}, nil, fakeServices{finance: finance})

	assert.Nil(t, err)
	assert.Len(t, content, 1)
	response := structured.(*MCPQueryFinanceGoalsResponse)
	assert.Len(t, response.Goals, 2)

	trip := response.Goals[0]
	assert.Equal(t, "Viagem", trip.Name)
	assert.Equal(t, "R$ 8.000,00", trip.Target)
	assert.Equal(t, "R$ 1.500,00", trip.Saved)
	assert.Equal(t, "R$ 6.500,00", trip.Remaining)
	assert.Equal(t, 18, trip.Percent)
	assert.Equal(t, "2027-06-30", trip.TargetDate)
	assert.Equal(t, 7, trip.MonthsLeft)
	assert.Equal(t, "R$ 928,58", trip.MonthlyNeeded)
	assert.True(t, trip.OnTrack)
	assert.Equal(t, []*MCPFinanceGoalInstallment{{Description: "Geladeira", Total: "R$ 3.599,00", Count: 18, NextDue: "2027-01"}}, trip.Installments)

	reserve := response.Goals[1]
	assert.True(t, reserve.Reached)
	assert.Equal(t, "R$ 0,00", reserve.Remaining)
	assert.Equal(t, "", reserve.TargetDate)
	assert.Equal(t, "", reserve.MonthlyNeeded)
	assert.Empty(t, reserve.Installments)
}
