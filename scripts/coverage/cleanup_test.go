package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDifferentialCleanup(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("TMP", root)
	t.Setenv("TEMP", root)
	fixture := filepath.Join(root, "driver.go")
	if err := os.WriteFile(fixture, []byte(`package main
import "os"
func main() {
	f, err := os.CreateTemp("", "fixture-")
	if err != nil { panic(err) }
	if err := f.Close(); err != nil { panic(err) }
	if len(os.Args) > 1 { os.Exit(42) }
}
`), 0600); err != nil {
		t.Fatal(err)
	}
	version := strings.TrimPrefix(runtime.Version(), "go")
	err := runDifferentials(t.Context(), version, "", [][]string{{"run", fixture}, {"run", fixture, "fail"}})
	if err == nil || !strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("expected failed driver, got %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "driver.go" {
		t.Fatalf("temporary output remained: %v", entries)
	}
}
