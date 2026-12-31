package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// testDatabases returns SQLite always and PostgreSQL when FINANCE_TEST_POSTGRES_DSN is set.
// The PostgreSQL database must be empty and disposable: the tests drop the finance tables.
func testDatabases(t *testing.T) map[string]*sql.DB {
	t.Helper()

	dbs := map[string]*sql.DB{}

	sqlite, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "finance.db")+"?_foreign_keys=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlite.Close() })
	dbs[settings.Sqlite3DbType] = sqlite

	if dsn := os.Getenv("FINANCE_TEST_POSTGRES_DSN"); dsn != "" {
		pg, err := sql.Open("postgres", dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			resetPostgres(t, pg)
			_ = pg.Close()
		})
		resetPostgres(t, pg)
		dbs[settings.PostgresDbType] = pg
	}

	return dbs
}

func resetPostgres(t *testing.T, db *sql.DB) {
	t.Helper()

	if _, err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
}

func forEachDatabase(t *testing.T, fn func(t *testing.T, db *sql.DB, databaseType string)) {
	for databaseType, db := range testDatabases(t) {
		t.Run(databaseType, func(t *testing.T) { fn(t, db, databaseType) })
	}
}

var expectedTables = []string{
	"finance_account_profile",
	"finance_card_settings",
	"finance_card_statement",
	"finance_installment_plan",
	"finance_installment_entry",
	"finance_recurring_bill",
	"finance_recurring_bill_occurrence",
	"finance_category_limit",
	"finance_goal",
	"finance_goal_contribution",
	"finance_savings_box",
	"finance_savings_check",
	"finance_rate",
	"finance_schedule_override",
	"finance_schedule_occurrence",
	"finance_audit_event",
	"finance_tour_state",
	"finance_achievement_result",
	"finance_achievement_seen",
	"finance_reserve_settings",
	"finance_company_account",
	"finance_loan",
	"finance_loan_event",
	"finance_loan_split",
	"finance_data_repair",
	"finance_idempotency_key",
}

func tableExists(t *testing.T, db *sql.DB, databaseType, table string) bool {
	t.Helper()

	query := "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=$1"
	if databaseType == settings.PostgresDbType {
		query = "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_name=$1"
	}

	var n int
	if err := db.QueryRow(query, table).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n == 1
}

func TestUpCreatesEveryTableAndIsIdempotent(t *testing.T) {
	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		ctx := context.Background()

		applied, err := Up(ctx, db, databaseType)
		if err != nil {
			t.Fatal(err)
		}

		files, _ := fs.Glob(Files(), "*.sql")
		if len(applied) != len(files) {
			t.Fatalf("first run applied %d migrations, want %d", len(applied), len(files))
		}

		for _, table := range append(expectedTables, VersionTable) {
			if !tableExists(t, db, databaseType, table) {
				t.Errorf("table %s missing after Up", table)
			}
		}

		// A new release with nothing new, or a second app copy starting, applies nothing.
		applied, err = Up(ctx, db, databaseType)
		if err != nil {
			t.Fatal(err)
		}

		if len(applied) != 0 {
			t.Fatalf("second run applied %v, want nothing", applied)
		}
	})
}

// A database that already applied a newer migration (merged first) still gets an older file that
// arrives later (merged second): the savings checks table came after the audit table on some databases.
func TestUpAppliesAnOlderFileAfterANewerOne(t *testing.T) {
	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		ctx := context.Background()

		if _, err := Up(ctx, db, databaseType); err != nil {
			t.Fatal(err)
		}

		// Forget the oldest savings migration, as if the file had arrived after the newer ones.
		if _, err := db.Exec("DROP TABLE finance_savings_check"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("DELETE FROM " + VersionTable + " WHERE version_id = 20261220010000"); err != nil {
			t.Fatal(err)
		}

		applied, err := Up(ctx, db, databaseType)
		if err != nil {
			t.Fatal(err)
		}
		if len(applied) != 1 || applied[0] != 20261220010000 || !tableExists(t, db, databaseType, "finance_savings_check") {
			t.Fatalf("applied %v", applied)
		}
	})
}

