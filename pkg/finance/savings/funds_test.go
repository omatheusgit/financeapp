package savings

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestCheckFunds(t *testing.T) {
	checking := &models.Account{Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Balance: 100}
	card := &models.Account{Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Balance: 100}

	assert.NoError(t, CheckFunds(checking, 100))
	assert.Equal(t, ErrNotEnoughMoney, CheckFunds(checking, 101))
	assert.Equal(t, ErrNotEnoughMoney, CheckFunds(card, 1))
	assert.NoError(t, CheckFunds(&models.Account{Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Balance: -1000}, 0))
	assert.Equal(t, ErrNotEnoughMoney, CheckFunds(card, 0))
	assert.Equal(t, ErrNotEnoughMoney, CheckFunds(&models.Account{Category: models.ACCOUNT_CATEGORY_MEAL_VOUCHER, Balance: 100}, 1))
}

func TestCheckBoxOutflow(t *testing.T) {
	box := &models.Account{Category: models.ACCOUNT_CATEGORY_SAVINGS_BOX, Balance: 100}
	checking := &models.Account{Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT}

	assert.NoError(t, CheckBoxOutflow(box, 100))
	assert.Equal(t, ErrNotEnoughMoney, CheckBoxOutflow(box, 101))
	assert.NoError(t, CheckBoxOutflow(box, -50))
	assert.NoError(t, CheckBoxOutflow(checking, 500))
}
