package mcp

import (
	"encoding/json/v2"
	"net/http"
	"reflect"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// errConfirmationNotFound is defined here to leave upstream pkg/errs alone; the index is far
// from the upstream ones of the same subcategory.
var errConfirmationNotFound = errs.NewNormalError(errs.NormalSubcategoryModelContextProtocol, 100, http.StatusBadRequest,
	"confirmation not found or expired, nothing was saved; call add_transaction again to prepare it")

// MCPConfirmTransactionRequest represents all parameters of the confirm transaction request
type MCPConfirmTransactionRequest struct {
	ConfirmationId string `json:"confirmation_id" jsonschema_description:"The confirmation_id returned by add_transaction"`
}

// MCPConfirmTransactionResponse represents the response structure for confirm transaction
type MCPConfirmTransactionResponse struct {
	Success                   bool   `json:"success" jsonschema_description:"Indicates whether this operation is successful"`
	AlreadySaved              bool   `json:"already_saved,omitzero" jsonschema_description:"True when this confirmation had already been saved, so nothing new was created"`
	AccountBalance            string `json:"account_balance,omitempty" jsonschema_description:"Current account balance (or outstanding balance for debt accounts)"`
	DestinationAccountBalance string `json:"destination_account_balance,omitempty" jsonschema_description:"Current destination account balance (or outstanding balance for debt accounts), only for transfers"`
}

type mcpConfirmTransactionToolHandler struct{}

var MCPConfirmTransactionToolHandler = &mcpConfirmTransactionToolHandler{}

// ToolType returns the MCP tool type. It shares the permission of add_transaction.
func (h *mcpConfirmTransactionToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_ADD_TRANSACTION
}

// Name returns the name of the MCP tool
func (h *mcpConfirmTransactionToolHandler) Name() string {
	return "confirm_transaction"
}

// Description returns the description of the MCP tool
func (h *mcpConfirmTransactionToolHandler) Description() string {
	return "Save the transaction previewed by add_transaction. Call it only after you showed that preview to the user and the user explicitly approved it in a later message. " +
		"Never call it in the same turn as add_transaction, and never on your own initiative. Repeating a call does not create a duplicate."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpConfirmTransactionToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_ADD
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpConfirmTransactionToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpConfirmTransactionToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpConfirmTransactionToolHandler) InputType() reflect.Type {
	return reflect.TypeOf(&MCPConfirmTransactionRequest{})
}

// OutputType returns the output type for the MCP tool response
func (h *mcpConfirmTransactionToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPConfirmTransactionResponse{})
}

