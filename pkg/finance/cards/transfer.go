package cards

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

// PaymentTransfer is the transfer that pays a card statement: money leaves the source account
// and enters the card account. It is a transfer, never an expense, so spending does not change.
type PaymentTransfer struct {
	Uid               int64
	SourceAccountId   int64
	CardAccountId     int64
	CategoryId        int64
	Amount            int64
	UnixTime          int64
	TimezoneUtcOffset int16
	Comment           string
}

// Transfers creates and deletes payment transfers through the base transaction service.
type Transfers interface {
	// DefaultCategoryId returns the transfer category used for statement payments, or 0 if the
	// user has no visible transfer category.
	DefaultCategoryId(ctx context.Context, uid int64) (int64, error)
	// CreateTransfer creates the transfer and returns its transaction id.
	CreateTransfer(ctx context.Context, t PaymentTransfer) (int64, error)
	// DeleteTransfer deletes a transfer of uid (both sides).
	DeleteTransfer(ctx context.Context, uid, transactionId int64) error
}

// repaymentIcon is the icon of the preset "Credit Card Repayment" transfer category.
const repaymentIcon = 980

var repaymentNames = map[string]bool{"Credit Card Repayment": true, "Fatura do Cartão de Crédito": true}

// PickTransferCategory returns the transfer category for a statement payment: a visible
// sub-category under a visible parent, preferring the preset "Credit Card Repayment" (by icon,
// then by name), otherwise the first one in display order. It returns 0 when there is none.
func PickTransferCategory(categories []*models.TransactionCategory) int64 {
	visibleParents := make(map[int64]bool)
	for _, c := range categories {
		if c.Type == models.CATEGORY_TYPE_TRANSFER && c.ParentCategoryId == models.LevelOneTransactionCategoryParentId && !c.Hidden && !c.Deleted {
			visibleParents[c.CategoryId] = true
		}
	}

	var first, byName, byIcon *models.TransactionCategory
	for _, c := range categories {
		if c.Type != models.CATEGORY_TYPE_TRANSFER || c.Hidden || c.Deleted || !visibleParents[c.ParentCategoryId] {
			continue
		}
		if first == nil {
			first = c
		}
		if byName == nil && repaymentNames[c.Name] {
			byName = c
		}
		if byIcon == nil && c.Icon == repaymentIcon {
			byIcon = c
		}
	}

	for _, c := range []*models.TransactionCategory{byIcon, byName, first} {
		if c != nil {
			return c.CategoryId
		}
	}

	return 0
}

// PaymentComment is the comment of the payment transfer of a statement (UI text, pt-BR).
func PaymentComment(year, month int) string {
	return fmt.Sprintf("Pagamento da fatura %02d/%d", month, year)
}

// checkSourceAccount returns an error unless the account can pay the card: owned by uid, not
// deleted, not hidden, not a parent account, not the card itself and in the card's currency.
func (s *Service) checkSourceAccount(ctx context.Context, uid int64, card *models.Account, sourceAccountId int64) *errs.Error {
	if sourceAccountId <= 0 {
		return errs.NewIncompleteOrIncorrectSubmissionError(errInvalid("source account is required"))
	}
	if sourceAccountId == card.AccountId {
		return errs.ErrTransactionSourceAndDestinationIdCannotBeEqual
	}

	source, err := s.Accounts.GetAccount(ctx, uid, sourceAccountId)
	if err != nil || source == nil || source.Uid != uid || source.Deleted {
		return errs.ErrAccountNotFound
	}
	if source.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		return errs.ErrCannotAddTransactionToParentAccount
	}
	if source.Hidden {
		return errs.ErrCannotAddTransactionToHiddenAccount
	}
	if source.Currency != card.Currency {
		return errs.ErrAccountCurrencyInvalid
	}

	return nil
}

// createPaymentTransfer creates the transfer of a statement already claimed by the caller (a
// conditional update in the database, so only one transfer is ever created for a statement),
// then stores the paid statement with the transfer id. On failure the claim is released and the
// statement goes back to previous.
func (s *Service) createPaymentTransfer(ctx context.Context, uid int64, card *models.Account, req MarkPaidRequest, stored, previous *Statement, loc *time.Location) *errs.Error {
	rollback := func() {
		_ = s.Store.SaveStatement(ctx, previous)
		_ = s.Store.ReleasePaymentTransfer(ctx, uid, stored.StatementId)
	}

	categoryId := req.CategoryId
	if categoryId == 0 {
		id, err := s.Transfers.DefaultCategoryId(ctx, uid)
		if err != nil {
			rollback()
			return errs.ErrOperationFailed
		}
		if id == 0 {
			rollback()
			return errs.ErrTransactionCategoryNotFound
		}
		categoryId = id
	}

	_, offset := time.Unix(req.PaidUnixTime, 0).In(loc).Zone()
	transactionId, err := s.Transfers.CreateTransfer(ctx, PaymentTransfer{
		Uid:               uid,
		SourceAccountId:   req.SourceAccountId,
		CardAccountId:     card.AccountId,
		CategoryId:        categoryId,
		Amount:            req.PaidAmount,
		UnixTime:          req.PaidUnixTime,
		TimezoneUtcOffset: int16(offset / 60),
		Comment:           PaymentComment(req.Year, req.Month),
	})
	if err != nil {
		rollback()
		var e *errs.Error
		if errors.As(err, &e) {
			return e
		}
		return errs.ErrOperationFailed
	}

	stored.PaymentTransactionId = transactionId
	if err := s.Store.SaveStatement(ctx, stored); err != nil {
		_ = s.Transfers.DeleteTransfer(ctx, uid, transactionId)
		rollback()
		return errs.ErrOperationFailed
	}

	return nil
}
