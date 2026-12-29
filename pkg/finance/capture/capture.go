// Package capture creates a transaction from the text of a bank or wallet notification, so a
// phone shortcut (iOS Shortcuts, Android Tasker) can log a purchase with one request and no
// screen. The new entry has the first usable account and a generic category, and shows up in
// the Review queue for the user to confirm or fix. No table (issue #182).
package capture

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/audit"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/suggest"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Request is the body of add.json.
type Request struct {
	Text      string `json:"text" binding:"required,max=500"`
	AccountId int64  `json:"accountId,string"`
}

// Result is the response of add.json.
type Result struct {
	TransactionId string `json:"transactionId"`
	Amount        int64  `json:"amount"`
	Income        bool   `json:"income"`
	Comment       string `json:"comment"`
	Replayed      bool   `json:"replayed"`
}

var fallbackNames = []string{"outros", "other", "geral", "general", "diversos"}

// PickAccount returns the account id to use: wanted when it is usable, else the first visible
// checking or cash account (then any visible asset account) in currency.
func PickAccount(accounts []*models.Account, wanted int64, currency string) int64 {
	var checking, anyAsset int64

	for _, a := range accounts {
		if a.Deleted || a.Hidden || a.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS || a.Currency != currency {
			continue
		}

		if wanted > 0 && a.AccountId == wanted {
			return a.AccountId
		}

		if checking == 0 && (a.Category == models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT || a.Category == models.ACCOUNT_CATEGORY_CASH) {
			checking = a.AccountId
		}

		if anyAsset == 0 && a.Category.IsAsset() && a.Category != models.ACCOUNT_CATEGORY_MEAL_VOUCHER {
			anyAsset = a.AccountId
		}
	}

	if wanted > 0 {
		return 0
	}

	if checking != 0 {
		return checking
	}

	return anyAsset
}

// PickCategory returns a visible leaf category of the wanted kind, preferring generic names
// such as "Outros". Expense categories must be subcategories.
func PickCategory(categories []*models.TransactionCategory, kind models.TransactionCategoryType) int64 {
	var first int64

	parents := map[int64]bool{}
	for _, c := range categories {
		if c.ParentCategoryId != 0 {
			parents[c.ParentCategoryId] = true
		}
	}

	for _, c := range categories {
		if c.Deleted || c.Hidden || c.Type != kind || parents[c.CategoryId] {
			continue
		}

		if kind == models.CATEGORY_TYPE_EXPENSE && c.ParentCategoryId == 0 {
			continue
		}

		name := strings.ToLower(strings.TrimSpace(c.Name))
		for _, f := range fallbackNames {
			if name == f {
				return c.CategoryId
			}
		}

		if first == 0 {
			first = c.CategoryId
		}
	}

	return first
}

// Key is the idempotency key used when the request has none: the same text in the same minute
// is the same notification fired twice.
func Key(uid int64, text string, now time.Time) string {
	sum := sha256.Sum256([]byte(utils.Int64ToString(uid) + "|" + strings.TrimSpace(text) + "|" + now.UTC().Format("200601021504")))
	return "cap-" + hex.EncodeToString(sum[:])[:40]
}

