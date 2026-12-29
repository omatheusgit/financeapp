package loans

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/capture"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const maxCommentLength = 255

// ensureTag returns the id of the third-party tag, creating it when missing. A hidden tag is shown
// again, because the base refuses new entries with a hidden tag.
func ensureTag(ctx context.Context, uid int64) (int64, error) {
	c := coreContext(ctx)

	tags, err := services.TransactionTags.GetAllTagsByUid(c, uid)
	if err != nil {
		return 0, err
	}

	if id, found := thirdparty.FindTagId(tags); found {
		for _, t := range tags {
			if t.TagId == id && t.Hidden {
				return id, services.TransactionTags.HideTag(c, uid, []int64{id}, false)
			}
		}

		return id, nil
	}

	order, err := services.TransactionTags.GetMaxDisplayOrder(c, uid, 0)
	if err != nil {
		return 0, err
	}

	tag := &models.TransactionTag{Uid: uid, Name: thirdparty.TagName, DisplayOrder: order + 1}
	if err := services.TransactionTags.CreateTag(c, tag); err != nil {
		return 0, err
	}

	return tag.TagId, nil
}

// tagExisting adds the third-party tag to the entries that do not have it yet.
func tagExisting(ctx context.Context, uid int64, transactionIds []int64) error {
	if len(transactionIds) == 0 {
		return nil
	}

	c := coreContext(ctx)

	tagId, err := ensureTag(ctx, uid)
	if err != nil {
		return err
	}

	transactions, err := services.Transactions.GetTransactionsByTransactionIds(c, uid, transactionIds)
	if err != nil {
		return err
	}

	current, err := services.TransactionTags.GetAllTagIdsOfTransactions(c, uid, transactionIds)
	if err != nil {
		return err
	}

	missing := map[int64][]int64{}
	for _, t := range transactions {
		tagged := false
		for _, id := range current[t.TransactionId] {
			tagged = tagged || id == tagId
		}
		if !tagged {
			missing[t.TransactionId] = []int64{tagId}
		}
	}

	if len(missing) == 0 {
		return nil
	}

	return services.Transactions.BatchAddTagsToTransactions(c, uid, transactions, missing)
}

// account returns an account of the user in the default currency. Cards are refused when noCard is set.
func account(ctx context.Context, uid, accountId int64, noCard bool) (*models.Account, error) {
	c := coreContext(ctx)

	a, err := services.Accounts.GetAccountByAccountId(c, uid, accountId)
	if err != nil || a == nil {
		return nil, errs.ErrAccountNotFound
	}

	currency, err := defaultCurrency(ctx, uid)
	if err != nil {
		return nil, err
	}

	if a.Currency != currency || (noCard && a.Category == models.ACCOUNT_CATEGORY_CREDIT_CARD) {
		return nil, ErrAccountNotAllowed
	}

	return a, nil
}

func defaultCurrency(ctx context.Context, uid int64) (string, error) {
	user, err := services.Users.GetUserById(coreContext(ctx), uid)
	if err != nil {
		return "", err
	}

	return user.DefaultCurrency, nil
}

// entry is one ledger entry a loan books.
type entry struct {
	income     bool
	tagged     bool
	amount     int64
	accountId  int64
	categoryId int64 // 0 picks a general category
	comment    string
}

// buildEntries turns entries into base transactions with their ids still unset.
func buildEntries(ctx context.Context, uid int64, at time.Time, entries []entry) ([]*models.Transaction, map[int][]int64, error) {
	c := coreContext(ctx)

	var categories []*models.TransactionCategory
	var tagId int64
	var err error

	transactions := make([]*models.Transaction, len(entries))
	tagIds := map[int][]int64{}
	_, offset := at.Zone()

	for i, e := range entries {
		dbType, categoryType := models.TRANSACTION_DB_TYPE_EXPENSE, models.CATEGORY_TYPE_EXPENSE
		if e.income {
			dbType, categoryType = models.TRANSACTION_DB_TYPE_INCOME, models.CATEGORY_TYPE_INCOME
		}

		categoryId := e.categoryId
		if categoryId == 0 {
			if categories == nil {
				categories, err = services.TransactionCategories.GetAllCategoriesByUid(c, uid, 0, -1)
				if err != nil {
					return nil, nil, err
				}
			}

			if categoryId = capture.PickCategory(categories, categoryType); categoryId == 0 {
				return nil, nil, ErrCategoryRequired
			}
		}

		comment := []rune(e.comment)
		if len(comment) > maxCommentLength {
			comment = comment[:maxCommentLength]
		}

		transactions[i] = &models.Transaction{
			Uid:               uid,
			Type:              dbType,
			CategoryId:        categoryId,
			AccountId:         e.accountId,
			TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(at.Unix()),
			TimezoneUtcOffset: int16(offset / 60),
			Amount:            e.amount,
			Comment:           string(comment),
			CreatedIp:         c.ClientIP(),
		}

		if e.tagged {
			if tagId == 0 {
				if tagId, err = ensureTag(ctx, uid); err != nil {
					return nil, nil, err
				}
			}
			tagIds[i] = []int64{tagId}
		}
	}

	return transactions, tagIds, nil
}

