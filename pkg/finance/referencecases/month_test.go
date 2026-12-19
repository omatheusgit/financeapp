package referencecases

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// referenceMonth is testdata/finance/reference-month.json.
type referenceMonth struct {
	Year     int `json:"year"`
	Month    int `json:"month"`
	Accounts []struct {
		Key        string `json:"key"`
		Name       string `json:"name"`
		Card       bool   `json:"card"`
		Initial    int64  `json:"initial"`
		ClosingDay int    `json:"closingDay"`
		DueDay     int    `json:"dueDay"`
	} `json:"accounts"`
	Categories []struct {
		Key  string `json:"key"`
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"categories"`
	Entries []struct {
		Date     string `json:"date"`
		Type     string `json:"type"`
		Account  string `json:"account"`
		To       string `json:"to"`
		Category string `json:"category"`
		Amount   int64  `json:"amount"`
		Comment  string `json:"comment"`
	} `json:"entries"`
	Expected struct {
		Expense    int64            `json:"expense"`
		Income     int64            `json:"income"`
		ByCategory map[string]int64 `json:"byCategory"`
		ByAccount  map[string]int64 `json:"byAccount"`
		Statements []struct {
			Card   string `json:"card"`
			Year   int    `json:"year"`
			Month  int    `json:"month"`
			Amount int64  `json:"amount"`
		} `json:"statements"`
		Balances map[string]int64 `json:"balances"`
	} `json:"expected"`
}

func loadReferenceMonth(t *testing.T) *referenceMonth {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "finance", "reference-month.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m referenceMonth
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return &m
}

var categoryTypes = map[string]models.TransactionCategoryType{
	"income": models.CATEGORY_TYPE_INCOME, "expense": models.CATEGORY_TYPE_EXPENSE, "transfer": models.CATEGORY_TYPE_TRANSFER,
}

// loadedMonth maps the fixture keys to the ids created in the base.
type loadedMonth struct {
	uid        int64
	accounts   map[string]int64
	categories map[string]int64
}

// load enters the fixture through the base services, the way the app does, and configures the cards.
func (m *referenceMonth) load(t *testing.T, b *base, username string) *loadedMonth {
	t.Helper()
	u := b.user(username)
	l := &loadedMonth{uid: u.Uid, accounts: map[string]int64{}, categories: map[string]int64{}}

	for _, a := range m.Accounts {
		l.accounts[a.Key] = b.account(u.Uid, a.Name, a.Card, a.Initial).AccountId
		if a.Card {
			if _, e := cardService().SaveSettings(b.ctx, u.Uid, l.accounts[a.Key], a.ClosingDay, a.DueDay); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, c := range m.Categories {
		kind, ok := categoryTypes[c.Type]
		if !ok {
			t.Fatalf("category %s: unknown type %q", c.Key, c.Type)
		}
		l.categories[c.Key] = b.category(u.Uid, kind, c.Name).CategoryId
	}

	for i, e := range m.Entries {
		d, err := time.ParseInLocation("2006-01-02", e.Date, brt)
		if err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
		// Distinct times keep entries of the same day apart (the base needs unique times per user).
		when := d.Add(12*time.Hour + time.Duration(i)*time.Minute)
		accountId, categoryId := l.accounts[e.Account], l.categories[e.Category]
		if accountId == 0 || categoryId == 0 {
			t.Fatalf("entry %d: unknown account %q or category %q", i, e.Account, e.Category)
		}

		switch e.Type {
		case "expense":
			b.expense(u.Uid, accountId, categoryId, e.Amount, when, e.Comment)
		case "income":
			b.income(u.Uid, accountId, categoryId, e.Amount, when, e.Comment)
		case "transfer":
			b.create(&models.Transaction{
				Uid: u.Uid, Type: models.TRANSACTION_DB_TYPE_TRANSFER_OUT, AccountId: accountId, RelatedAccountId: l.accounts[e.To],
				CategoryId: categoryId, Amount: e.Amount, RelatedAccountAmount: e.Amount,
				TransactionTime: utils.GetMinTransactionTimeFromUnixTime(when.Unix()), TimezoneUtcOffset: brtOffset, Comment: e.Comment,
			})
		default:
			t.Fatalf("entry %d: unknown type %q", i, e.Type)
		}
	}

	return l
}

// check compares what the system shows with the spreadsheet totals of the fixture.
func (m *referenceMonth) check(t *testing.T, b *base, l *loadedMonth) {
	t.Helper()
	exp := m.Expected

	expense, income, byCategory := b.monthTotals(l.uid, m.Year, time.Month(m.Month))
	if expense != exp.Expense || income != exp.Income {
		t.Errorf("month totals: expense %d, income %d; spreadsheet %d and %d", expense, income, exp.Expense, exp.Income)
	}
	for key, want := range exp.ByCategory {
		if got := byCategory[l.categories[key]]; got != want {
			t.Errorf("category %s: %d, spreadsheet %d", key, got, want)
		}
	}

	start := time.Date(m.Year, time.Month(m.Month), 1, 0, 0, 0, 0, brt)
	totals, err := services.Transactions.GetAccountsAndCategoriesTotalInflowAndOutflow(b.c, l.uid, start.Unix(), start.AddDate(0, 1, 0).Unix()-1, nil, false, "", core.MATCH_MODE_DEFAULT, brt, false)
	if err != nil {
		t.Fatal(err)
	}
	byAccount := map[int64]int64{}
	for _, tt := range totals {
		if tt.Type == models.TRANSACTION_DB_TYPE_EXPENSE {
			byAccount[tt.AccountId] += tt.Amount.Int64()
		}
	}
	for key, want := range exp.ByAccount {
		if got := byAccount[l.accounts[key]]; got != want {
			t.Errorf("account %s spending: %d, spreadsheet %d", key, got, want)
		}
	}

	now := time.Date(m.Year, time.Month(m.Month)+2, 28, 12, 0, 0, 0, brt)
	for _, s := range exp.Statements {
		if got := statement(t, b, l.uid, l.accounts[s.Card], s.Year, s.Month, now).Amount; got != s.Amount {
			t.Errorf("statement %s %02d/%d: %d, spreadsheet %d", s.Card, s.Month, s.Year, got, s.Amount)
		}
	}

	for key, want := range exp.Balances {
		if got := b.balance(l.uid, l.accounts[key]); got != want {
			t.Errorf("balance %s: %d, spreadsheet %d", key, got, want)
		}
	}
}

// Case 10 — "Um mês fictício na planilha e no sistema: mesmos totais por categoria, cartão e mês."
func TestCase10FictitiousMonthMatchesTheSpreadsheet(t *testing.T) {
	m := loadReferenceMonth(t)
	b := newBase(t, "")
	l := m.load(t, b, "caso10")
	m.check(t, b, l)
}
