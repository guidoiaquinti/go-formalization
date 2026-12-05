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

const rows = "i _Local\t0 _Local\n" +
	"p x l s q _T i _pkg\t1 _T\n" +
	"q _T p i _pkg\t0 _\n" +
	"q _ i _pkg\t1 _\n" +
	"f\t0 _\n"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-base-type-name-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cases := filepath.Join(dir, "cases")
	if err := os.WriteFile(cases, []byte(rows), 0600); err != nil {
		return err
	}
	fixture, err := filepath.Abs("difftest/go/doc/base-type-name/testdata/base_type_name_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "go", "doc", "reader.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	virtualFixture := filepath.Join(filepath.Dir(source), "golean_base_type_name_control_test.go")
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
			"-run", "^TestGoLeanBaseTypeName$", "go/doc")
		command.Env = append(os.Environ(),
			"GOLEAN_DOC_BASE_TYPE_CASES="+cases, "GOTOOLCHAIN=local",
			"GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=",
			"CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanBaseTypeName") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	mutations := []struct {
		original    string
		replacement string
		witness     string
	}{
		{
			"case *ast.IndexListExpr:\n\t\treturn baseTypeName(t.X)",
			"case *ast.IndexListExpr:\n\t\treturn \"\", false",
			`p x l s q _T i _pkg: Go returned "0 _", want "1 _T"`,
		},
		{
			"case *ast.SelectorExpr:\n\t\tif _, ok := t.X.(*ast.Ident); ok {",
			"case *ast.SelectorExpr:\n\t\tif _, ok := t.X.(*ast.ParenExpr); ok {\n\t\t\treturn t.Sel.Name, true\n\t\t}\n\t\tif _, ok := t.X.(*ast.Ident); ok {",
			`q _T p i _pkg: Go returned "1 _T", want "0 _"`,
		},
	}
	for i, mutation := range mutations {
		if strings.Count(string(original), mutation.original) != 1 {
			return fmt.Errorf("expected exactly one matching baseTypeName branch in %s", source)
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
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all five base type name cases and the fixture rejected both mutants")
	return nil
}
