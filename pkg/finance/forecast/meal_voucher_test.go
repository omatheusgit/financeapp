package forecast

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestMealVoucherIsNotMoneyToSpend(t *testing.T) {
	accounts := []*models.Account{
		{AccountId: 1, Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Currency: "BRL", Balance: 100000},
		{AccountId: 2, Category: models.ACCOUNT_CATEGORY_MEAL_VOUCHER, Currency: "BRL", Balance: 60000},
	}
	leftOut := LeftOutAccounts(accounts, nil)

	assert.True(t, leftOut[2])
	assert.Equal(t, int64(100000), SumAvailable(accounts, leftOut, "BRL", map[string]bool{}))
	assert.Equal(t, map[int64]bool{2: true}, vouchers(accounts))
}
