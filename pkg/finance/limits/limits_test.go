package limits

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// Fictitious categories of user 7: Mercado (primary 10) with Feira (11) and Padaria (12),
// Transporte (primary 20) with Uber (21). User 8 owns Lazer (30).
func testCategories() []*models.TransactionCategory {
	return []*models.TransactionCategory{
		{CategoryId: 10, Uid: 7, ParentCategoryId: 0, Name: "Mercado"},
		{CategoryId: 20, Uid: 7, ParentCategoryId: 0, Name: "Transporte"},
		{CategoryId: 11, Uid: 7, ParentCategoryId: 10, Name: "Feira"},
		{CategoryId: 12, Uid: 7, ParentCategoryId: 10, Name: "Padaria"},
		{CategoryId: 21, Uid: 7, ParentCategoryId: 20, Name: "Uber"},
		{CategoryId: 30, Uid: 8, ParentCategoryId: 0, Name: "Lazer"},
	}
}

type fakeCategories struct{}

func (fakeCategories) ExpenseCategories(_ context.Context, uid int64) ([]*models.TransactionCategory, error) {
	var out []*models.TransactionCategory
	for _, c := range testCategories() {
		if c.Uid == uid {
			out = append(out, c)
		}
	}
	return out, nil
}

type fakeSpending struct{ spent map[int64]int64 }

func (f fakeSpending) ExpenseByCategory(context.Context, int64, int, int, *time.Location) (map[int64]int64, bool, error) {
	return f.spent, false, nil
}

// fakeStore keeps rows in memory and scopes every call by uid, like XormStore.
type fakeStore struct {
	rows   []*Limit
	nextId int64
	// beforeInsert, when set, runs once before the next Insert; a non-nil error is returned
	// instead of inserting, like a unique key violation after a concurrent insert.
	beforeInsert func() error
}

func (s *fakeStore) ListActive(_ context.Context, uid int64) ([]*Limit, error) {
	var out []*Limit
	for _, r := range s.rows {
		if r.Uid == uid && !r.Deleted {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *fakeStore) Get(_ context.Context, uid, id int64) (*Limit, error) {
	for _, r := range s.rows {
		if r.Uid == uid && !r.Deleted && r.LimitId == id {
			return r, nil
		}
	}
	return nil, nil
}

func (s *fakeStore) Insert(_ context.Context, l *Limit) error {
	if hook := s.beforeInsert; hook != nil {
		s.beforeInsert = nil
		if err := hook(); err != nil {
			return err
		}
	}
	s.nextId++
	l.LimitId = 1000 + s.nextId
	s.rows = append(s.rows, l)
	return nil
}

func (s *fakeStore) UpdateValues(context.Context, *Limit) error { return nil }

func (s *fakeStore) SoftDelete(_ context.Context, uid int64, ids []int64) error {
	for _, r := range s.rows {
		for _, id := range ids {
			if r.Uid == uid && r.LimitId == id {
				r.Deleted = true
			}
		}
	}
	return nil
}

func newService(rows ...*Limit) (*Service, *fakeStore) {
	store := &fakeStore{rows: rows}
	return &Service{Store: store, Categories: fakeCategories{}}, store
}

func TestApplicableLimits(t *testing.T) {
	// Mercado: R$ 500 from 2026-01, R$ 600 from 2026-03, R$ 700 from 2026-06 (deleted).
	rows := []*Limit{
		{LimitId: 1, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 1},
		{LimitId: 2, CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 3},
		{LimitId: 3, CategoryId: 10, Amount: 70000, ValidFromYear: 2026, ValidFromMonth: 6, Deleted: true},
		{LimitId: 4, CategoryId: 20, Amount: 30000, ValidFromYear: 2025, ValidFromMonth: 12},
	}

	cases := []struct {
		name        string
		year, month int
		wantMercado int64 // 0 means no limit
		wantTransp  int64
	}{
		{"before any limit", 2025, 11, 0, 0},
		{"transport starts in december", 2025, 12, 0, 30000},
		{"first month of the first limit", 2026, 1, 50000, 30000},
		{"month before the change keeps the old limit", 2026, 2, 50000, 30000},
		{"change month uses the new limit", 2026, 3, 60000, 30000},
		{"deleted row is ignored", 2026, 7, 60000, 30000},
		{"next year still uses the latest", 2027, 1, 60000, 30000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ApplicableLimits(rows, tc.year, tc.month)
			check := func(categoryId, want int64) {
				l, ok := got[categoryId]
				if want == 0 {
					if ok {
						t.Fatalf("category %d has limit %d, want none", categoryId, l.Amount)
					}
					return
				}
				if !ok || l.Amount != want {
					t.Fatalf("category %d limit = %v, want %d", categoryId, l, want)
				}
			}
			check(10, tc.wantMercado)
			check(20, tc.wantTransp)
		})
	}
}

func TestComputeLevel(t *testing.T) {
	cases := []struct {
		name    string
		spent   int64
		limit   int64
		want    Level
		percent float64
	}{
		{"nothing spent", 0, 50000, LevelOk, 0},
		{"79%", 39500, 50000, LevelOk, 79},
		{"79.99%", 39999, 50000, LevelOk, 79.9},
		{"80%", 40000, 50000, LevelWarning, 80},
		{"100%", 50000, 50000, LevelWarning, 100},
		{"100.01% (one centavo over)", 50001, 50000, LevelOver, 100},
		{"101%", 50500, 50000, LevelOver, 101},
		{"double", 100000, 50000, LevelOver, 200},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeLevel(tc.spent, tc.limit); got != tc.want {
				t.Fatalf("level = %s, want %s", got, tc.want)
			}
			if got := ComputePercent(tc.spent, tc.limit); got != tc.percent {
				t.Fatalf("percent = %v, want %v", got, tc.percent)
			}
		})
	}
}

