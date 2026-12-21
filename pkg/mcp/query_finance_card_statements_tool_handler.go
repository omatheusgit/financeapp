package mcp

import (
	"encoding/json/v2"
	"fmt"
	"reflect"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// MCPQueryFinanceCardStatementsResponse represents the credit card statements
type MCPQueryFinanceCardStatementsResponse struct {
	Cards []*MCPFinanceCard `json:"cards" jsonschema_description:"Credit cards of the user"`
}

// MCPFinanceCard is one credit card with its statements
type MCPFinanceCard struct {
	Name       string                 `json:"name" jsonschema_description:"Credit card account name"`
	Currency   string                 `json:"currency" jsonschema_description:"Currency code of the card"`
	Configured bool                   `json:"configured" jsonschema_description:"False when the closing and due days were not set; then there are no statements"`
	ClosingDay int                    `json:"closingDay,omitempty" jsonschema_description:"Day of the month the statement closes"`
	DueDay     int                    `json:"dueDay,omitempty" jsonschema_description:"Day of the month the statement is due"`
	Statements []*MCPFinanceStatement `json:"statements,omitempty" jsonschema_description:"Statement due this month and the one due next month"`
}

// MCPFinanceStatement is one card statement
type MCPFinanceStatement struct {
	DueMonth    string `json:"dueMonth" jsonschema_description:"Month the statement is due (YYYY-MM)"`
	PeriodStart string `json:"periodStart" jsonschema_description:"First day of the statement period (YYYY-MM-DD)"`
	ClosingDate string `json:"closingDate" jsonschema_description:"Closing date (YYYY-MM-DD)"`
	DueDate     string `json:"dueDate" jsonschema_description:"Due date (YYYY-MM-DD)"`
	Amount      string `json:"amount" jsonschema_description:"Statement total"`
	Status      string `json:"status" jsonschema:"enum=open,enum=closed,enum=paid" jsonschema_description:"open: still receiving purchases, closed: waiting payment, paid"`
	Paid        bool   `json:"paid" jsonschema_description:"Whether the statement was marked as paid"`
	PaidAmount  string `json:"paidAmount,omitempty" jsonschema_description:"Amount paid, only when paid"`
	PaidDate    string `json:"paidDate,omitempty" jsonschema_description:"Payment date (YYYY-MM-DD), only when paid"`
	Overdue     bool   `json:"overdue" jsonschema_description:"True when past the due date, unpaid and with a positive total"`
}

type mcpQueryFinanceCardStatementsToolHandler struct{}

var MCPQueryFinanceCardStatementsToolHandler = &mcpQueryFinanceCardStatementsToolHandler{}

// ToolType returns the MCP tool type
func (h *mcpQueryFinanceCardStatementsToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_QUERY_FINANCE_CARD_STATEMENTS
}

// Name returns the name of the MCP tool
func (h *mcpQueryFinanceCardStatementsToolHandler) Name() string {
	return "query_finance_card_statements"
}

// Description returns the description of the MCP tool
func (h *mcpQueryFinanceCardStatementsToolHandler) Description() string {
	return "Query the credit card statements of the current user: for each card, the statement due this month and the one due next month with closing date, due date, total and whether it is paid. Amounts are formatted strings such as \"R$ 1.234,56\"."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpQueryFinanceCardStatementsToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_READ_ONLY
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpQueryFinanceCardStatementsToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpQueryFinanceCardStatementsToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpQueryFinanceCardStatementsToolHandler) InputType() reflect.Type {
	return nil
}

// OutputType returns the output type for the MCP tool response
func (h *mcpQueryFinanceCardStatementsToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPQueryFinanceCardStatementsResponse{})
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpQueryFinanceCardStatementsToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	uid := user.Uid
	loc := financeLocation(c)
	now := financeNow()
	local := now.In(loc)
	// First day of the current month, so adding a month never overflows (Jan 31 + 1 month).
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	next := first.AddDate(0, 1, 0)
	cardService := services.GetFinanceServices().Cards

	current, err := cardService.ListCards(c, uid, first.Year(), int(first.Month()), now, loc)

	if err != nil {
		log.Errorf(c, "[query_finance_card_statements_tool_handler.Handle] failed to list cards for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	following, err := cardService.ListCards(c, uid, next.Year(), int(next.Month()), now, loc)

	if err != nil {
		log.Errorf(c, "[query_finance_card_statements_tool_handler.Handle] failed to list next month cards for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, err
	}

	response := h.createResponse(current, following, loc)
	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{NewMCPTextContent(string(content))}, nil
}

func (h *mcpQueryFinanceCardStatementsToolHandler) createResponse(current []*cards.CardView, following []*cards.CardView, loc *time.Location) *MCPQueryFinanceCardStatementsResponse {
	nextByAccount := make(map[int64]*cards.CardView, len(following))

	for _, card := range following {
		nextByAccount[card.AccountId] = card
	}

	response := &MCPQueryFinanceCardStatementsResponse{Cards: make([]*MCPFinanceCard, 0, len(current))}

	for _, card := range current {
		item := &MCPFinanceCard{
			Name:       card.Name,
			Currency:   card.Currency,
			Configured: card.Configured,
			ClosingDay: card.ClosingDay,
			DueDay:     card.DueDay,
		}

		if card.Configured {
			item.Statements = make([]*MCPFinanceStatement, 0, 2)

			if card.Statement != nil {
				item.Statements = append(item.Statements, h.createStatement(card.Statement, card.Currency, loc))
			}

			if n := nextByAccount[card.AccountId]; n != nil && n.Statement != nil {
				item.Statements = append(item.Statements, h.createStatement(n.Statement, card.Currency, loc))
			}
		}

		response.Cards = append(response.Cards, item)
	}

	return response
}

func (h *mcpQueryFinanceCardStatementsToolHandler) createStatement(s *cards.StatementView, currency string, loc *time.Location) *MCPFinanceStatement {
	statement := &MCPFinanceStatement{
		DueMonth:    fmt.Sprintf("%04d-%02d", s.Year, s.Month),
		PeriodStart: formatDate(s.PeriodStartUnixTime, loc),
		ClosingDate: formatDate(s.ClosingUnixTime, loc),
		DueDate:     formatDate(s.DueUnixTime, loc),
		Amount:      formatMoney(s.Amount, currency),
		Status:      s.Status,
		Paid:        s.Status == cards.StatusPaid,
		Overdue:     s.Overdue,
	}

	if statement.Paid {
		statement.PaidAmount = formatMoney(s.PaidAmount, currency)
		statement.PaidDate = formatDate(s.PaidUnixTime, loc)
	}

	return statement
}
