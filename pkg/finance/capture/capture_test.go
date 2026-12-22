package capture

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestParse(t *testing.T) {
	cases := []struct {
		text     string
		amount   int64
		income   bool
		merchant string
		ok       bool
	}{
		{"Compra aprovada R$ 25,90 em PADARIA SOL.", 2590, false, "PADARIA SOL", true},
		{"Compra de R$ 1.234,56 no MERCADO CENTRAL às 14:32", 123456, false, "MERCADO CENTRAL", true},
		{"Você recebeu um Pix de R$ 300,00 de Maria Silva", 30000, true, "Maria Silva", true},
		{"Pix enviado: R$ 50 para Joao", 5000, false, "Joao", true},
		{"Compra R$ 9,5 na Loja X", 950, false, "Loja X", true},
		{"Seu saldo é baixo", 0, false, "", false},
		{"Compra de R$ 0,00 em X", 0, false, "", false},
	}

	for _, tc := range cases {
		p, ok := Parse(tc.text)
		if ok != tc.ok {
			t.Fatalf("%q: ok=%v want %v", tc.text, ok, tc.ok)
		}

		if !ok {
			continue
		}

		if p.Amount != tc.amount || p.Income != tc.income || p.Merchant != tc.merchant {
			t.Errorf("%q: got %+v, want amount=%d income=%v merchant=%q", tc.text, p, tc.amount, tc.income, tc.merchant)
		}
	}
}

func TestPickAccount(t *testing.T) {
	accounts := []*models.Account{
		{AccountId: 1, Category: models.ACCOUNT_CATEGORY_CREDIT_CARD, Currency: "BRL"},
		{AccountId: 2, Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Currency: "USD"},
		{AccountId: 3, Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Currency: "BRL", Hidden: true},
		{AccountId: 4, Category: models.ACCOUNT_CATEGORY_SAVINGS_ACCOUNT, Currency: "BRL"},
		{AccountId: 5, Category: models.ACCOUNT_CATEGORY_CHECKING_ACCOUNT, Currency: "BRL"},
	}

	if got := PickAccount(accounts, 0, "BRL"); got != 5 {
		t.Errorf("default: got %d want 5", got)
	}

	if got := PickAccount(accounts, 4, "BRL"); got != 4 {
		t.Errorf("wanted: got %d want 4", got)
	}

	if got := PickAccount(accounts, 3, "BRL"); got != 0 {
		t.Errorf("hidden wanted: got %d want 0", got)
	}

	if got := PickAccount(accounts[:1], 0, "BRL"); got != 0 {
		t.Errorf("only card: got %d want 0", got)
	}
}

func TestPickCategory(t *testing.T) {
	cats := []*models.TransactionCategory{
		{CategoryId: 10, Type: models.CATEGORY_TYPE_EXPENSE},
		{CategoryId: 11, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 10, Name: "Mercado"},
		{CategoryId: 12, Type: models.CATEGORY_TYPE_EXPENSE, ParentCategoryId: 10, Name: "Outros"},
		{CategoryId: 20, Type: models.CATEGORY_TYPE_INCOME, Name: "Salário"},
	}

	if got := PickCategory(cats, models.CATEGORY_TYPE_EXPENSE); got != 12 {
		t.Errorf("expense: got %d want 12", got)
	}

	if got := PickCategory(cats[:2], models.CATEGORY_TYPE_EXPENSE); got != 11 {
		t.Errorf("no fallback: got %d want 11", got)
	}

	if got := PickCategory(cats, models.CATEGORY_TYPE_INCOME); got != 20 {
		t.Errorf("income: got %d want 20", got)
	}
}

func TestKeyStableWithinMinute(t *testing.T) {
	a := time.Date(2026, 12, 22, 10, 0, 5, 0, time.UTC)
	b := time.Date(2026, 12, 22, 10, 0, 50, 0, time.UTC)
	c := time.Date(2026, 12, 22, 10, 1, 5, 0, time.UTC)

	if Key(1, "x", a) != Key(1, "x", b) || Key(1, "x", a) == Key(1, "x", c) || Key(1, "x", a) == Key(2, "x", a) {
		t.Error("key must repeat inside a minute and differ across minutes and users")
	}
}
