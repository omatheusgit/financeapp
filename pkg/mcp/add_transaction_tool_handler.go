package mcp

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const transactionTypeIncome = "income"
const transactionTypeExpense = "expense"
const transactionTypeTransfer = "transfer"
const transactionTypeModifyBalance = "balance_modification"

const maximumCommentLength = 255
const maximumDuplicatesShown = 10

// MCPAddTransactionRequest represents all parameters of the add transaction request
type MCPAddTransactionRequest struct {
	Type                   string   `json:"type" jsonschema:"enum=income,enum=expense,enum=transfer" jsonschema_description:"Transaction type (income, expense, transfer)"`
	Time                   string   `json:"time" jsonschema:"format=date-time" jsonschema_description:"Transaction time in RFC 3339 format with the user's UTC offset (e.g. 2023-01-01T12:00:00-03:00)"`
	SecondaryCategoryName  string   `json:"category_name" jsonschema_description:"Secondary category name for the transaction"`
	AccountName            string   `json:"account_name" jsonschema_description:"Account name for the transaction"`
	Amount                 string   `json:"amount" jsonschema_description:"Transaction amount with a dot as decimal separator and no thousands separator (e.g. for an expense transaction, 1234.56 represents an expense of 1234.56)"`
	DestinationAccountName string   `json:"destination_account_name,omitempty" jsonschema_description:"Destination account name for transfer transactions (optional)"`
	DestinationAmount      string   `json:"destination_amount,omitempty" jsonschema_description:"Destination amount for transfer transactions, dot as decimal separator (required for transfers)"`
	Tags                   []string `json:"tags,omitempty" jsonschema_description:"List of tags associated with the transaction (optional, maximum 10 tags allowed)"`
	Comment                string   `json:"comment,omitempty" jsonschema_description:"Transaction description"`
}

// MCPAddTransactionResponse represents the preview returned by add transaction; nothing is saved yet
type MCPAddTransactionResponse struct {
	Saved                     bool                       `json:"saved" jsonschema_description:"Always false: this is only a preview, call confirm_transaction to save it"`
	ConfirmationId            string                     `json:"confirmation_id" jsonschema_description:"Pass it to confirm_transaction after the user approves"`
	ExpiresAt                 string                     `json:"expires_at" jsonschema_description:"When the confirmation_id expires (RFC 3339)"`
	Type                      string                     `json:"type" jsonschema_description:"Transaction type"`
	Time                      string                     `json:"time" jsonschema_description:"Transaction date and time (RFC 3339)"`
	Amount                    string                     `json:"amount" jsonschema_description:"Amount"`
	AccountName               string                     `json:"account_name" jsonschema_description:"Account name"`
	DestinationAccountName    string                     `json:"destination_account_name,omitempty" jsonschema_description:"Destination account name (only for transfers)"`
	DestinationAmount         string                     `json:"destination_amount,omitempty" jsonschema_description:"Destination amount (only for transfers)"`
	CategoryName              string                     `json:"category_name" jsonschema_description:"Category name"`
	Comment                   string                     `json:"comment,omitempty" jsonschema_description:"Transaction description"`
	Tags                      []string                   `json:"tags,omitempty" jsonschema_description:"Tags that will be applied"`
	IgnoredTags               []string                   `json:"ignored_tags,omitempty" jsonschema_description:"Requested tags that do not exist and will not be applied"`
	AccountBalance            string                     `json:"account_balance_after,omitempty" jsonschema_description:"Account balance (or outstanding balance for debt accounts) if saved"`
	DestinationAccountBalance string                     `json:"destination_account_balance_after,omitempty" jsonschema_description:"Destination account balance (or outstanding balance for debt accounts) if saved (only for transfers)"`
	PossibleDuplicates        []*MCPDuplicateTransaction `json:"possible_duplicates,omitempty" jsonschema_description:"Existing transactions with the same account, type, amount and day; warn the user about them"`
}

// MCPDuplicateTransaction is an existing transaction that looks like the previewed one
type MCPDuplicateTransaction struct {
	Time         string `json:"time" jsonschema_description:"Transaction date and time (RFC 3339)"`
	Amount       string `json:"amount" jsonschema_description:"Amount"`
	CategoryName string `json:"category_name,omitempty" jsonschema_description:"Category name"`
	Comment      string `json:"comment,omitempty" jsonschema_description:"Transaction description"`
}

