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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const fixture = "difftest/go/doc/comment/md-printer-text/review/md_printer_text_test.go.txt"
const testName = "TestGoLeanMDPrinterTextReview"

func run() error {
	if err := check.TestInPackage("go/doc/comment", testName, fixture); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "golean-md-printer-text-mutants-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(runtime.GOROOT(), "src", "go", "doc", "comment", "markdown.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	absoluteFixture, err := filepath.Abs(fixture)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_md_printer_text_review_test.go")
	if _, err := os.Lstat(virtualFixture); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualFixture, err)
	}
	mutantPath := filepath.Join(dir, "mutant.go")
	overlay := filepath.Join(dir, "overlay.json")
	mapping := struct{ Replace map[string]string }{map[string]string{source: mutantPath, virtualFixture: absoluteFixture}}
	data, err := json.Marshal(mapping)
	if err != nil {
		return err
	}
	if err := os.WriteFile(overlay, data, 0600); err != nil {
		return err
	}
	goTool := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	for _, mutant := range []struct {
		original, replacement, witness, failure string
	}{
		{"(line[i] == '.' || line[i] == ')')", "(line[i] == '.')",
			"ordered_parenthesis", "got \"prefix:12) item\""},
		{"line := bytes.TrimSpace(p.raw.Bytes())", "line := p.raw.Bytes()",
			"trim_before_marker", "got \"prefix:\\u2003+ item\\u00a0\""},
		{"p.raw.Reset()", "/* keep scratch */",
			"scratch_reset_and_alias", "got \"discarded 12) item discarded 12) item\""},
	} {
		if strings.Count(string(original), mutant.original) != 1 {
			return fmt.Errorf("expected exactly one occurrence of %q", mutant.original)
		}
		modified := strings.Replace(string(original), mutant.original, mutant.replacement, 1)
		if err := os.WriteFile(mutantPath, []byte(modified), 0600); err != nil {
			return err
		}
		subtest := testName + "/" + mutant.witness
		command := exec.Command(goTool, "test", "-count=1", "-overlay", overlay,
			"-run", "^"+testName+"$/^"+mutant.witness+"$", "go/doc/comment")
		command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off",
			"GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if err == nil || !strings.Contains(string(output), "--- FAIL: "+subtest) ||
			!strings.Contains(string(output), mutant.failure) {
			return fmt.Errorf("expected %s to reject mutant with %q, got %v\n%s", subtest, mutant.failure, err, output)
		}
		fmt.Printf("%s rejected mutant (%s)\n", subtest, mutant.failure)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
