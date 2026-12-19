package installments

import (
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestCheckReferences(t *testing.T) {
	card := &models.Account{AccountId: 1, Type: models.ACCOUNT_TYPE_SINGLE_ACCOUNT}
	mercado := &models.TransactionCategory{CategoryId: 10, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: models.LevelOneTransactionCategoryParentId}
	feira := &models.TransactionCategory{CategoryId: 11, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 10}

	hiddenAccount := *card
	hiddenAccount.Hidden = true
	parentAccount := *card
	parentAccount.Type = models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS
	hiddenFeira := *feira
	hiddenFeira.Hidden = true
	hiddenMercado := *mercado
	hiddenMercado.Hidden = true
	salario := &models.TransactionCategory{CategoryId: 21, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: 20}
	trabalho := &models.TransactionCategory{CategoryId: 20, Type: models.CATEGORY_TYPE_INCOME, ParentCategoryId: models.LevelOneTransactionCategoryParentId}

	cases := []struct {
		name     string
		account  *models.Account
		category *models.TransactionCategory
		parent   *models.TransactionCategory
		want     *errs.Error
	}{
		{"visible expense subcategory", card, feira, mercado, nil},
		{"hidden account", &hiddenAccount, feira, mercado, errs.ErrCannotAddTransactionToHiddenAccount},
		{"parent account", &parentAccount, feira, mercado, errs.ErrCannotAddTransactionToParentAccount},
		{"income category", card, salario, trabalho, errs.ErrTransactionCategoryTypeInvalid},
		{"primary category", card, mercado, nil, errs.ErrCannotUsePrimaryCategoryForTransaction},
		{"hidden subcategory", card, &hiddenFeira, mercado, errs.ErrCannotUseHiddenTransactionCategory},
		{"subcategory of a hidden category", card, feira, &hiddenMercado, errs.ErrCannotUseHiddenTransactionCategory},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkReferences(tc.account, tc.category, tc.parent); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