// partOf builds the tagged entry that takes amount out of an expense: same account, day, category,
// description and tags. removeTagId is the third-party tag when the expense carries it, to be taken
// off what stays with the user.
func partOf(ctx context.Context, original *models.Transaction, amount int64) (part *models.Transaction, tagIds []int64, removeTagId int64, err error) {
	c := coreContext(ctx)

	tagId, err := ensureTag(ctx, original.Uid)
	if err != nil {
		return nil, nil, 0, err
	}

	current, err := services.TransactionTags.GetAllTagIdsOfTransactions(c, original.Uid, []int64{original.TransactionId})
	if err != nil {
		return nil, nil, 0, err
	}

	tags, err := services.TransactionTags.GetAllTagsByUid(c, original.Uid)
	if err != nil {
		return nil, nil, 0, err
	}

	hidden := map[int64]bool{}
	for _, t := range tags {
		hidden[t.TagId] = t.Hidden
	}

	tagIds = []int64{tagId}
	for _, id := range current[original.TransactionId] {
		if id == tagId {
			removeTagId = tagId
		} else if !hidden[id] {
			tagIds = append(tagIds, id)
		}
	}

	part = &models.Transaction{
		Uid:               original.Uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        original.CategoryId,
		AccountId:         original.AccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(utils.GetUnixTimeFromTransactionTime(original.TransactionTime)),
		TimezoneUtcOffset: original.TimezoneUtcOffset,
		Amount:            amount,
		Comment:           original.Comment,
		GeoLongitude:      original.GeoLongitude,
		GeoLatitude:       original.GeoLatitude,
		CreatedIp:         c.ClientIP(),
	}

	return part, tagIds, removeTagId, nil
}

// reduction is an expense that lost a part to a new tagged entry, for the audit trail.
type reduction struct {
	TransactionId int64
	Before, After int64
}

// splitPosted takes amount out of an expense already in the ledger, atomically.
func splitPosted(ctx context.Context, loan *Loan, original *models.Transaction, amount int64) (*models.Transaction, error) {
	part, tagIds, removeTagId, err := partOf(ctx, original, amount)
	if err != nil {
		return nil, err
	}

	err = services.Transactions.BatchCreateTransactionsWithHook(coreContext(ctx), loan.Uid, []*models.Transaction{part},
		map[int][]int64{0: tagIds}, nil, func(sess datastore.DatabaseSession) error {
			return recordSplit(sess, loan, original, part, removeTagId)
		})

	return part, err
}

// recordSplit lowers the original by the part and remembers the pair.
func recordSplit(sess datastore.DatabaseSession, loan *Loan, original, part *models.Transaction, removeTagId int64) error {
	if err := services.Transactions.ReduceExpenseInSession(sess, loan.Uid, original.TransactionId, original.Amount, part.Amount, removeTagId); err != nil {
		return err
	}

	_, err := sess.Insert(&Split{PartTransactionId: part.TransactionId, Uid: loan.Uid, TransactionId: original.TransactionId,
		LoanId: loan.LoanId, CreatedUnixTime: time.Now().Unix()})

	return err
}

// beforeCommit lets tests run a competing request between the checks of one and its commit.
var beforeCommit func()

// commit saves the ledger entries, the module's rows and the idempotency key in one database
// transaction. write runs after the entries have their ids.
func commit(ctx context.Context, uid int64, scope, key string, loanId int64, transactions []*models.Transaction,
	tagIds map[int][]int64, write func(sess datastore.DatabaseSession) error) (storedLoanId int64, replayed bool, err error) {
	c := coreContext(ctx)
	resourceId := strconv.FormatInt(loanId, 10)

	if beforeCommit != nil {
		beforeCommit()
	}

	if len(transactions) == 0 {
		stored, replayed, err := idempotency.Run(c, uid, scope, key, func(sess datastore.DatabaseSession) (string, error) {
			return resourceId, write(sess)
		})
		if err != nil {
			return 0, false, err
		}

		storedLoanId, err = strconv.ParseInt(stored, 10, 64)
		return storedLoanId, replayed, err
	}

	err = services.Transactions.BatchCreateTransactionsWithHook(c, uid, transactions, tagIds, nil, func(sess datastore.DatabaseSession) error {
		if err := write(sess); err != nil {
			return err
		}

		if key == "" {
			return nil
		}

		return idempotency.Remember(sess, uid, scope, key, resourceId)
	})
	if errors.Is(err, idempotency.ErrAlreadyStored) {
		if stored, found, lookupErr := lookupKey(c, uid, scope, key); lookupErr == nil && found {
			return stored, true, nil
		}
	}

	return loanId, false, err
}

// lookupKey returns the loan a key already created something for.
func lookupKey(c core.Context, uid int64, scope, key string) (int64, bool, error) {
	if key == "" {
		return 0, false, nil
	}

	if err := idempotency.ValidateKey(key); err != nil {
		return 0, false, idempotency.ApiError(err)
	}

	stored, found, err := idempotency.Lookup(c, uid, scope, key)
	if err != nil || !found {
		return 0, false, err
	}

	loanId, err := strconv.ParseInt(stored, 10, 64)

	return loanId, err == nil, err
}