type mcpAddTransactionToolHandler struct{}

var MCPAddTransactionToolHandler = &mcpAddTransactionToolHandler{}

// ToolType returns the MCP tool type
func (h *mcpAddTransactionToolHandler) ToolType() core.MCPToolType {
	return core.MCP_TOOL_TYPE_ADD_TRANSACTION
}

// Name returns the name of the MCP tool
func (h *mcpAddTransactionToolHandler) Name() string {
	return "add_transaction"
}

// Description returns the description of the MCP tool
func (h *mcpAddTransactionToolHandler) Description() string {
	return "Prepare a new transaction in ezBookkeeping. This tool never saves anything: it returns a preview and a confirmation_id. " +
		"Show the preview to the user, in the user's language, and call confirm_transaction only after the user explicitly approves it in a later message. " +
		"If possible_duplicates is not empty, warn the user that the entry may already exist. If ignored_tags is not empty, say those tags will not be applied. " +
		"Installment purchases are not supported: tell the user to register them in the app. " +
		"Amounts use a dot as decimal separator. Time is RFC 3339 with the UTC offset."
}

// DataOperationType returns how the MCP tool operates on business records
func (h *mcpAddTransactionToolHandler) DataOperationType() MCPToolDataOperationType {
	return MCP_TOOL_DATA_OPERATION_READ_ONLY
}

// IsIdempotent returns whether repeated calls with the same arguments have no additional effects
func (h *mcpAddTransactionToolHandler) IsIdempotent() bool {
	return true
}

// DependsOnExternalData returns whether the MCP tool may depend on third-party data
func (h *mcpAddTransactionToolHandler) DependsOnExternalData() bool {
	return false
}

// InputType returns the input type for the MCP tool request
func (h *mcpAddTransactionToolHandler) InputType() reflect.Type {
	return reflect.TypeOf(&MCPAddTransactionRequest{})
}

// OutputType returns the output type for the MCP tool response
func (h *mcpAddTransactionToolHandler) OutputType() reflect.Type {
	return reflect.TypeOf(&MCPAddTransactionResponse{})
}