// Add parses the text and creates the transaction.
func Add(c *core.WebContext, uid int64, req *Request, loc *time.Location, now time.Time, idemKey string) (*Result, error) {
	parsed, ok := Parse(req.Text)
	if !ok {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errors.New("no amount found in text"))
	}

	user, err := services.Users.GetUserById(c, uid)
	if err != nil {
		return nil, errs.ErrUserNotFound
	}

	accounts, err := services.Accounts.GetAllAccountsByUid(c, uid)
	if err != nil {
		return nil, err
	}

	accountId := PickAccount(accounts, req.AccountId, user.DefaultCurrency)
	if accountId == 0 {
		return nil, errs.ErrAccountNotFound
	}

	kind, dbType := models.CATEGORY_TYPE_EXPENSE, models.TRANSACTION_DB_TYPE_EXPENSE
	if parsed.Income {
		kind, dbType = models.CATEGORY_TYPE_INCOME, models.TRANSACTION_DB_TYPE_INCOME
	}

	categories, err := services.TransactionCategories.GetAllCategoriesByUid(c, uid, kind, -1)
	if err != nil {
		return nil, err
	}

	categoryId := PickCategory(categories, kind)
	if categoryId == 0 {
		return nil, errs.ErrTransactionCategoryNotFound
	}

	// A shop already filed by the user keeps its category; a failed lookup keeps the generic one.
	if parsed.Merchant != "" {
		suggestType := models.TRANSACTION_TYPE_EXPENSE
		if parsed.Income {
			suggestType = models.TRANSACTION_TYPE_INCOME
		}

		if id, ok, err := suggest.Category(c, uid, parsed.Merchant, suggestType, now); err != nil {
			log.Warnf(c, "[capture.Add] category suggestion failed: %s", err.Error())
		} else if ok {
			categoryId = id
		}
	}

	comment := parsed.Merchant
	if comment == "" {
		comment = "Captura"
	}

	_, offset := now.In(loc).Zone()

	transaction := &models.Transaction{
		Uid:               uid,
		Type:              dbType,
		CategoryId:        categoryId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(now.Unix()),
		TimezoneUtcOffset: int16(offset / 60),
		AccountId:         accountId,
		Amount:            parsed.Amount,
		Comment:           comment,
		CreatedIp:         c.ClientIP(),
	}

	if idemKey == "" {
		idemKey = Key(uid, req.Text, now)
	}

	return finish(c, uid, transaction, idemKey, parsed)
}

func finish(c *core.WebContext, uid int64, transaction *models.Transaction, idemKey string, parsed Parsed) (*Result, error) {
	if stored, found, err := idempotency.Lookup(c, uid, idempotency.ScopeTransaction, idemKey); err != nil {
		return nil, err
	} else if found {
		return &Result{TransactionId: stored, Amount: parsed.Amount, Income: parsed.Income, Comment: transaction.Comment, Replayed: true}, nil
	}

	err := services.Transactions.CreateTransactionWithHook(c, transaction, nil, nil, func(sess datastore.DatabaseSession) error {
		return idempotency.Remember(sess, uid, idempotency.ScopeTransaction, idemKey, utils.Int64ToString(transaction.TransactionId))
	})
	if errors.Is(err, idempotency.ErrAlreadyStored) {
		if stored, found, lookupErr := idempotency.Lookup(c, uid, idempotency.ScopeTransaction, idemKey); lookupErr == nil && found {
			return &Result{TransactionId: stored, Amount: parsed.Amount, Income: parsed.Income, Comment: transaction.Comment, Replayed: true}, nil
		}
	}

	if err != nil {
		return nil, err
	}

	audit.RecordId(c, uid, audit.EntityTransaction, transaction.TransactionId, audit.ActionCreate, map[string]any{
		"type":       int(transaction.Type),
		"categoryId": utils.Int64ToString(transaction.CategoryId),
		"accountId":  utils.Int64ToString(transaction.AccountId),
		"amount":     transaction.Amount,
		"source":     "capture",
	})

	return &Result{TransactionId: utils.Int64ToString(transaction.TransactionId), Amount: parsed.Amount, Income: parsed.Income, Comment: transaction.Comment}, nil
}

// AddHandler creates a transaction from the text of a notification.
func AddHandler(c *core.WebContext) (any, *errs.Error) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	loc, err := c.GetClientTimezone()
	if err != nil || loc == nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	key := strings.TrimSpace(c.GetHeader(idempotency.Header))
	if key != "" {
		if keyErr := idempotency.ValidateKey(key); keyErr != nil {
			return nil, idempotency.ApiError(keyErr)
		}
	}

	result, err := Add(c, c.GetCurrentUid(), &req, loc, time.Now(), key)
	if err != nil {
		var apiErr *errs.Error
		if errors.As(err, &apiErr) {
			return nil, apiErr
		}

		log.Errorf(c, "[capture.AddHandler] %s", err.Error())

		return nil, errs.ErrOperationFailed
	}

	return result, nil
}
