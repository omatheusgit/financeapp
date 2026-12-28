package savings

import "github.com/mayswind/ezbookkeeping/pkg/models"

// CheckFunds refuses to save money an account does not have. Saving is the only move that is
// blocked: an expense or a transfer records what already happened at the bank.
func CheckFunds(from *models.Account, amount int64) error {
	if !from.Category.IsAsset() || from.Balance < amount {
		return ErrNotEnoughMoney
	}

	return nil
}

// CheckBoxOutflow keeps a savings box from going negative: it has no overdraft.
func CheckBoxOutflow(account *models.Account, outflow int64) error {
	if account.Category == models.ACCOUNT_CATEGORY_SAVINGS_BOX && outflow > 0 && account.Balance < outflow {
		return ErrNotEnoughMoney
	}

	return nil
}