func TestDownRevertsEveryMigration(t *testing.T) {
	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		ctx := context.Background()

		provider, err := NewProvider(db, databaseType, Files())
		if err != nil {
			t.Fatal(err)
		}

		if _, err := provider.Up(ctx); err != nil {
			t.Fatal(err)
		}

		if _, err := provider.DownTo(ctx, 0); err != nil {
			t.Fatal(err)
		}

		for _, table := range expectedTables {
			if tableExists(t, db, databaseType, table) {
				t.Errorf("table %s still exists after DownTo(0)", table)
			}
		}

		// Up again after a full rollback must work, so a bad release can be retried.
		if _, err := provider.Up(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

func TestUniqueKeysKeepJobsIdempotent(t *testing.T) {
	cases := []struct {
		name   string
		insert string
		args   [2][]any
	}{
		{
			name:   "installment N of a plan exists once",
			insert: "INSERT INTO finance_installment_entry (entry_id, uid, plan_id, number, amount, due_unix_time) VALUES ($1, $2, $3, $4, $5, $6)",
			args:   [2][]any{{1, 7, 100, 11, 19994, 1}, {2, 7, 100, 11, 19994, 1}},
		},
		{
			name:   "one statement per card per month",
			insert: "INSERT INTO finance_card_statement (statement_id, uid, account_id, reference_year, reference_month, closing_unix_time, due_unix_time) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			args:   [2][]any{{1, 7, 200, 2027, 1, 1, 2}, {2, 7, 200, 2027, 1, 1, 2}},
		},
		{
			name:   "one occurrence per bill per month",
			insert: "INSERT INTO finance_recurring_bill_occurrence (occurrence_id, uid, bill_id, reference_year, reference_month, due_unix_time, expected_amount) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			args:   [2][]any{{1, 7, 300, 2027, 1, 1, 12000}, {2, 7, 300, 2027, 1, 1, 12000}},
		},
		{
			name:   "one override per scheduled template per month",
			insert: "INSERT INTO finance_schedule_override (override_id, uid, template_id, reference_year, reference_month, action) VALUES ($1, $2, $3, $4, $5, $6)",
			args:   [2][]any{{1, 7, 500, 2027, 3, "skip"}, {2, 7, 500, 2027, 3, "skip"}},
		},
		{
			name:   "one occurrence per scheduled template per date",
			insert: "INSERT INTO finance_schedule_occurrence (occurrence_id, uid, template_id, reference_year, reference_month, reference_day, status) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			args:   [2][]any{{1, 7, 500, 2027, 3, 5, "created"}, {2, 7, 500, 2027, 3, 5, "created"}},
		},
		{
			name:   "one active limit per category and starting month",
			insert: "INSERT INTO finance_category_limit (limit_id, uid, category_id, amount, valid_from_year, valid_from_month) VALUES ($1, $2, $3, $4, $5, $6)",
			args:   [2][]any{{1, 7, 600, 50000, 2027, 1}, {2, 7, 600, 60000, 2027, 1}},
		},
		{
			name:   "a transaction counts toward one goal",
			insert: "INSERT INTO finance_goal_contribution (contribution_id, uid, goal_id, transaction_id, amount) VALUES ($1, $2, $3, $4, $5)",
			args:   [2][]any{{1, 7, 400, 900, 5000}, {2, 7, 401, 900, 5000}},
		},
	}

	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		if _, err := Up(context.Background(), db, databaseType); err != nil {
			t.Fatal(err)
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := db.Exec(tc.insert, tc.args[0]...); err != nil {
					t.Fatalf("first insert: %v", err)
				}

				if _, err := db.Exec(tc.insert, tc.args[1]...); err == nil {
					t.Fatal("second insert succeeded, want unique violation")
				}
			})
		}
	})
}

