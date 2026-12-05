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

const fixture = "difftest/go/doc/comment/printer-markdown/review/printer_markdown_test.go.txt"
const testName = "TestGoLeanPrinterMarkdownReview"

func run() error {
	if err := check.TestInPackage("go/doc/comment", testName, fixture); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "golean-printer-markdown-mutants-")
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
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_printer_markdown_review_test.go")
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
		{`strings.Repeat("#", p.headingLevel())`, `strings.Repeat("#", p.headingLevel()-1)`,
			"default_level", "got \"## Title\\n\""},
		{"for i, x := range d.Content {\n\t\tif i > 0 {", "for i, x := range d.Content {\n\t\tif i >= 0 {",
			"custom_level", "got \"\\nfirst\\n\\n##### Title {#guide}\\n\""},
		{"for i, x := range d.Content {\n\t\tif i > 0 {", "for i, x := range d.Content {\n\t\tif i > 0 && out.Len() != 0 {",
			"separator_after_empty_first_block", "got \"body\\n\""},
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
