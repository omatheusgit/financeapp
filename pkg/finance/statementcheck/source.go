package statementcheck

import (
	"context"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Source gives the statement period and the ledger entries of a card. It is read-only.
type Source interface {
	// Period returns the purchase window of the statement due in year/month.
	Period(ctx context.Context, uid, accountId int64, year, month int, loc *time.Location) (cards.Period, *errs.Error)
	// Entries returns the expenses and refunds of the account in the window.
	Entries(ctx context.Context, uid, accountId int64, p cards.Period, loc *time.Location) ([]Entry, error)
}

// CardsSource reads through the cards module.
type CardsSource struct {
	Cards *cards.Service
}

// Period implements Source.
func (s CardsSource) Period(ctx context.Context, uid, accountId int64, year, month int, loc *time.Location) (cards.Period, *errs.Error) {
	account, err := s.Cards.Accounts.GetAccount(ctx, uid, accountId)
	if err != nil {
		account = nil
	}
	if e := cards.CheckCardAccount(account, uid); e != nil {
		return cards.Period{}, e
	}

	settings, err := s.Cards.Store.GetSettings(ctx, uid, accountId)
	if err != nil {
		return cards.Period{}, errs.ErrOperationFailed
	}
	if settings == nil {
		return cards.Period{}, ErrCardNotConfigure
	}

	return cards.StatementPeriod(settings.ClosingDay, settings.DueDay, year, time.Month(month), loc), nil
}

// Entries implements Source.
func (s CardsSource) Entries(ctx context.Context, uid, accountId int64, p cards.Period, loc *time.Location) ([]Entry, error) {
	txs, err := s.Cards.Ledger.Transactions(ctx, uid, accountId, p.Start, p.End)
	if err != nil {
		return nil, err
	}

	return entriesFromTransactions(txs, loc), nil
}

// entriesFromTransactions keeps expenses and refunds; transfers (the statement payment) and
// balance adjustments are not purchases.
func entriesFromTransactions(txs []*models.Transaction, loc *time.Location) []Entry {
	out := make([]Entry, 0, len(txs))

	for _, t := range txs {
		var amount int64
		switch t.Type {
		case models.TRANSACTION_DB_TYPE_EXPENSE:
			amount = t.Amount
		case models.TRANSACTION_DB_TYPE_INCOME:
			amount = -t.Amount
		default:
			continue
		}

		// The part of an informed total is not a purchase the PDF can list.
		if strings.HasPrefix(t.Comment, cards.DeclaredCommentPrefix) {
			continue
		}

		at := time.Unix(utils.GetUnixTimeFromTransactionTime(t.TransactionTime), 0).In(loc)
		out = append(out, NewEntry(utils.Int64ToString(t.TransactionId), at, amount, t.Comment))
	}

	return out
}
