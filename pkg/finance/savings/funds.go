package savings

import "github.com/mayswind/ezbookkeeping/pkg/models"

// CheckFunds refuses to save money an account does not have. Saving is the only move that is
// blocked: an expense or a transfer records what already happened at the bank. Saving nothing
// needs no money, even from an account below zero.
func CheckFunds(from *models.Account, amount int64) error {
	if !canKeepMoney(from.Category) || (amount > 0 && from.Balance < amount) {
		return ErrNotEnoughMoney
	}

	return nil
}

// canKeepMoney tells whether goals and savings can use the money of an account: an asset, except
// a meal voucher, which only buys food (ADR-0036).
func canKeepMoney(category models.AccountCategory) bool {
	return category.IsAsset() && category != models.ACCOUNT_CATEGORY_MEAL_VOUCHER
}

// CheckBoxOutflow keeps a savings box from going negative: it has no overdraft.
func CheckBoxOutflow(account *models.Account, outflow int64) error {
	if account.Category == models.ACCOUNT_CATEGORY_SAVINGS_BOX && outflow > 0 && account.Balance < outflow {
		return ErrNotEnoughMoney
	}

	return nil
}