// Handle saves a prepared transaction at most once
func (h *mcpConfirmTransactionToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	var request MCPConfirmTransactionRequest

	if callToolReq.Arguments == nil {
		return nil, nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	if err := json.Unmarshal(callToolReq.Arguments, &request); err != nil {
		return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := user.Uid
	id := request.ConfirmationId

	if idempotency.ValidateKey(id) != nil {
		return nil, nil, errConfirmationNotFound
	}

	// The durable key answers replays, also after a restart.
	if response, content, found, err := h.alreadySaved(c, uid, id, services); found || err != nil {
		return response, content, err
	}

	draft, exists := transactionDrafts.get(uid, id)

	if !exists {
		// A concurrent confirmation may have saved and dropped the draft since the lookup above.
		if response, content, found, err := h.alreadySaved(c, uid, id, services); found || err != nil {
			return response, content, err
		}

		return nil, nil, errConfirmationNotFound
	}

	transaction := draft.transaction
	transaction.CreatedIp = c.ClientIP()

	accounts, err := services.GetAccountService().GetAccountsByAccountIds(c, uid, transactionAccountIds(&transaction))

	if err != nil {
		log.Errorf(c, "[confirm_transaction_tool_handler.Handle] failed to get accounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, errs.Or(err, errs.ErrOperationFailed)
	}

	if accounts[transaction.AccountId] == nil {
		return nil, nil, errs.ErrSourceAccountNotFound
	}

	if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT && accounts[transaction.RelatedAccountId] == nil {
		return nil, nil, errs.ErrDestinationAccountNotFound
	}

	timezone := time.FixedZone("Transaction Timezone", int(transaction.TimezoneUtcOffset)*60)

	if !user.CanEditTransactionByTransactionTime(transaction.TransactionTime, timezone, accounts[transaction.AccountId], accounts[transaction.RelatedAccountId]) {
		return nil, nil, errs.ErrCannotCreateTransactionWithThisTransactionTime
	}

	err = services.GetTransactionService().CreateTransactionWithHook(c, &transaction, draft.tagIds, nil, func(sess datastore.DatabaseSession) error {
		return idempotency.Remember(sess, uid, idempotency.ScopeTransaction, id, utils.Int64ToString(transaction.TransactionId))
	})

	if err != nil {
		// A concurrent confirmation that won the race rolls this one back (usually with
		// idempotency.ErrAlreadyStored); answer it like any other repeat.
		if response, content, found, lookupErr := h.alreadySaved(c, uid, id, services); found && lookupErr == nil {
			return response, content, nil
		}

		log.Errorf(c, "[confirm_transaction_tool_handler.Handle] failed to create transaction for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, errs.Or(err, errs.ErrOperationFailed)
	}

	h.recordAudit(c, uid, &transaction, draft.tagIds)
	transactionDrafts.remove(uid, id)
	log.Infof(c, "[confirm_transaction_tool_handler.Handle] user \"uid:%d\" has created a new transaction \"id:%d\" successfully", uid, transaction.TransactionId)

	return h.createResponse(c, uid, &transaction, false, services)
}

// alreadySaved answers a confirmation whose transaction already exists (or existed: the user
// may have deleted it since, and it is still never created again).
func (h *mcpConfirmTransactionToolHandler) alreadySaved(c *core.WebContext, uid int64, id string, services MCPAvailableServices) (any, []*MCPTextContent, bool, error) {
	storedId, found, err := idempotency.Lookup(c, uid, idempotency.ScopeTransaction, id)

	if err != nil {
		log.Errorf(c, "[confirm_transaction_tool_handler.alreadySaved] failed to look up confirmation for user \"uid:%d\", because %s", uid, err.Error())
		return nil, nil, false, errs.ErrOperationFailed
	}

	if !found {
		return nil, nil, false, nil
	}

	transactionDrafts.remove(uid, id)

	var transaction *models.Transaction

	if transactionId, parseErr := utils.StringToInt64(storedId); parseErr == nil {
		// A deleted transaction only means there are no balances to report.
		transaction, _ = services.GetTransactionService().GetTransactionByTransactionId(c, uid, transactionId)
	}

	response, content, err := h.createResponse(c, uid, transaction, true, services)

	return response, content, true, err
}

func (h *mcpConfirmTransactionToolHandler) recordAudit(c *core.WebContext, uid int64, transaction *models.Transaction, tagIds []int64) {
	fields := map[string]any{
		"type":       int(transaction.Type),
		"categoryId": utils.Int64ToString(transaction.CategoryId),
		"accountId":  utils.Int64ToString(transaction.AccountId),
		"amount":     transaction.Amount,
		"time":       utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime),
		"source":     "mcp",
	}

	if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		fields["relatedAccountId"] = utils.Int64ToString(transaction.RelatedAccountId)
		fields["relatedAmount"] = transaction.RelatedAccountAmount
	}

	if len(tagIds) > 0 {
		ids := make([]string, len(tagIds))

		for i, tagId := range tagIds {
			ids[i] = utils.Int64ToString(tagId)
		}

		fields["tagIds"] = ids
	}

	audit.RecordId(c, uid, audit.EntityTransaction, transaction.TransactionId, audit.ActionCreate, fields)
}

// createResponse reports the current balances. The transaction is already saved, so a failed
// balance read only leaves them out.
func (h *mcpConfirmTransactionToolHandler) createResponse(c *core.WebContext, uid int64, transaction *models.Transaction, alreadySaved bool, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	response := &MCPConfirmTransactionResponse{Success: true, AlreadySaved: alreadySaved}

	if transaction != nil {
		accounts, err := services.GetAccountService().GetAccountsByAccountIds(c, uid, transactionAccountIds(transaction))

		if err != nil {
			log.Warnf(c, "[confirm_transaction_tool_handler.createResponse] failed to get latest accounts info, because %s", err.Error())
		}

		if account := accounts[transaction.AccountId]; account != nil {
			response.AccountBalance = accountBalanceText(account)
		}

		if account := accounts[transaction.RelatedAccountId]; account != nil && transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
			response.DestinationAccountBalance = accountBalanceText(account)
		}
	}

	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{NewMCPTextContent(string(content))}, nil
}

func transactionAccountIds(transaction *models.Transaction) []int64 {
	if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		return []int64{transaction.AccountId, transaction.RelatedAccountId}
	}

	return []int64{transaction.AccountId}
}

// accountBalanceText shows a debt account's balance as the amount owed.
func accountBalanceText(account *models.Account) string {
	if account.Category.IsAsset() {
		return formatMoney(account.Balance, account.Currency)
	}

	return formatMoney(-account.Balance, account.Currency)
}
