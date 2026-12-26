package referencecases

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Case 9 — "Restauração do backup: mesmos totais em um banco vazio."
// The fictitious month is entered in a SQLite instance, saved with scripts/backup/backup.sh,
// the data folder is wiped, and scripts/backup/restore.sh brings it back. The restored
// database must show the same spreadsheet totals as case 10.
func TestCase09RestoreGivesTheSameTotalsOnAnEmptyDatabase(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is required to run the backup scripts")
	}
	_, sqliteErr := exec.LookPath("sqlite3")
	_, pythonErr := exec.LookPath("python3")
	if sqliteErr != nil && pythonErr != nil {
		t.Skip("the backup scripts need sqlite3 or python3")
	}

	scripts, err := filepath.Abs(filepath.Join("..", "..", "..", "scripts", "backup"))
	if err != nil {
		t.Fatal(err)
	}

	appDir := t.TempDir()
	dataDir := filepath.Join(appDir, "data")
	for _, d := range []string{dataDir, filepath.Join(appDir, "storage"), filepath.Join(appDir, "conf")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(appDir, "conf", "ezbookkeeping.ini"), []byte("[database]\ntype = sqlite3\ndb_path = data/ezbookkeeping.db\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "ezbookkeeping.db")

	m := loadReferenceMonth(t)
	b := newBase(t, dbPath)
	l := m.load(t, b, "caso09")
	m.check(t, b, l)
	b.close()

	env := append(os.Environ(),
		"BACKUP_MODE=local",
		"BACKUP_APP_DIR="+appDir,
		"BACKUP_DIR="+filepath.Join(t.TempDir(), "backups"),
		"BACKUP_AGE_RECIPIENT=", "BACKUP_AGE_RECIPIENTS_FILE=", "BACKUP_AGE_IDENTITY=",
	)
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(filepath.Join(scripts, name), args...)
		cmd.Env = env
		out, err := cmd.Output()
		if err != nil {
			stderr := ""
			if ee, ok := err.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			}
			t.Fatalf("%s: %v\n%s%s", name, err, out, stderr)
		}
		return strings.TrimSpace(string(out))
	}

	archive := run("backup.sh")
	if _, err := os.Stat(archive); err != nil {
		t.Fatalf("backup.sh printed %q, not an archive: %v", archive, err)
	}

	// Disaster: the whole data folder is gone.
	if err := os.RemoveAll(dataDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// --force: the data folder is a temporary one, so another local server does not matter.
	run("restore.sh", "--force", archive)

	restored := newBase(t, dbPath)
	m.check(t, restored, l)
}