// Handle processes the MCP call tool request and returns the response
func (h *mcpAddTransactionToolHandler) Handle(c *core.WebContext, callToolReq *MCPCallToolRequest, user *models.User, currentConfig *settings.Config, services MCPAvailableServices) (any, []*MCPTextContent, error) {
	var addTransactionRequest MCPAddTransactionRequest

	if callToolReq.Arguments != nil {
		if err := json.Unmarshal(callToolReq.Arguments, &addTransactionRequest); err != nil {
			return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
		}
	} else {
		return nil, nil, errs.ErrIncompleteOrIncorrectSubmission
	}

	if addTransactionRequest.Type != transactionTypeIncome && addTransactionRequest.Type != transactionTypeExpense && addTransactionRequest.Type != transactionTypeTransfer {
		return nil, nil, errs.ErrTransactionTypeInvalid
	}

	if addTransactionRequest.Type == transactionTypeTransfer {
		if addTransactionRequest.DestinationAccountName == "" || addTransactionRequest.DestinationAmount == "" {
			return nil, nil, errs.ErrIncompleteOrIncorrectSubmission
		}
	}

	if len(addTransactionRequest.Tags) > models.MaximumTagsCountOfTransaction {
		return nil, nil, errs.ErrTransactionHasTooManyTags
	}

	if utf8.RuneCountInString(addTransactionRequest.Comment) > maximumCommentLength {
		return nil, nil, errs.NewIncompleteOrIncorrectSubmissionError(errors.New("comment must have at most 255 characters"))
	}

	uid := user.Uid
	allAccounts, err := services.GetAccountService().GetAllAccountsByUid(c, uid)

	if err != nil {
		log.Warnf(c, "[add_transaction_tool_handler.Handle] get account error, because %s", err.Error())
		return nil, nil, err
	}

	accountsMap := services.GetAccountService().GetVisibleAccountNameMapByList(allAccounts)
	sourceAccount, exists := accountsMap[addTransactionRequest.AccountName]

	if !exists {
		log.Warnf(c, "[add_transaction_tool_handler.Handle] source account \"%s\" not found for user \"uid:%d\"", addTransactionRequest.AccountName, uid)
		return nil, nil, errs.ErrSourceAccountNotFound
	}

	var destinationAccount *models.Account
	destinationAccountId := int64(0)

	if addTransactionRequest.Type == transactionTypeTransfer {
		destinationAccount, exists = accountsMap[addTransactionRequest.DestinationAccountName]

		if !exists {
			log.Warnf(c, "[add_transaction_tool_handler.Handle] destination account \"%s\" not found for user \"uid:%d\"", addTransactionRequest.DestinationAccountName, uid)
			return nil, nil, errs.ErrDestinationAccountNotFound
		}

		destinationAccountId = destinationAccount.AccountId
	}

	allCategories, err := services.GetTransactionCategoryService().GetAllCategoriesByUid(c, uid, 0, -1)

	if err != nil {
		log.Warnf(c, "[add_transaction_tool_handler.Handle] get transaction category error, because %s", err.Error())
		return nil, nil, err
	}

	var transactionCategory *models.TransactionCategory = nil

	for i := 0; i < len(allCategories); i++ {
		category := allCategories[i]

		if category.Hidden || category.ParentCategoryId == models.LevelOneTransactionCategoryParentId {
			continue
		}

		if category.Name == addTransactionRequest.SecondaryCategoryName {
			if category.Type == models.CATEGORY_TYPE_INCOME && addTransactionRequest.Type == transactionTypeIncome {
				transactionCategory = category
				break
			} else if category.Type == models.CATEGORY_TYPE_EXPENSE && addTransactionRequest.Type == transactionTypeExpense {
				transactionCategory = category
				break
			} else if category.Type == models.CATEGORY_TYPE_TRANSFER && addTransactionRequest.Type == transactionTypeTransfer {
				transactionCategory = category
				break
			}
		}
	}

	if transactionCategory == nil {
		log.Warnf(c, "[add_transaction_tool_handler.Handle] secondary category \"%s\" not found for user \"uid:%d\"", addTransactionRequest.SecondaryCategoryName, uid)
		return nil, nil, errs.ErrTransactionCategoryNotFound
	}

	var tagIds []int64
	var appliedTags, ignoredTags []string

	if len(addTransactionRequest.Tags) > 0 {
		allTags, err := services.GetTransactionTagService().GetAllTagsByUid(c, uid)

		if err != nil {
			log.Warnf(c, "[add_transaction_tool_handler.Handle] get transaction tag ids error, because %s", err.Error())
			return nil, nil, err
		}

		tagMaps := services.GetTransactionTagService().GetVisibleTagNameMapByList(allTags)
		tagIds = make([]int64, 0, len(addTransactionRequest.Tags))

		for _, tagName := range addTransactionRequest.Tags {
			if tag, exists := tagMaps[tagName]; exists {
				if !slices.Contains(tagIds, tag.TagId) {
					tagIds = append(tagIds, tag.TagId)
					appliedTags = append(appliedTags, tag.Name)
				}
			} else {
				ignoredTags = append(ignoredTags, tagName)
				log.Warnf(c, "[add_transaction_tool_handler.Handle] transaction tag \"%s\" not found for user \"uid:%d\"", tagName, uid)
			}
		}
	}

	transaction, err := h.createNewTransactionModel(c, uid, &addTransactionRequest, transactionCategory.CategoryId, sourceAccount.AccountId, destinationAccountId, c.ClientIP())

	if err != nil {
		return nil, nil, err
	}

	transactionTimezone := time.FixedZone("Transaction Timezone", int(transaction.TimezoneUtcOffset)*60)

	if !user.CanEditTransactionByTransactionTime(transaction.TransactionTime, transactionTimezone, sourceAccount, destinationAccount) {
		return nil, nil, errs.ErrCannotCreateTransactionWithThisTransactionTime
	}

	// Saving rejects these; fail now instead of previewing something that cannot be confirmed.
	if destinationAccount != nil {
		if destinationAccount.AccountId == sourceAccount.AccountId {
			return nil, nil, errs.ErrTransactionSourceAndDestinationIdCannotBeEqual
		}

		if destinationAccount.Currency == sourceAccount.Currency && transaction.RelatedAccountAmount != transaction.Amount {
			return nil, nil, errs.ErrTransactionSourceAndDestinationAmountNotEqual
		}
	}

	duplicates, err := h.findPossibleDuplicates(c, uid, transaction, sourceAccount.Currency, allCategories, services)

	if err != nil {
		return nil, nil, err
	}

	response := &MCPAddTransactionResponse{
		Type:               addTransactionRequest.Type,
		Time:               utils.FormatUnixTimeToLongDateTimeWithTimezoneRFC3339Format(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime), transactionTimezone),
		Amount:             formatMoney(transaction.Amount, sourceAccount.Currency),
		AccountName:        sourceAccount.Name,
		CategoryName:       transactionCategory.Name,
		Comment:            transaction.Comment,
		Tags:               appliedTags,
		IgnoredTags:        ignoredTags,
		PossibleDuplicates: duplicates,
	}

	sourceDelta := transaction.Amount

	if transaction.Type != models.TRANSACTION_DB_TYPE_INCOME {
		sourceDelta = -transaction.Amount
	}

	sourceAccount.Balance, err = h.getAccountBalanceAfterUpdate(sourceAccount.Balance, sourceDelta)

	if err != nil {
		return nil, nil, err
	}

	response.AccountBalance = accountBalanceText(sourceAccount)

	if destinationAccount != nil {
		destinationAccount.Balance, err = h.getAccountBalanceAfterUpdate(destinationAccount.Balance, transaction.RelatedAccountAmount)

		if err != nil {
			return nil, nil, err
		}

		response.DestinationAccountName = destinationAccount.Name
		response.DestinationAmount = formatMoney(transaction.RelatedAccountAmount, destinationAccount.Currency)
		response.DestinationAccountBalance = accountBalanceText(destinationAccount)
	}

	confirmationId, expiresAt, err := transactionDrafts.put(uid, transaction, tagIds)

	if err != nil {
		return nil, nil, err
	}

	response.ConfirmationId = confirmationId
	response.ExpiresAt = utils.FormatUnixTimeToLongDateTimeWithTimezoneRFC3339Format(expiresAt.Unix(), transactionTimezone)

	content, err := json.Marshal(response)

	if err != nil {
		return nil, nil, err
	}

	return response, []*MCPTextContent{
		NewMCPTextContent(string(content)),
	}, nil
}