// TestSoftDeletedLimitsKeepHistory checks that the unique key on active limits ignores
// soft-deleted rows: a limit can be deleted and set again for the same month.
func TestSoftDeletedLimitsKeepHistory(t *testing.T) {
	insert := "INSERT INTO finance_category_limit (limit_id, uid, deleted, category_id, amount, valid_from_year, valid_from_month) VALUES ($1, 7, $2, 600, $3, 2027, 1)"

	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		if _, err := Up(context.Background(), db, databaseType); err != nil {
			t.Fatal(err)
		}

		for _, args := range [][]any{{1, true, 40000}, {2, true, 45000}, {3, false, 50000}} {
			if _, err := db.Exec(insert, args...); err != nil {
				t.Fatalf("insert %v: %v", args, err)
			}
		}

		if _, err := db.Exec(insert, 4, false, 60000); err == nil {
			t.Fatal("second active limit for the same month was accepted")
		}
	})
}

func TestChecksRejectInvalidValues(t *testing.T) {
	plan := "INSERT INTO finance_installment_plan (plan_id, uid, total_amount, count, already_paid, account_id, category_id, next_due_year, next_due_month, due_day) VALUES ($1, 7, $2, $3, $4, 1, 1, 2027, $5, $6)"

	cases := []struct {
		name  string
		query string
		args  []any
		ok    bool
	}{
		{"fridge 3599.00 in 18x, 10 paid", plan, []any{1, 359900, 18, 10, 1, 10}, true},
		{"zero total", plan, []any{2, 0, 18, 10, 1, 10}, false},
		{"more paid than count", plan, []any{3, 359900, 18, 19, 1, 10}, false},
		{"month 13", plan, []any{4, 359900, 18, 0, 13, 10}, false},
		{"due day 32", plan, []any{5, 359900, 18, 0, 1, 32}, false},
		{"card closing day 0", "INSERT INTO finance_card_settings (account_id, uid, closing_day, due_day) VALUES ($1, 7, $2, $3)", []any{1, 0, 10}, false},
		{"card closing 3, due 10", "INSERT INTO finance_card_settings (account_id, uid, closing_day, due_day) VALUES ($1, 7, $2, $3)", []any{2, 3, 10}, true},
		{"statement closed with a credit (refund larger than purchases)", "INSERT INTO finance_card_statement (statement_id, uid, account_id, reference_year, reference_month, closing_unix_time, due_unix_time, closed_amount) VALUES ($1, 7, 200, 2027, 2, 1, 2, $2)", []any{10, -40000}, true},
		{"limit of zero", "INSERT INTO finance_category_limit (limit_id, uid, category_id, amount, valid_from_year, valid_from_month) VALUES ($1, 7, 1, $2, 2027, 1)", []any{1, 0}, false},
		{"limit of 500.00", "INSERT INTO finance_category_limit (limit_id, uid, category_id, amount, valid_from_year, valid_from_month) VALUES ($1, 7, 1, $2, 2027, 1)", []any{2, 50000}, true},
		{"audit event with request id and changes", "INSERT INTO finance_audit_event (event_id, uid, request_id, client_ip, entity_type, entity_id, action, changes, created_unix_time) VALUES ($1, 7, 'req-1', '203.0.113.9', 'transaction', '55', 'update', $2, 1)", []any{1, `{"amount":[100,200]}`}, true},
		{"audit event without request id or changes", "INSERT INTO finance_audit_event (event_id, uid, entity_type, entity_id, action, created_unix_time) VALUES ($1, 7, 'goal', '9', 'create', 1)", []any{2}, true},
		{"audit event without entity type", "INSERT INTO finance_audit_event (event_id, uid, entity_id, action, created_unix_time) VALUES ($1, 7, '9', 'create', 1)", []any{3}, false},
		{"audit event without time", "INSERT INTO finance_audit_event (event_id, uid, entity_type, entity_id, action) VALUES ($1, 7, 'goal', '9', 'create')", []any{4}, false},
	}

	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		if _, err := Up(context.Background(), db, databaseType); err != nil {
			t.Fatal(err)
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := db.Exec(tc.query, tc.args...)
				if tc.ok && err != nil {
					t.Fatalf("want accepted, got %v", err)
				}
				if !tc.ok && err == nil {
					t.Fatal("want rejected, got accepted")
				}
			})
		}
	})
}

