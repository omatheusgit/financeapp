package loans

import (
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/finance/thirdparty"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// The totals of Home and Reports are asked with exclude_third_party (ADR-0037).
func TestTotalsLeaveLentMoneyOut(t *testing.T) {
	b := startBase(t)
	now := at(2027, 3, 10)

	sum := func(filters []*models.TransactionTagFilter, asked bool) int64 {
		t.Helper()
		filters, err := thirdparty.AppendExclude(b.c, b.uid, filters, asked)
		if err != nil {
			t.Fatal(err)
		}
		_, out, err := services.Transactions.GetAccountsTotalIncomeAndExpense(b.c, b.uid, at(2027, 1, 1).Unix(), at(2027, 12, 31).Unix(), nil, nil, filters, brt, false)
		if err != nil {
			t.Fatal(err)
		}
		total := int64(0)
		for _, v := range out {
			total += v.Int64()
		}
		return total
	}

	b.expense(b.checking.AccountId, 2000, now)
	want(t, "no third-party tag yet", sum(nil, true), int64(2000))

	if _, err := Default.Add(b.c, b.uid, AddRequest{Kind: KindLoan, PrincipalAmount: 30000, SourceAccountId: b.checking.AccountId,
		Terms: Terms{Person: "Pessoa Teste"}}, "", now); err != nil {
		t.Fatal(err)
	}
	want(t, "asked and not asked", sum(nil, true), sum(nil, false), int64(2000), int64(32000))

	// a filter the user chose still holds, together with the exclusion
	tags, err := services.TransactionTags.GetAllTagsByUid(b.c, b.uid)
	if err != nil {
		t.Fatal(err)
	}
	id, found := thirdparty.FindTagId(tags)
	want(t, "tag", found, true)
	other := []*models.TransactionTagFilter{{TagIds: []int64{id}, Type: models.TRANSACTION_TAG_FILTER_HAS_ANY}}
	want(t, "both filters", sum(other, false), sum(other, true), int64(30000), int64(0))
}