func TestCategorySpent(t *testing.T) {
	categories := testCategories()
	spent := map[int64]int64{10: 100, 11: 2000, 12: 300, 21: 4000, 30: 99999}

	cases := []struct {
		name       string
		categoryId int64
		want       int64
	}{
		{"primary includes its subcategories", 10, 100 + 2000 + 300},
		{"subcategory counts only itself", 11, 2000},
		{"other primary does not take Mercado's subcategories", 20, 4000},
		{"subcategory with no expenses", 12, 300},
	}

	byId := map[int64]*models.TransactionCategory{}
	for _, c := range categories {
		byId[c.CategoryId] = c
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CategorySpent(byId[tc.categoryId], categories, spent); got != tc.want {
				t.Fatalf("spent = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	svc, _ := newService(
		&Limit{LimitId: 1, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 1},
		&Limit{LimitId: 2, Uid: 7, CategoryId: 11, Amount: 10000, ValidFromYear: 2026, ValidFromMonth: 1},
		&Limit{LimitId: 3, Uid: 7, CategoryId: 20, Amount: 20000, ValidFromYear: 2026, ValidFromMonth: 1},
		&Limit{LimitId: 4, Uid: 7, CategoryId: 99, Amount: 20000, ValidFromYear: 2026, ValidFromMonth: 1}, // category deleted in the base
		&Limit{LimitId: 5, Uid: 8, CategoryId: 30, Amount: 20000, ValidFromYear: 2026, ValidFromMonth: 1},
	)
	svc.Spending = fakeSpending{spent: map[int64]int64{11: 12000, 12: 28000, 21: 15000, 30: 1}}

	status, err := svc.Status(context.Background(), 7, 2026, 2, time.UTC)
	if err != nil {
		t.Fatal(err)
	}

	want := []LimitStatus{
		{LimitId: 1, CategoryId: 10, Limit: 50000, Spent: 40000, Remaining: 10000, Percent: 80, Level: LevelWarning,
			ReferenceGroup: "food", ReferencePercent: 17.5, SharePercent: 72.7, LimitSharePercent: 71.4, Comparison: ComparisonAbove},
		{LimitId: 2, CategoryId: 11, ParentCategoryId: 10, Limit: 10000, Spent: 12000, Remaining: -2000, Percent: 120, Level: LevelOver},
		{LimitId: 3, CategoryId: 20, Limit: 20000, Spent: 15000, Remaining: 5000, Percent: 75, Level: LevelOk,
			ReferenceGroup: "transport", ReferencePercent: 18.1, SharePercent: 27.2, LimitSharePercent: 28.5, Comparison: ComparisonAbove},
	}

	if len(status.Items) != len(want) {
		t.Fatalf("items = %+v, want %d items", status.Items, len(want))
	}
	for i, w := range want {
		w.ValidFromYear, w.ValidFromMonth = 2026, 1
		if status.Items[i] != w {
			t.Fatalf("item %d = %+v, want %+v", i, status.Items[i], w)
		}
	}

	if _, err := svc.Status(context.Background(), 7, 2026, 13, time.UTC); err == nil {
		t.Fatal("month 13 was accepted")
	}

	empty, err := svc.Status(context.Background(), 7, 2025, 12, time.UTC)
	if err != nil || len(empty.Items) != 0 {
		t.Fatalf("month before any limit: %+v, %v", empty, err)
	}
}

func TestSaveValidation(t *testing.T) {
	cases := []struct {
		name    string
		req     SaveRequest
		wantErr *errs.Error
	}{
		{"valid subcategory", SaveRequest{CategoryId: 11, Amount: 10000, ValidFromYear: 2026, ValidFromMonth: 1}, nil},
		{"valid primary", SaveRequest{CategoryId: 10, Amount: 1, ValidFromYear: 2026, ValidFromMonth: 12}, nil},
		{"zero amount", SaveRequest{CategoryId: 10, Amount: 0, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrIncompleteOrIncorrectSubmission},
		{"negative amount", SaveRequest{CategoryId: 10, Amount: -100, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrIncompleteOrIncorrectSubmission},
		{"amount too large", SaveRequest{CategoryId: 10, Amount: MaxAmount + 1, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrIncompleteOrIncorrectSubmission},
		{"month 0", SaveRequest{CategoryId: 10, Amount: 100, ValidFromYear: 2026, ValidFromMonth: 0}, errs.ErrIncompleteOrIncorrectSubmission},
		{"month 13", SaveRequest{CategoryId: 10, Amount: 100, ValidFromYear: 2026, ValidFromMonth: 13}, errs.ErrIncompleteOrIncorrectSubmission},
		{"year too old", SaveRequest{CategoryId: 10, Amount: 100, ValidFromYear: 1999, ValidFromMonth: 1}, errs.ErrIncompleteOrIncorrectSubmission},
		{"category of another user", SaveRequest{CategoryId: 30, Amount: 100, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrTransactionCategoryNotFound},
		{"unknown category", SaveRequest{CategoryId: 404, Amount: 100, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrTransactionCategoryNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newService()
			_, err := svc.Save(context.Background(), 7, &tc.req)
			assertErr(t, err, tc.wantErr)
			if tc.wantErr == nil && len(store.rows) != 1 {
				t.Fatalf("rows = %d, want 1", len(store.rows))
			}
			if tc.wantErr != nil && len(store.rows) != 0 {
				t.Fatalf("invalid request stored a row")
			}
		})
	}
}

func TestSaveKeepsHistory(t *testing.T) {
	svc, store := newService(&Limit{LimitId: 1, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 1})
	ctx := context.Background()

	// Raising to R$ 600 from March adds a row; January and February keep R$ 500.
	if _, err := svc.Save(ctx, 7, &SaveRequest{CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 3}); err != nil {
		t.Fatal(err)
	}
	// Saving again for March replaces March's amount instead of adding a third row.
	if _, err := svc.Save(ctx, 7, &SaveRequest{CategoryId: 10, Amount: 65000, ValidFromYear: 2026, ValidFromMonth: 3}); err != nil {
		t.Fatal(err)
	}

	rows, _ := store.ListActive(ctx, 7)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}

	for _, tc := range []struct {
		month int
		want  int64
	}{{1, 50000}, {2, 50000}, {3, 65000}, {12, 65000}} {
		if got := ApplicableLimits(rows, 2026, tc.month)[10].Amount; got != tc.want {
			t.Fatalf("2026-%02d limit = %d, want %d", tc.month, got, tc.want)
		}
	}
}

// TestSaveAfterConcurrentInsert covers issue #61: another request inserted the same month
// between ListActive and Insert, and the unique key rejected this insert.
func TestSaveAfterConcurrentInsert(t *testing.T) {
	svc, store := newService()
	ctx := context.Background()
	concurrent := &Limit{LimitId: 9, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 3}
	store.beforeInsert = func() error {
		store.rows = append(store.rows, concurrent)
		return errors.New("UNIQUE constraint failed: finance_category_limit")
	}

	got, err := svc.Save(ctx, 7, &SaveRequest{CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got.LimitId != 9 || got.Amount != 60000 {
		t.Fatalf("saved %+v, want row 9 with 60000", got)
	}
	if rows, _ := store.ListActive(ctx, 7); len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}

	// An insert error with no row for that month is returned as is.
	store.beforeInsert = func() error { return errors.New("disk full") }
	if _, err := svc.Save(ctx, 7, &SaveRequest{CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 4}); err == nil {
		t.Fatal("want the insert error, got nil")
	}
}

func TestModify(t *testing.T) {
	rows := func() []*Limit {
		return []*Limit{
			{LimitId: 1, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 1},
			{LimitId: 2, Uid: 7, CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 3},
			{LimitId: 3, Uid: 8, CategoryId: 30, Amount: 10000, ValidFromYear: 2026, ValidFromMonth: 1},
		}
	}

	cases := []struct {
		name    string
		req     ModifyRequest
		wantErr *errs.Error
	}{
		{"change amount", ModifyRequest{Id: 1, Amount: 55000, ValidFromYear: 2026, ValidFromMonth: 1}, nil},
		{"move to a free month", ModifyRequest{Id: 2, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 4}, nil},
		{"move onto another row's month", ModifyRequest{Id: 2, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 1}, ErrLimitAlreadyExistsForMonth},
		{"limit of another user", ModifyRequest{Id: 3, Amount: 1, ValidFromYear: 2026, ValidFromMonth: 1}, ErrLimitNotFound},
		{"unknown limit", ModifyRequest{Id: 404, Amount: 1, ValidFromYear: 2026, ValidFromMonth: 1}, ErrLimitNotFound},
		{"invalid amount", ModifyRequest{Id: 1, Amount: 0, ValidFromYear: 2026, ValidFromMonth: 1}, errs.ErrIncompleteOrIncorrectSubmission},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newService(rows()...)
			got, err := svc.Modify(context.Background(), 7, &tc.req)
			assertErr(t, err, tc.wantErr)
			if tc.wantErr == nil && (got.Amount != tc.req.Amount || got.ValidFromMonth != tc.req.ValidFromMonth) {
				t.Fatalf("modified = %+v", got)
			}
			if tc.wantErr != nil && store.rows[2].Amount != 10000 {
				t.Fatal("other user's limit changed")
			}
		})
	}
}

func TestDelete(t *testing.T) {
	rows := func() []*Limit {
		return []*Limit{
			{LimitId: 1, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 1},
			{LimitId: 2, Uid: 7, CategoryId: 10, Amount: 60000, ValidFromYear: 2026, ValidFromMonth: 3},
			{LimitId: 3, Uid: 7, CategoryId: 20, Amount: 20000, ValidFromYear: 2026, ValidFromMonth: 1},
			{LimitId: 4, Uid: 8, CategoryId: 30, Amount: 10000, ValidFromYear: 2026, ValidFromMonth: 1},
		}
	}

	cases := []struct {
		name        string
		req         DeleteRequest
		wantErr     *errs.Error
		wantActive  []int64
		wantMarchMk int64 // Mercado limit in 2026-03 afterwards, 0 for none
	}{
		{"one row: the older limit applies again", DeleteRequest{Id: 2}, nil, []int64{1, 3, 4}, 50000},
		{"all versions of the category", DeleteRequest{Id: 2, AllVersions: true}, nil, []int64{3, 4}, 0},
		{"limit of another user", DeleteRequest{Id: 4}, ErrLimitNotFound, []int64{1, 2, 3, 4}, 60000},
		{"unknown limit", DeleteRequest{Id: 404}, ErrLimitNotFound, []int64{1, 2, 3, 4}, 60000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, store := newService(rows()...)
			assertErr(t, svc.Delete(context.Background(), 7, &tc.req), tc.wantErr)

			var active []int64
			for _, r := range store.rows {
				if !r.Deleted {
					active = append(active, r.LimitId)
				}
			}
			if len(active) != len(tc.wantActive) {
				t.Fatalf("active = %v, want %v", active, tc.wantActive)
			}
			for i := range active {
				if active[i] != tc.wantActive[i] {
					t.Fatalf("active = %v, want %v", active, tc.wantActive)
				}
			}

			mine, _ := store.ListActive(context.Background(), 7)
			var got int64
			if l, ok := ApplicableLimits(mine, 2026, 3)[10]; ok {
				got = l.Amount
			}
			if got != tc.wantMarchMk {
				t.Fatalf("Mercado limit in March = %d, want %d", got, tc.wantMarchMk)
			}
		})
	}
}

func TestMonthRange(t *testing.T) {
	saoPaulo := time.FixedZone("BRT", -3*60*60)
	cases := []struct {
		name        string
		year, month int
		start, end  string
	}{
		{"february", 2026, 2, "2026-02-01T00:00:00-03:00", "2026-02-28T23:59:59-03:00"},
		{"december wraps the year", 2026, 12, "2026-12-01T00:00:00-03:00", "2026-12-31T23:59:59-03:00"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, end := MonthRange(tc.year, tc.month, saoPaulo)
			if got := time.Unix(start, 0).In(saoPaulo).Format(time.RFC3339); got != tc.start {
				t.Fatalf("start = %s, want %s", got, tc.start)
			}
			if got := time.Unix(end, 0).In(saoPaulo).Format(time.RFC3339); got != tc.end {
				t.Fatalf("end = %s, want %s", got, tc.end)
			}
		})
	}
}

// TestLimitStructFitsMigratedTable checks that the xorm struct reads and writes the table
// created by the migration, and that the database rejects a zero amount.
func TestLimitStructFitsMigratedTable(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })

	if _, err := migrations.Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	limit := &Limit{LimitId: 3001, Uid: 7, CategoryId: 10, Amount: 50000, ValidFromYear: 2026, ValidFromMonth: 3}
	if _, err := engine.Insert(limit); err != nil {
		t.Fatalf("insert: %v", err)
	}

	got := &Limit{}
	if found, err := engine.ID(int64(3001)).Get(got); err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if *got != *limit {
		t.Fatalf("read back %+v, want %+v", got, limit)
	}

	if _, err := engine.Insert(&Limit{LimitId: 3002, Uid: 7, CategoryId: 10, Amount: 0, ValidFromYear: 2026, ValidFromMonth: 3}); err == nil {
		t.Fatal("amount 0 was accepted by the database")
	}
}

