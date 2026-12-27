package mcp

import (
	"encoding/json/v2"
	"reflect"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/forecast"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// MCPQueryFinanceSafeToSpendResponse represents the safe-to-spend numbers of the current month
type MCPQueryFinanceSafeToSpendResponse struct {
	Currency           string   `json:"currency" jsonschema_description:"Currency code the amounts are in (e.g. BRL)"`
	Available          string   `json:"available" jsonschema_description:"Money to spend: cash, checking and digital wallet accounts, savings boxes left out"`
	CardDebt           string   `json:"cardDebt" jsonschema_description:"Everything the credit cards owe now"`
	UnpaidBills        string   `json:"unpaidBills" jsonschema_description:"Recurring bills unpaid, overdue or due until the end of the month"`
	UnpaidInstallments string   `json:"unpaidInstallments" jsonschema_description:"Installments overdue or still to be charged this month"`
	Incoming           string   `json:"incoming" jsonschema_description:"Scheduled income (salary) still to arrive this month"`
	ToSave             string   `json:"toSave" jsonschema_description:"Money still to be saved this month, kept aside"`
	ReservedForGoals   string   `json:"reservedForGoals" jsonschema_description:"Money noted for savings goals in the accounts to spend, already subtracted"`
	SafeToSpend        string   `json:"safeToSpend" jsonschema_description:"Amount that can be spent until the end of the month"`
	DaysLeft           int      `json:"daysLeft" jsonschema_description:"Days left in the month, including today"`
	PerDay             string   `json:"perDay" jsonschema_description:"Safe amount to spend per day"`
	SkippedCurrencies  []string `json:"skippedCurrencies,omitempty" jsonschema_description:"Currencies left out of the sums because they differ from the default currency"`
}

type mcpQueryFinanceSafeToSpendToolHandler struct{}

var MCPQueryFinanceSafeToSpendToolHandler = &mcpQueryFinanceSafeToSpendToolHandler{}

// ToolType returns the MCP tool type
func (h *mcpQueryFinanceSafeToSpendToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_QUERY_FINANCE_SAFE_TO_SPEND
}

// Name returns the name of the MCP tool
func (h *mcpQueryFinanceSafeToSpendToolHandler) Name() string {
	return "query_finance_safe_to_spend"
}

// Description returns the description of the MCP tool
func (h *mcpQueryFinanceSafeToSpendToolHandler) Description() string {
	return "Query how much the current user can still spend this month (safe to spend): money to spend (cash, checking, wallets) plus the scheduled income still to arrive this month, minus everything the cards owe, the bills and installments overdue or due this month and what is still to be saved, plus the per-day amount. Amounts are formatted strings such as \"R$ 1.234,56\"."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpQueryFinanceSafeToSpendToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_READ_ONLY
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpQueryFinanceSafeToSpendToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpQueryFinanceSafeToSpendToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpQueryFinanceSafeToSpendToolHandler) InputType() reflect.Type {
	return nil
}

// OutputType returns the output type for the MCP tool response
func (h *mcpQueryFinanceSafeToSpendToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPQueryFinanceSafeToSpendResponse{})
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpQueryFinanceSafeToSpendToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	uid := user.Uid
	result, err := services.GetFinanceServices().Forecast.SafeToSpend(c, uid, financeNow(), financeLocation(c))

	if err != nil {
		log.Errorf(c, "[query_finance_safe_to_spend_tool_handler.Handle] failed to compute safe to spend for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	response := h.createResponse(result)
	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{NewMCPTextContent(string(content))}, nil
}

func (h *mcpQueryFinanceSafeToSpendToolHandler) createResponse(r *forecast.SafeToSpend) *MCPQueryFinanceSafeToSpendResponse {
	return &MCPQueryFinanceSafeToSpendResponse{
		Currency:           r.Currency,
		Available:          formatMoney(r.Available, r.Currency),
		CardDebt:           formatMoney(r.CardDebt, r.Currency),
		UnpaidBills:        formatMoney(r.UnpaidBills, r.Currency),
		UnpaidInstallments: formatMoney(r.UnpaidInstallments, r.Currency),
		Incoming:           formatMoney(r.Incoming, r.Currency),
		ToSave:             formatMoney(r.ToSave, r.Currency),
		ReservedForGoals:   formatMoney(r.ReservedForGoals, r.Currency),
		SafeToSpend:        formatMoney(r.SafeToSpend, r.Currency),
		DaysLeft:           r.DaysLeft,
		PerDay:             formatMoney(r.PerDay, r.Currency),
		SkippedCurrencies:  r.SkippedCurrencies,
	}
}
