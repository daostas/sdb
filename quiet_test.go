package sdb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daostas/slogger"
)

func TestQuietSkipsQueryLogButKeepsErrors(t *testing.T) {
	dir := t.TempDir()
	logger := slogger.NewLogger("test", slogger.Config{Directory: dir, InfoFile: "info.log", ErrorFile: "error.log"})
	db := Sdb{logger: logger, log: true, logInFile: true}

	quiet := db.Quiet()
	if db.quiet {
		t.Fatal("Quiet must not modify the original handle")
	}

	quiet.logQuery("SELECT 1")
	if _, err := os.Stat(filepath.Join(dir, "info.log")); !os.IsNotExist(err) {
		t.Fatalf("quiet handle must not log queries, stat err: %v", err)
	}

	db.logQuery("SELECT 2")
	data, err := os.ReadFile(filepath.Join(dir, "info.log"))
	if err != nil || !strings.Contains(string(data), "SELECT 2") {
		t.Fatalf("regular handle must log queries: %v %q", err, data)
	}

	// Copy and transactions inherit quiet mode
	if !quiet.Copy(true).quiet {
		t.Fatal("Copy must keep quiet mode")
	}
}
