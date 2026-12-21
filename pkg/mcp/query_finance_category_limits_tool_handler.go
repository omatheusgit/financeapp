package mcp

import (
	"encoding/json/v2"
	"reflect"
	"strconv"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/limits"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// MCPQueryFinanceCategoryLimitsRequest represents the request structure for querying category limits
type MCPQueryFinanceCategoryLimitsRequest struct {
	Year  int `json:"year,omitempty" jsonschema_description:"Year of the month to query (optional, defaults to the current year)"`
	Month int `json:"month,omitempty" jsonschema:"minimum=1,maximum=12" jsonschema_description:"Month to query, 1-12 (optional, defaults to the current month)"`
}

// MCPQueryFinanceCategoryLimitsResponse represents the monthly category limits status
type MCPQueryFinanceCategoryLimitsResponse struct {
	Year                  int                        `json:"year" jsonschema_description:"Year of the status"`
	Month                 int                        `json:"month" jsonschema_description:"Month of the status, 1-12"`
	Limits                []*MCPFinanceCategoryLimit `json:"limits" jsonschema_description:"Limits in force in the month"`
	OtherCurrencyExcluded bool                       `json:"otherCurrencyExcluded" jsonschema_description:"True when expenses in accounts of another currency were left out of the spent amounts"`
}

// MCPFinanceCategoryLimit is the status of one category limit
type MCPFinanceCategoryLimit struct {
	CategoryName string  `json:"categoryName" jsonschema_description:"Expense category name"`
	Limit        string  `json:"limit" jsonschema_description:"Monthly limit"`
	Spent        string  `json:"spent" jsonschema_description:"Amount spent in the month"`
	Remaining    string  `json:"remaining" jsonschema_description:"Amount left (negative when over the limit)"`
	Percent      float64 `json:"percent" jsonschema_description:"Percent of the limit already spent"`
	Level        string  `json:"level" jsonschema:"enum=ok,enum=warning,enum=over" jsonschema_description:"ok under 80%, warning from 80% to 100%, over above 100%"`
}

type mcpQueryFinanceCategoryLimitsToolHandler struct{}

var MCPQueryFinanceCategoryLimitsToolHandler = &mcpQueryFinanceCategoryLimitsToolHandler{}

// ToolType returns the MCP tool type
func (h *mcpQueryFinanceCategoryLimitsToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_QUERY_FINANCE_CATEGORY_LIMITS
}

// Name returns the name of the MCP tool
func (h *mcpQueryFinanceCategoryLimitsToolHandler) Name() string {
	return "query_finance_category_limits"
}

// Description returns the description of the MCP tool
func (h *mcpQueryFinanceCategoryLimitsToolHandler) Description() string {
	return "Query the monthly spending limits of expense categories for the current user: limit, spent, remaining and level. Optional year and month, default is the current month. Amounts are formatted strings such as \"R$ 1.234,56\"."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpQueryFinanceCategoryLimitsToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_READ_ONLY
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpQueryFinanceCategoryLimitsToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpQueryFinanceCategoryLimitsToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpQueryFinanceCategoryLimitsToolHandler) InputType() reflect.Type {
	return reflect.TypeOf(&MCPQueryFinanceCategoryLimitsRequest{})
}

// OutputType returns the output type for the MCP tool response
func (h *mcpQueryFinanceCategoryLimitsToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPQueryFinanceCategoryLimitsResponse{})
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpQueryFinanceCategoryLimitsToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	var request MCPQueryFinanceCategoryLimitsRequest

	if callToolReq.Arguments != nil {
		if err := json.Unmarshal(callToolReq.Arguments, &request); err != nil {
			return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
		}
	}

	loc := financeLocation(c)
	now := financeNow().In(loc)
	year, month := request.Year, request.Month

	if year == 0 && month == 0 {
		year, month = now.Year(), int(now.Month())
	} else if year == 0 {
		year = now.Year()
	} else if month == 0 {
		month = int(now.Month())
	}

	uid := user.Uid
	finance := services.GetFinanceServices()
	status, err := finance.Limits.Status(c, uid, year, month, loc)

	if err != nil {
		log.Errorf(c, "[query_finance_category_limits_tool_handler.Handle] failed to get limits status for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	names, err := finance.Categories.CategoryNames(c, uid)

	if err != nil {
		log.Errorf(c, "[query_finance_category_limits_tool_handler.Handle] failed to get categories for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	// Limits are in the user's default currency; the status does not carry it, so the amounts
	// use the default (BRL) format.
	response := h.createResponse(status, names)
	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{NewMCPTextContent(string(content))}, nil
}

func (h *mcpQueryFinanceCategoryLimitsToolHandler) createResponse(status *limits.MonthStatus, names map[int64]string) *MCPQueryFinanceCategoryLimitsResponse {
	response := &MCPQueryFinanceCategoryLimitsResponse{
		Year:                  status.Year,
		Month:                 status.Month,
		Limits:                make([]*MCPFinanceCategoryLimit, 0, len(status.Items)),
		OtherCurrencyExcluded: status.OtherCurrencyExcluded,
	}

	for _, item := range status.Items {
		name, exists := names[item.CategoryId]

		if !exists {
			name = "#" + strconv.FormatInt(item.CategoryId, 10)
		}

		response.Limits = append(response.Limits, &MCPFinanceCategoryLimit{
			CategoryName: name,
			Limit:        formatMoney(item.Limit, ""),
			Spent:        formatMoney(item.Spent, ""),
			Remaining:    formatMoney(item.Remaining, ""),
			Percent:      item.Percent,
			Level:        string(item.Level),
		})
	}

	return response
}