func assertErr(t *testing.T, err error, want *errs.Error) {
	t.Helper()
	if want == nil {
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		return
	}

	var got *errs.Error
	if !errors.As(err, &got) || got.Code() != want.Code() {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func TestMatchReference(t *testing.T) {
	cases := map[string]string{
		"Moradia": "housing", "  HABITAÇÃO ": "housing", "Aluguel": "housing",
		"Transporte": "transport", "Alimentação": "food", "Mercado": "food",
		"Saúde": "health", "Farmácia": "health", "Lazer": "", "": "",
		"Contas da casa": "", "Celular": "", "Escolar": "", "Dólar": "", "Casa e aluguel": "housing",
	}
	for name, want := range cases {
		g := MatchReference(name)
		got := ""
		if g != nil {
			got = g.Key
		}
		if got != want {
			t.Errorf("MatchReference(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestShareAndCompare(t *testing.T) {
	if got := ComputeShareTenths(38000, 100000); got != 380 {
		t.Errorf("share = %d, want 380", got)
	}
	if got := ComputeShareTenths(1, 0); got != 0 {
		t.Errorf("share with zero total = %d, want 0", got)
	}
	// Moradia 38% against reference 36.6%: 1.4 points above.
	if got := Compare(380, 366); got != ComparisonAbove {
		t.Errorf("Compare(380,366) = %s", got)
	}
	if got := Compare(370, 366); got != ComparisonAligned {
		t.Errorf("Compare(370,366) = %s", got)
	}
	if got := Compare(300, 366); got != ComparisonBelow {
		t.Errorf("Compare(300,366) = %s", got)
	}
}

func TestAddReferences(t *testing.T) {
	cats := []*models.TransactionCategory{
		{CategoryId: 1, Name: "Moradia", ParentCategoryId: models.LevelOneTransactionCategoryParentId},
		{CategoryId: 2, Name: "Lazer", ParentCategoryId: models.LevelOneTransactionCategoryParentId},
		{CategoryId: 3, Name: "Aluguel", ParentCategoryId: 1},
	}
	items := []LimitStatus{
		{CategoryId: 1, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Limit: 40000, Spent: 38000},
		{CategoryId: 2, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Limit: 10000, Spent: 12000},
		{CategoryId: 3, ParentCategoryId: 1, Limit: 5000, Spent: 1000},
	}
	AddReferences(items, cats, 100000)

	if items[0].ReferenceGroup != "housing" || items[0].SharePercent != 38 || items[0].ReferencePercent != 36.6 ||
		items[0].Comparison != ComparisonAbove || items[0].LimitSharePercent != 80 {
		t.Errorf("housing item wrong: %+v", items[0])
	}
	if items[1].ReferenceGroup != "" || items[2].ReferenceGroup != "" {
		t.Errorf("unmatched or sub category must stay untouched: %+v %+v", items[1], items[2])
	}
}

func TestAddReferencesNothingSpent(t *testing.T) {
	cats := []*models.TransactionCategory{{CategoryId: 1, Name: "Moradia", ParentCategoryId: models.LevelOneTransactionCategoryParentId}}
	items := []LimitStatus{{CategoryId: 1, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Limit: 40000}}
	AddReferences(items, cats, 0)
	if items[0].Comparison != "" || items[0].ReferenceGroup != "" {
		t.Errorf("no spending must give no comparison: %+v", items[0])
	}

	// Zero spent in a month with other expenses: a 0% share is still serialized.
	items = []LimitStatus{{CategoryId: 1, ParentCategoryId: models.LevelOneTransactionCategoryParentId, Limit: 40000}}
	AddReferences(items, cats, 5000)
	raw, err := json.Marshal(items[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"sharePercent":0`) || !strings.Contains(string(raw), `"comparison":"below"`) {
		t.Errorf("json = %s", raw)
	}
}

func TestMatchReferenceConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if g := MatchReference("Habitação"); g == nil || g.Key != "housing" {
				t.Error("wrong match")
			}
		}()
	}
	wg.Wait()
}
