package mcp

import (
	"encoding/json/v2"
	"fmt"
	"reflect"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/goals"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// MCPQueryFinanceGoalsResponse represents the savings goals
type MCPQueryFinanceGoalsResponse struct {
	Goals []*MCPFinanceGoal `json:"goals" jsonschema_description:"Savings goals of the user"`
}

// MCPFinanceGoal is one savings goal with its progress
type MCPFinanceGoal struct {
	Name          string                       `json:"name" jsonschema_description:"Goal name"`
	Status        string                       `json:"status" jsonschema:"enum=active,enum=done,enum=archived" jsonschema_description:"Goal status"`
	Target        string                       `json:"target" jsonschema_description:"Target amount"`
	Saved         string                       `json:"saved" jsonschema_description:"Amount saved so far"`
	Remaining     string                       `json:"remaining" jsonschema_description:"Amount still missing"`
	Percent       int                          `json:"percent" jsonschema_description:"Percent of the target saved, 0-100"`
	Reached       bool                         `json:"reached" jsonschema_description:"True when saved is at least the target"`
	TargetDate    string                       `json:"targetDate,omitempty" jsonschema_description:"Target date (YYYY-MM-DD), when the goal has one"`
	MonthsLeft    int                          `json:"monthsLeft,omitempty" jsonschema_description:"Months from the current month through the target month"`
	MonthlyNeeded string                       `json:"monthlyNeeded,omitempty" jsonschema_description:"Amount to save per month to reach the target on time"`
	Overdue       bool                         `json:"overdue,omitempty" jsonschema_description:"True when the target date passed and the goal is not reached"`
	OnTrack       bool                         `json:"onTrack,omitempty" jsonschema_description:"True when saved is at least what a straight line to the target expects"`
	Installments  []*MCPFinanceGoalInstallment `json:"installments,omitempty" jsonschema_description:"Installment purchases linked to this goal"`
}

// MCPFinanceGoalInstallment is an installment plan linked to a goal
type MCPFinanceGoalInstallment struct {
	Description string `json:"description" jsonschema_description:"Installment purchase description"`
	Total       string `json:"total" jsonschema_description:"Total amount of the purchase"`
	Count       int    `json:"count" jsonschema_description:"Number of installments"`
	NextDue     string `json:"nextDue" jsonschema_description:"Month of the next installment (YYYY-MM)"`
}

type mcpQueryFinanceGoalsToolHandler struct{}

var MCPQueryFinanceGoalsToolHandler = &mcpQueryFinanceGoalsToolHandler{}

// ToolType returns the MCP tool type
func (h *mcpQueryFinanceGoalsToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_QUERY_FINANCE_GOALS
}

// Name returns the name of the MCP tool
func (h *mcpQueryFinanceGoalsToolHandler) Name() string {
	return "query_finance_goals"
}

// Description returns the description of the MCP tool
func (h *mcpQueryFinanceGoalsToolHandler) Description() string {
	return "Query the savings goals of the current user: target, saved, remaining, percent, target date, monthly amount needed, whether on track, and the installment purchases linked to each goal. Amounts are formatted strings such as \"R$ 1.234,56\"."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpQueryFinanceGoalsToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_READ_ONLY
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpQueryFinanceGoalsToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpQueryFinanceGoalsToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpQueryFinanceGoalsToolHandler) InputType() reflect.Type {
	return nil
}

// OutputType returns the output type for the MCP tool response
func (h *mcpQueryFinanceGoalsToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPQueryFinanceGoalsResponse{})
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpQueryFinanceGoalsToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	uid := user.Uid
	loc := financeLocation(c)
	finance := services.GetFinanceServices()
	list, err := finance.Goals.ListGoals(c, uid, financeNow().In(loc))

	if err != nil {
		log.Errorf(c, "[query_finance_goals_tool_handler.Handle] failed to list goals for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	plans, err := finance.InstallmentPlans.ListActivePlans(c, uid)

	if err != nil {
		log.Errorf(c, "[query_finance_goals_tool_handler.Handle] failed to list installment plans for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	response := h.createResponse(list, plans, loc)
	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{NewMCPTextContent(string(content))}, nil
}

func (h *mcpQueryFinanceGoalsToolHandler) createResponse(list []goals.GoalWithProgress, plans []*installments.Plan, loc *time.Location) *MCPQueryFinanceGoalsResponse {
	plansByGoal := make(map[int64][]*installments.Plan)

	for _, plan := range plans {
		if plan.GoalId > 0 {
			plansByGoal[plan.GoalId] = append(plansByGoal[plan.GoalId], plan)
		}
	}

	response := &MCPQueryFinanceGoalsResponse{Goals: make([]*MCPFinanceGoal, 0, len(list))}

	for _, item := range list {
		goal := &MCPFinanceGoal{
			Name:      item.Name,
			Status:    item.Status,
			Target:    formatMoney(item.TargetAmount, ""),
			Saved:     formatMoney(item.Progress.Saved, ""),
			Remaining: formatMoney(item.Progress.Remaining, ""),
			Percent:   item.Progress.Percent,
			Reached:   item.Progress.Reached,
		}

		if item.Progress.HasTargetDate {
			goal.TargetDate = formatDate(item.TargetUnixTime, loc)
			goal.MonthsLeft = item.Progress.MonthsLeft
			goal.MonthlyNeeded = formatMoney(item.Progress.MonthlyNeeded, "")
			goal.Overdue = item.Progress.Overdue
			goal.OnTrack = item.Progress.OnTrack
		}

		for _, plan := range plansByGoal[item.GoalId] {
			goal.Installments = append(goal.Installments, &MCPFinanceGoalInstallment{
				Description: plan.Description,
				Total:       formatMoney(plan.TotalAmount, ""),
				Count:       plan.Count,
				NextDue:     fmt.Sprintf("%04d-%02d", plan.NextDueYear, plan.NextDueMonth),
			})
		}

		response.Goals = append(response.Goals, goal)
	}

	return response
}
