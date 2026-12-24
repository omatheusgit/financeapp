package suggest

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestChoosable_LeavesOutHiddenAndDeclaredStatement(t *testing.T) {
	root := int64(models.LevelOneTransactionCategoryParentId)
	got := choosable([]*models.TransactionCategory{
		{CategoryId: 1, ParentCategoryId: root, Name: "Alimentação"},
		{CategoryId: 2, ParentCategoryId: 1, Name: "Mercado"},
		{CategoryId: 3, ParentCategoryId: 1, Name: "Antiga", Hidden: true},
		{CategoryId: 4, ParentCategoryId: root, Name: cards.DeclaredCategoryName},
		{CategoryId: 5, ParentCategoryId: 4, Name: cards.DeclaredCategoryName},
	})

	assert.Equal(t, map[int64]bool{2: true}, got)
}