// findPossibleDuplicates returns the saved transactions of the same account, type and amount on
// the same calendar day of the new transaction's time zone.
func (h *mcpAddTransactionToolHandler) findPossibleDuplicates(c *core.WebContext, uid int64, transaction *models.Transaction, currency string, categories []*models.TransactionCategory, services MCPAvailableServices) ([]*MCPDuplicateTransaction, error) {
	timezone := time.FixedZone("Transaction Timezone", int(transaction.TimezoneUtcOffset)*60)
	year, month, day := time.Unix(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime), 0).In(timezone).Date()
	dayStart := time.Date(year, month, day, 0, 0, 0, 0, timezone)

	transactionType, err := transaction.Type.ToTransactionType()

	if err != nil {
		return nil, err
	}

	existing, err := services.GetTransactionService().GetTransactionsByMaxTime(c, uid,
		utils.GetMaxTransactionTimeFromUnixTime(dayStart.AddDate(0, 0, 1).Unix()-1), utils.GetMinTransactionTimeFromUnixTime(dayStart.Unix()),
		transactionType, nil, []int64{transaction.AccountId}, nil, false, "eq:"+utils.Int64ToString(transaction.Amount), "", core.MATCH_MODE_DEFAULT, false,
		1, maximumDuplicatesShown, false, false)

	if err != nil {
		log.Warnf(c, "[add_transaction_tool_handler.findPossibleDuplicates] failed to get transactions for user \"uid:%d\", because %s", uid, err.Error())
		return nil, err
	}

	categoryNames := make(map[int64]string, len(categories))

	for _, category := range categories {
		categoryNames[category.CategoryId] = category.Name
	}

	var duplicates []*MCPDuplicateTransaction

	for _, t := range existing {
		// A transfer query also returns incoming transfers of the account.
		if t.Type != transaction.Type {
			continue
		}

		duplicates = append(duplicates, &MCPDuplicateTransaction{
			Time:         utils.FormatUnixTimeToLongDateTimeWithTimezoneRFC3339Format(utils.GetUnixTimeFromTransactionTime(t.TransactionTime), time.FixedZone("Transaction Timezone", int(t.TimezoneUtcOffset)*60)),
			Amount:       formatMoney(t.Amount, currency),
			CategoryName: categoryNames[t.CategoryId],
			Comment:      t.Comment,
		})
	}

	return duplicates, nil
}

