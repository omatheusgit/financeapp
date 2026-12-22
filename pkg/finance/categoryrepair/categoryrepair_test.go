package categoryrepair

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func TestRunRepairsOnlyDefaultCategoriesOnce(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	exec := func(query string, args ...any) {
		t.Helper()

		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}

	exec("CREATE TABLE finance_data_repair (name VARCHAR(64) PRIMARY KEY, applied_unix_time BIGINT)")
	exec("CREATE TABLE transaction_category (category_id INTEGER PRIMARY KEY, parent_category_id INTEGER, type INTEGER, name TEXT, icon INTEGER, color TEXT, icon_type INTEGER, deleted BOOLEAN, updated_unix_time INTEGER)")

	cases := []struct {
		id, parent int
		name       string
		icon       int
		color      string
		wantIcon   int
		wantColor  string
	}{
		{1, 0, "alimentacao", 1, "000000", 1, "0b7a8f"},         // preset name, typed
		{2, 0, "Alimentação", 1, "ff6b22", 1, "ff6b22"},         // chosen on purpose
		{3, 0, "Xyzzy", 1, "000000", 561, "8e8e93"},             // unknown primary
		{4, 3, "Geral", 1, "000000", 561, "8e8e93"},             // inherits repaired parent
		{5, 2, "Geral", 1, "000000", 1, "ff6b22"},               // inherits chosen parent
		{6, 0, "Outra com ícone", 200, "000000", 200, "000000"}, // not the default icon
		{7, 0, "Refeição minha", 1, "ff0000", 1, "ff0000"},      // food with a chosen color
		{9, 0, "Mercado", 1, "607d8b", 5102, "0b7a8f"},          // first test data load
		{10, 0, "DAS", 1, "607d8b", 950, "455a64"},              // name only the seed has
	}

	for _, c := range cases {
		exec("INSERT INTO transaction_category VALUES ($1, $2, 2, $3, $4, $5, 0, $6, 0)", c.id, c.parent, c.name, c.icon, c.color, false)
	}

	changed, err := Run(context.Background(), db, time.Unix(1000, 0))
	if err != nil {
		t.Fatal(err)
	}

	if changed != 6 {
		t.Errorf("changed %d categories, want 6", changed)
	}

	for _, c := range cases {
		var icon int
		var color string

		if err := db.QueryRow("SELECT icon, color FROM transaction_category WHERE category_id = $1", c.id).Scan(&icon, &color); err != nil {
			t.Fatal(err)
		}

		if icon != c.wantIcon || color != c.wantColor {
			t.Errorf("category %d %q = (%d, %s), want (%d, %s)", c.id, c.name, icon, color, c.wantIcon, c.wantColor)
		}
	}

	// A category created by hand with the defaults after the repair is left alone.
	exec("INSERT INTO transaction_category VALUES (8, 0, 2, 'Depois', 1, '000000', 0, $1, 0)", false)

	if changed, err := Run(context.Background(), db, time.Unix(2000, 0)); err != nil || changed != 0 {
		t.Errorf("second run = (%d, %v), want (0, nil)", changed, err)
	}
}

func TestRecolorRunMovesOldColorsOnce(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	for _, query := range []string{
		"CREATE TABLE finance_data_repair (name VARCHAR(64) PRIMARY KEY, applied_unix_time BIGINT)",
		"CREATE TABLE transaction_category (category_id INTEGER PRIMARY KEY, parent_category_id INTEGER, type INTEGER, name TEXT, icon INTEGER, color TEXT, icon_type INTEGER, deleted BOOLEAN, updated_unix_time INTEGER)",
		"INSERT INTO transaction_category VALUES (1, 0, 2, 'Moradia', 200, '673ab7', 0, 0, 0)",
		"INSERT INTO transaction_category VALUES (2, 0, 2, 'Minha', 200, '9c27b0', 0, 0, 0)",
		"INSERT INTO transaction_category VALUES (3, 0, 2, 'Escolhida', 200, '123456', 0, 0, 0)",
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}

	changed, err := RecolorRun(context.Background(), db, time.Unix(1000, 0))
	if err != nil || changed != 2 {
		t.Fatalf("first run = (%d, %v), want (2, nil)", changed, err)
	}

	for id, want := range map[int]string{1: "3d5a6c", 2: "3d5a6c", 3: "123456"} {
		var color string

		if err := db.QueryRow("SELECT color FROM transaction_category WHERE category_id = $1", id).Scan(&color); err != nil {
			t.Fatal(err)
		}

		if color != want {
			t.Errorf("category %d color = %s, want %s", id, color, want)
		}
	}

	if changed, err := RecolorRun(context.Background(), db, time.Unix(2000, 0)); err != nil || changed != 0 {
		t.Errorf("second run = (%d, %v), want (0, nil)", changed, err)
	}
}
