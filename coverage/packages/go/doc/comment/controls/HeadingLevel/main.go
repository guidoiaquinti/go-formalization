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
	dir, err := os.MkdirTemp("", "golean-heading-level-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	levels := filepath.Join(dir, "levels")
	if err := os.WriteFile(levels, []byte("-1\n0\n1\n4\n"), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/go/doc/comment/heading-level/testdata/heading_level_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "go", "doc", "comment", "print.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_heading_level_control_test.go")
	if _, err := os.Lstat(virtualFixture); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualFixture, err)
	}
	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	replacements := map[string]string{virtualFixture: fixture}
	overlay := filepath.Join(dir, "overlay.json")
	check := func(witness string) error {
		data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			return err
		}
		command := exec.Command(goTool, "test", "-count=1", "-overlay", overlay,
			"-run", "^TestGoLeanPrinterHeadingLevel$", "go/doc/comment")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_COMMENT_HEADING_LEVELS="+levels, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanPrinterHeadingLevel") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	const method = "if p.HeadingLevel <= 0 {\n\t\treturn 3\n\t}\n\treturn p.HeadingLevel"
	if strings.Count(string(original), method) != 1 {
		return fmt.Errorf("expected exactly one matching headingLevel implementation in %s", source)
	}
	mutations := []struct {
		replacement string
		witness     string
	}{
		{strings.Replace(method, "<=", "<", 1), "heading level 0: Go returned 0, want 3"},
		{strings.Replace(method, "return p.HeadingLevel", "return 3", 1), "heading level 1: Go returned 3, want 1"},
	}
	for i, mutation := range mutations {
		mutant := filepath.Join(dir, fmt.Sprintf("mutant-%d.go", i))
		data := strings.Replace(string(original), method, mutation.replacement, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := check(mutation.witness); err != nil {
			return err
		}
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all four heading-level cases and the fixture rejected both mutants")
	return nil
}
