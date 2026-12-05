package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed truth_control_test.go.txt
var fixture []byte

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-template-truth-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	goroot := runtime.GOROOT()
	source := filepath.Join(goroot, "src", "text", "template", "exec.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	testFile := filepath.Join(dir, "truth_control_test.go")
	if err := os.WriteFile(testFile, fixture, 0600); err != nil {
		return err
	}
	virtualTest := filepath.Join(filepath.Dir(source), "golean_truth_control_test.go")
	if _, err := os.Lstat(virtualTest); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualTest, err)
	}
	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	replacements := map[string]string{virtualTest: testFile}
	overlay := filepath.Join(dir, "overlay.json")
	test := func(witness string) error {
		data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			return err
		}
		command := exec.Command(goTool, "test", "-count=1", "-overlay", overlay,
			"-run", "^TestGoLeanTruthControl$", "text/template")
		command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off",
			"GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0",
			"GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanTruthControl") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := test(""); err != nil {
		return err
	}
	for _, mutation := range []struct {
		before, after, witness string
	}{
		{"return isTrue(reflect.ValueOf(val))", "return isTrue(reflect.ValueOf(&val).Elem())",
			"public false payload: got (true,true), want (false,true)"},
		{"truth = true // Struct values are always true.", "truth = false",
			"private empty struct: got (false,true), want (true,true)"},
	} {
		if strings.Count(string(original), mutation.before) != 1 {
			return fmt.Errorf("expected one instance of %q in %s", mutation.before, source)
		}
		mutant := filepath.Join(dir, "mutant.go")
		data := strings.Replace(string(original), mutation.before, mutation.after, 1)
		if err := os.WriteFile(mutant, []byte(data), 0600); err != nil {
			return err
		}
		replacements[source] = mutant
		if err := test(mutation.witness); err != nil {
			return err
		}
		fmt.Println(mutation.witness)
	}
	fmt.Println("Go passed all eight truth controls and the fixture rejected both mutants")
	return nil
}
