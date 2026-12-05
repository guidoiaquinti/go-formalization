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
	dir, err := os.MkdirTemp("", "golean-template-rune-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "runes")
	const rows = "32 true false\n9 true false\n13 true false\n10 true false\n11 false false\n160 false false\n95 false true\n178 false false\n1632 false true\n66560 false true\n55296 false false\n-1 false false\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/text/template/parse/rune-classification/testdata/classification_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "text", "template", "parse", "lex.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_rune_classification_control_test.go")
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
			"-run", "^TestGoLeanRuneClassification$", "text/template/parse")
		command.Env = append(os.Environ(),
			"GOLEAN_TEMPLATE_PARSE_RUNES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanRuneClassification") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}

	mutations := []struct {
		original, replacement, witness string
	}{
		{
			"return r == ' ' || r == '\\t' || r == '\\r' || r == '\\n'",
			"return unicode.IsSpace(r)",
			"isSpace(11) = true, want false",
		},
		{
			"return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)",
			"return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)",
			"isAlphaNumeric(178) = true, want false",
		},
	}
	mutant := filepath.Join(dir, "mutant.go")
	for _, mutation := range mutations {
		if strings.Count(string(original), mutation.original) != 1 {
			return fmt.Errorf("expected exactly one matching predicate in %s: %q", source, mutation.original)
		}
		data := strings.Replace(string(original), mutation.original, mutation.replacement, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := check(mutation.witness); err != nil {
			return err
		}
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all 12 rune cases and the fixture rejected both mutants")
	return nil
}
