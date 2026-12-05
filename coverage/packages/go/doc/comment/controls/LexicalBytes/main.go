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
	dir, err := os.MkdirTemp("", "golean-lexical-bytes-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "cases")
	const rows = "0 1 97 97 98\n0 2 195 169 195 170\n0 3 0 255 1 0 255 2\n0 0 97\n1 48\n1 95\n1 64\n1 128\n"
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/go/doc/comment/lexical-bytes/testdata/lexical_bytes_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "go", "doc", "comment", "parse.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_lexical_bytes_control_test.go")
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
			"-run", "^TestGoLeanLexicalBytes$", "go/doc/comment")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_COMMENT_LEXICAL_BYTES_CASES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanLexicalBytes") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	mutations := []struct {
		before, after, witness string
	}{
		{
			"i < len(a) && i < len(b) && a[i] == b[i]",
			"i+1 < len(a) && i < len(b) && a[i] == b[i]",
			"commonPrefix(\"a\", \"ab\") = \"\", want \"a\"",
		},
		{
			"1<<'_'\n\n\treturn ((uint64(1)<<c)",
			"0\n\n\treturn ((uint64(1)<<c)",
			"isIdentASCII(95) = false, want true",
		},
	}
	mutant := filepath.Join(dir, "mutant.go")
	for _, m := range mutations {
		if strings.Count(string(original), m.before) != 1 {
			return fmt.Errorf("expected exactly one matching operation in %s: %q", source, m.before)
		}
		data := strings.Replace(string(original), m.before, m.after, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := check(m.witness); err != nil {
			return err
		}
		fmt.Println(m.witness)
	}
	fmt.Println("Go passed all eight controls; both mutations failed at the expected input")
	return nil
}