func TestNewProviderRejectsMySQL(t *testing.T) {
	if _, err := NewProvider(nil, settings.MySqlDbType, Files()); err == nil {
		t.Fatal("want error for mysql")
	}
}

var (
	fileNamePattern = regexp.MustCompile(`^\d{14}_(accounts|audit|cards|installments|bills|limits|goals|savings|schedules|loginevents|idempotency|categoryrepair|trips|company|tour|achievements|loans|reserve|investments)_[a-z0-9_]+\.sql$`)
	destructiveUp   = regexp.MustCompile(`(?i)\b(DROP|RENAME|TRUNCATE|DELETE\s+FROM)\b|ALTER\s+TABLE\s+\S+\s+ALTER\b`)
	allowMarker     = regexp.MustCompile(`-- finance:allow-destructive ADR-\d{4}`)
	addColumn       = regexp.MustCompile(`(?is)^\s*ALTER\s+TABLE\s+\S+\s+ADD\b`)
	notNull         = regexp.MustCompile(`(?i)\bNOT\s+NULL\b`)
	hasDefault      = regexp.MustCompile(`(?i)\bDEFAULT\b`)
)

// TestMigrationFilesAreAdditive enforces the rule of ADR-0003: an Up section only adds.
// Removing something needs its own ADR, cited on the line "-- finance:allow-destructive ADR-NNNN".
func TestMigrationFilesAreAdditive(t *testing.T) {
	files, err := fs.Glob(Files(), "*.sql")
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Fatal("no migration files embedded")
	}

	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			content, err := fs.ReadFile(Files(), name)
			if err != nil {
				t.Fatal(err)
			}

			if err := checkMigrationFile(name, string(content)); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestCheckMigrationFileCatchesBadFiles(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		content string
		ok      bool
	}{
		{"add column", "20270101000000_goals_add_note.sql", "-- +goose Up\nALTER TABLE finance_goal ADD COLUMN note VARCHAR(255) NOT NULL DEFAULT '';\n-- +goose Down\nALTER TABLE finance_goal DROP COLUMN note;\n", true},
		{"add NOT NULL column without default", "20270101000000_goals_add_note.sql", "-- +goose Up\nALTER TABLE finance_goal ADD COLUMN note VARCHAR(255) NOT NULL;\n-- +goose Down\nALTER TABLE finance_goal DROP COLUMN note;\n", false},
		{"add NOT NULL column without COLUMN keyword", "20270101000000_goals_add_note.sql", "-- +goose Up\nalter table finance_goal add note varchar(255)\n    not null;\n-- +goose Down\nALTER TABLE finance_goal DROP COLUMN note;\n", false},
		{"add nullable column", "20270101000000_goals_add_note.sql", "-- +goose Up\nALTER TABLE finance_goal ADD COLUMN note VARCHAR(255);\n-- +goose Down\nALTER TABLE finance_goal DROP COLUMN note;\n", true},
		{"add NOT NULL column with ADR", "20270101000000_goals_add_note.sql", "-- finance:allow-destructive ADR-0009\n-- +goose Up\nALTER TABLE finance_goal ADD COLUMN note VARCHAR(255) NOT NULL;\n-- +goose Down\nALTER TABLE finance_goal DROP COLUMN note;\n", true},
		{"NOT NULL in a new table is fine", "20270101000000_goals_new.sql", "-- +goose Up\nCREATE TABLE finance_x (id BIGINT NOT NULL PRIMARY KEY);\n-- +goose Down\nDROP TABLE finance_x;\n", true},
		{"drop column in up", "20270101000000_goals_drop_note.sql", "-- +goose Up\nALTER TABLE finance_goal DROP COLUMN note;\n-- +goose Down\nSELECT 1;\n", false},
		{"drop with ADR", "20270101000000_goals_drop_note.sql", "-- finance:allow-destructive ADR-0009\n-- +goose Up\nALTER TABLE finance_goal DROP COLUMN note;\n-- +goose Down\nSELECT 1;\n", true},
		{"rename table", "20270101000000_goals_rename.sql", "-- +goose Up\nALTER TABLE finance_goal RENAME TO finance_target;\n-- +goose Down\nSELECT 1;\n", false},
		{"delete rows", "20270101000000_goals_cleanup.sql", "-- +goose Up\nDELETE FROM finance_goal;\n-- +goose Down\nSELECT 1;\n", false},
		{"word drop only in comment", "20270101000000_goals_note.sql", "-- +goose Up\n-- never drop this\nCREATE INDEX idx_x ON finance_goal (uid);\n-- +goose Down\nDROP INDEX idx_x;\n", true},
		{"missing down", "20270101000000_goals_x.sql", "-- +goose Up\nCREATE INDEX idx_x ON finance_goal (uid);\n", false},
		{"unknown module", "20270101000000_crypto_x.sql", "-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 1;\n", false},
		{"no timestamp", "1_goals_x.sql", "-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 1;\n", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkMigrationFile(tc.file, tc.content)
			if tc.ok && err != nil {
				t.Fatalf("want ok, got %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("want error, got ok")
			}
		})
	}
}

