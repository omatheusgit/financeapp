package userdata

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

func TestEveryFinanceTableIsClassified(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "migrations", "sql", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}

	created := regexp.MustCompile(`CREATE TABLE (?:IF NOT EXISTS )?(finance_\w+)`)
	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		for _, match := range created.FindAllStringSubmatch(string(sql), -1) {
			if table := match[1]; !slices.Contains(tables, table) && !slices.Contains(keptTables, table) {
				t.Errorf("%s: add %s to tables or keptTables in pkg/finance/userdata", filepath.Base(file), table)
			}
		}
	}
}