func (h *mcpAddTransactionToolHandler) getAccountBalanceAfterUpdate(balance int64, delta int64) (int64, error) {
	newBalance, ok := utils.AddInt64(balance, delta)

	if !ok {
		return 0, errs.ErrAccountBalanceOverflow
	}

	return newBalance, nil
}

func (h *mcpAddTransactionToolHandler) createNewTransactionModel(c *core.WebContext, uid int64, addTransactionRequest *MCPAddTransactionRequest, categoryId int64, sourceAccountId int64, destinationAccountId int64, clientIp string) (*models.Transaction, error) {
	var transactionDbType models.TransactionDbType

	if addTransactionRequest.Type == transactionTypeExpense {
		transactionDbType = models.TRANSACTION_DB_TYPE_EXPENSE
	} else if addTransactionRequest.Type == transactionTypeIncome {
		transactionDbType = models.TRANSACTION_DB_TYPE_INCOME
	} else if addTransactionRequest.Type == transactionTypeTransfer {
		transactionDbType = models.TRANSACTION_DB_TYPE_TRANSFER_OUT
	} else {
		return nil, errs.ErrTransactionTypeInvalid
	}

	transactionTime, err := utils.ParseFromLongDateTimeWithTimezoneRFC3339Format(addTransactionRequest.Time)

	if err != nil {
		log.Warnf(c, "[add_transaction_tool_handler.createNewTransactionModel] parse transaction time \"%s\" error, because %s", addTransactionRequest.Time, err.Error())
		return nil, errs.ErrTransactionTimeInvalid
	}

	amount, err := utils.ParseAmount(addTransactionRequest.Amount)

	if err != nil {
		log.Warnf(c, "[add_transaction_tool_handler.createNewTransactionModel] parse transaction amount \"%s\" error, because %s", addTransactionRequest.Amount, err.Error())
		return nil, errs.ErrAmountInvalid
	}

	if amount < models.MinimumTransactionAmount || amount > models.MaximumTransactionAmount {
		log.Warnf(c, "[add_transaction_tool_handler.createNewTransactionModel] transaction amount \"%s\" is out of range", addTransactionRequest.Amount)
		return nil, errs.ErrAmountInvalid
	}

	transaction := &models.Transaction{
		Uid:               uid,
		Type:              transactionDbType,
		CategoryId:        categoryId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(transactionTime.Unix()),
		TimezoneUtcOffset: utils.GetTimezoneOffsetMinutes(transactionTime.Unix(), transactionTime.Location()),
		AccountId:         sourceAccountId,
		Amount:            amount,
		HideAmount:        false,
		Comment:           addTransactionRequest.Comment,
		CreatedIp:         clientIp,
	}

	if addTransactionRequest.Type == transactionTypeTransfer {
		transaction.RelatedAccountId = destinationAccountId

		destinationAmount, err := utils.ParseAmount(addTransactionRequest.DestinationAmount)

		if err != nil {
			log.Warnf(c, "[add_transaction_tool_handler.createNewTransactionModel] parse transaction destination amount \"%s\" error, because %s", addTransactionRequest.DestinationAmount, err.Error())
			return nil, errs.ErrAmountInvalid
		}

		if destinationAmount < models.MinimumTransactionAmount || destinationAmount > models.MaximumTransactionAmount {
			log.Warnf(c, "[add_transaction_tool_handler.createNewTransactionModel] transaction destination amount \"%s\" is out of range", addTransactionRequest.DestinationAmount)
			return nil, errs.ErrAmountInvalid
		}

		transaction.RelatedAccountAmount = destinationAmount
	}

	return transaction, nil
}
