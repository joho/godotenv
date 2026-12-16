package godotenv

import (
	"os"
	"path/filepath"
	"testing"
)

// Load, Overload and Read all document that they return early on the first
// file that fails, but nothing tested more than one file, so the early return
// was free to go: flipping any of those guards still returned the error, just
// from the last file instead of the first, and a later good file silently
// papered over an earlier broken one.
func TestLoadStopsAtTheFirstBadFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.env")
	good := filepath.Join(dir, "good.env")
	if err := os.WriteFile(bad, []byte("BROKEN=\"unterminated\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(good, []byte("GODOTENV_AFTER_BAD=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Load(bad, good); err == nil {
		t.Fatal("Load returned no error for a broken first file")
	}
	if _, ok := os.LookupEnv("GODOTENV_AFTER_BAD"); ok {
		t.Fatal("Load went on to the second file after the first one failed")
	}

	if err := Overload(bad, good); err == nil {
		t.Fatal("Overload returned no error for a broken first file")
	}
	if _, ok := os.LookupEnv("GODOTENV_AFTER_BAD"); ok {
		t.Fatal("Overload went on to the second file after the first one failed")
	}

	env, err := Read(bad, good)
	if err == nil {
		t.Fatal("Read returned no error for a broken first file")
	}
	if _, ok := env["GODOTENV_AFTER_BAD"]; ok {
		t.Fatal("Read merged the second file after the first one failed")
	}
}

// Exec and Write had the same shape: a guard that reports the failure, with no
// test reaching it.
func TestExecAndWriteReportFailures(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.env")
	if err := os.WriteFile(bad, []byte("BROKEN=\"unterminated\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Exec([]string{bad}, "true", nil, false); err == nil {
		t.Fatal("Exec ran the command after loading a broken file")
	}

	err := Write(map[string]string{"A": "1"}, filepath.Join(dir, "missing", "out.env"))
	if err == nil {
		t.Fatal("Write reported success for a path in a directory that does not exist")
	}
}
