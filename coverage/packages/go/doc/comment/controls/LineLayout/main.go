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
	dir, err := os.MkdirTemp("", "golean-line-layout-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "cases")
	if err := os.WriteFile(cases, []byte("1 9 120 32 9\n1 59\n0\n1\n"), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/go/doc/comment/line-layout/testdata/line_layout_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	sourceDir := filepath.Join(goroot, "src", "go", "doc", "comment")
	virtualFixture := filepath.Join(sourceDir, "golean_line_layout_control_test.go")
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
			"-run", "^TestGoLeanLineLayout$", "go/doc/comment")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_COMMENT_LAYOUT_CASES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanLineLayout") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	mutations := []struct {
		file, original, replacement, witness string
	}{
		{"parse.go", "(line[0] == ' ' || line[0] == '\\t')", "line[0] == ' '",
			"indented(09782009) = false, want true"},
		{"parse.go", "i < len(s) && (s[i] == ' ' || s[i] == '\\t')", "i < len(s) && s[i] == ' '",
			"leadingSpace(09782009) = , want 09"},
		{"text.go", "(data[len(data)-n-1] == ' ' || data[len(data)-n-1] == '\\t')", "data[len(data)-n-1] == ' '",
			"writeNL(09782009) = 097820090a, want 09780a"},
		{"text.go", "case '.', ',', ':', ';':", "case '.', ',', ':':",
			"wrapPenalty(3b) = 64, want 0"},
	}
	for i, mutation := range mutations {
		source := filepath.Join(sourceDir, mutation.file)
		original, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if strings.Count(string(original), mutation.original) != 1 {
			return fmt.Errorf("expected exactly one matching line-layout implementation in %s", source)
		}
		mutant := filepath.Join(dir, fmt.Sprintf("mutant-%d.go", i))
		data := strings.Replace(string(original), mutation.original, mutation.replacement, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := check(mutation.witness); err != nil {
			return err
		}
		delete(replacements, source)
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all four line-layout profiles and the fixture rejected all four mutants")
	return nil
}
