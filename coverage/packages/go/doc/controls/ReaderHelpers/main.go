package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-doc-reader-helper-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "cases")
	const rows = "0 0 x09780979\tbytes 120 32 121\n" +
		"0 0 x780a79\tbytes 120 10 121\n" +
		"0 0 xff200d\tbytes 255\n" +
		"1 0 x696e74\ttrue\n" +
		"1 1 x696e74\tfalse\n" +
		"1 2 x696e74\ttrue\n" +
		"1 3 x696e74\ttrue\n" +
		"1 0 x6c656e\tfalse\n" +
		"2 0 xc389\ttrue\n" +
		"2 0 xc785\tfalse\n" +
		"2 1 x78\ttrue\n" +
		"2 2 x78\tfalse\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}

	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "go", "doc", "reader.go")
	fixture, err := filepath.Abs("difftest/go/doc/reader-helpers/testdata/reader_helpers_test.go")
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_reader_helpers_control_test.go")
	if _, err := os.Lstat(virtualFixture); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualFixture, err)
	}

	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	overlay := filepath.Join(dir, "overlay.json")
	replacements := map[string]string{virtualFixture: fixture}
	check := func(witnessRow, got, want string) error {
		data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			return err
		}
		command := exec.Command(goTool, "test", "-count=1", "-overlay", overlay,
			"-run", "^TestGoLeanReaderHelpers$", "go/doc")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_READER_HELPER_CASES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witnessRow == "" && err == nil {
			return nil
		}
		witness := fmt.Sprintf("%s\t%s: Go returned %q, want %q", witnessRow, want, got, want)
		if witnessRow != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanReaderHelpers") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected row %q with result %q instead of %q, got %v\n%s",
			witnessRow, got, want, err, output)
	}
	if err := check("", "", ""); err != nil {
		return err
	}

	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	mutants := []struct {
		name, original, replacement string
		row, got, want              string
	}{
		{"clean", "if q == '\\r' || q == '\\t' {", "if q == '\\r' {",
			"0 0 x09780979", "bytes 9 120 9 121", "bytes 120 32 121"},
		{"reader.isPredeclared", "return predeclaredTypes[n] && r.types[n] == nil", "return predeclaredTypes[n]",
			"1 1 x696e74", "true", "false"},
		{"reader.isVisible", "return r.mode&AllDecls != 0 || token.IsExported(name)", "return r.mode != 0 || token.IsExported(name)",
			"2 2 x78", "true", "false"},
	}
	mutantPath := filepath.Join(dir, "mutant.go")
	for _, mutant := range mutants {
		if strings.Count(string(original), mutant.original) != 1 {
			return fmt.Errorf("%s: expected exactly one matching source fragment", mutant.name)
		}
		mutated := strings.Replace(string(original), mutant.original, mutant.replacement, 1)
		if err := os.WriteFile(mutantPath, []byte(mutated), 0600); err != nil {
			return err
		}
		replacements[source] = mutantPath
		if err := check(mutant.row, mutant.got, mutant.want); err != nil {
			return fmt.Errorf("%s mutation: %w", mutant.name, err)
		}
		fmt.Printf("%s mutant: row %s produced %q instead of %q\n", mutant.name, mutant.row, mutant.got, mutant.want)
	}
	fmt.Println("Go passed all 12 reader helper controls and the fixture rejected all three mutants")
	return nil
}
