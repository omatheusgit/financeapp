package installments

import (
	"context"
	"fmt"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// LedgerCreator creates installment expenses through the base transaction service,
// so balances are updated exactly like a manual entry.
type LedgerCreator struct{}

// CreateInstallmentExpense implements TransactionCreator.
func (LedgerCreator) CreateInstallmentExpense(ctx context.Context, plan *Plan, number int, amount int64, due time.Time) (int64, error) {
	c := coreContext(ctx)

	tx := &models.Transaction{
		Uid:               plan.Uid,
		Type:              models.TRANSACTION_DB_TYPE_EXPENSE,
		CategoryId:        plan.CategoryId,
		AccountId:         plan.AccountId,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(due.Unix()),
		TimezoneUtcOffset: plan.TimezoneUtcOffset,
		Amount:            amount,
		Comment:           fmt.Sprintf("%s %d/%d", plan.Description, number, plan.Count),
		CreatedIp:         c.ClientIP(),
		ScheduledCreated:  true,
	}

	if err := services.Transactions.CreateTransaction(c, tx, nil, nil); err != nil {
		return 0, err
	}

	return tx.TransactionId, nil
}

// Default wires the generator to the base database and ledger.
var Default = &Generator{Store: XormStore{}, Creator: LedgerCreator{}}
