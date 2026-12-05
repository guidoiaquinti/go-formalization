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
	dir, err := os.MkdirTemp("", "golean-is-blank-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "cases")
	if err := os.WriteFile(cases, []byte("0\n0 10\n0 32\n0 13 10\n0 255\n"), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/go/doc/comment/is-blank/testdata/is_blank_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "go", "doc", "comment", "parse.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_is_blank_control_test.go")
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
			"-run", "^TestGoLeanIsBlank$", "go/doc/comment")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_COMMENT_IS_BLANK_CASES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanIsBlank") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	const originalPredicate = `return len(s) == 0 || (len(s) == 1 && s[0] == '\n')`
	if strings.Count(string(original), originalPredicate) != 1 {
		return fmt.Errorf("expected exactly one matching isBlank implementation in %s", source)
	}
	mutant := filepath.Join(dir, "mutant.go")
	data := strings.Replace(string(original), originalPredicate, `return strings.TrimSpace(s) == ""`, 1)
	if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
		return err
	}
	replacements[source] = mutant
	const witness = `isBlank(" ") = true, want false`
	if err := check(witness); err != nil {
		return err
	}
	fmt.Printf("Go passed all five controls and the fixture rejected the whitespace-trimming mutant: %s\n", witness)
	return nil
}