func checkMigrationFile(name, text string) error {
	if !fileNamePattern.MatchString(name) {
		return fmt.Errorf("%s: name must be <YYYYMMDDHHMMSS>_<module>_<description>.sql", name)
	}

	upIndex := strings.Index(text, "-- +goose Up")
	downIndex := strings.Index(text, "-- +goose Down")

	if upIndex < 0 || downIndex < upIndex {
		return fmt.Errorf("%s: needs a '-- +goose Up' section followed by a '-- +goose Down' section", name)
	}

	if strings.TrimSpace(stripComments(text[downIndex+len("-- +goose Down"):])) == "" {
		return fmt.Errorf("%s: Down section is empty", name)
	}

	if destructiveUp.MatchString(stripComments(text[upIndex:downIndex])) && !allowMarker.MatchString(text) {
		return fmt.Errorf("%s: Up section removes or renames something; that needs its own ADR (see ADR-0003)", name)
	}

	if !allowMarker.MatchString(text) {
		for _, statement := range strings.Split(stripComments(text[upIndex:downIndex]), ";") {
			if addColumn.MatchString(statement) && notNull.MatchString(statement) && !hasDefault.MatchString(statement) {
				return fmt.Errorf("%s: a NOT NULL column added in Up needs a DEFAULT, or existing rows break the deploy (see ADR-0003)", name)
			}
		}
	}

	return nil
}

func stripComments(sqlText string) string {
	var b strings.Builder

	for _, line := range strings.Split(sqlText, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

// TestAccountOnlyGoalContributionsAreNotUnique checks the partial unique index of ADR-0007:
// contributions without a transaction (transaction_id = 0) can repeat, real transactions cannot.
func TestAccountOnlyGoalContributionsAreNotUnique(t *testing.T) {
	insert := "INSERT INTO finance_goal_contribution (contribution_id, uid, goal_id, transaction_id, account_id, amount) VALUES ($1, 7, 400, $2, 11, 5000)"

	forEachDatabase(t, func(t *testing.T, db *sql.DB, databaseType string) {
		if _, err := Up(context.Background(), db, databaseType); err != nil {
			t.Fatal(err)
		}

		for id := 1; id <= 2; id++ {
			if _, err := db.Exec(insert, id, 0); err != nil {
				t.Fatalf("account-only insert %d: %v", id, err)
			}
		}

		if _, err := db.Exec(insert, 3, 900); err != nil {
			t.Fatalf("first transaction insert: %v", err)
		}
		if _, err := db.Exec(insert, 4, 900); err == nil {
			t.Fatal("same transaction counted twice")
		}
	})
}
