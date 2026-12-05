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

//go:embed diagnostics_test.go.txt
var fixture []byte

type mutation struct {
	method, test, before, after string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	mutations := []mutation{
		{"badArgNum", "BadArgNum", "p.buf.writeString(badIndexString)", "p.buf.writeString(missingString)"},
		{"missingArg", "MissingArg", "p.buf.writeString(missingString)", "p.buf.writeString(badIndexString)"},
		{"unknownType", "UnknownType", "p.buf.writeString(v.Type().String())", "p.buf.writeString(nilAngleString)"},
		{"badVerb", "BadVerb", "case arg != nil:", "case arg != nil && !value.IsValid():"},
		{"catchPanic", "CatchPanic", "panic(err)", "return"},
	}
	tmp, err := os.MkdirTemp("", "golean-fmt-diagnostics-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	goroot := runtime.GOROOT()
	goBinary := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goBinary += ".exe"
	}
	source := filepath.Join(goroot, "src", "fmt", "print.go")
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	fixturePath := filepath.Join(tmp, "diagnostics_test.go")
	if err := os.WriteFile(fixturePath, fixture, 0600); err != nil {
		return err
	}
	fixtureVirtual := filepath.Join(filepath.Dir(source), "golean_diagnostics_control_test.go")
	if _, err := os.Lstat(fixtureVirtual); !os.IsNotExist(err) {
		return fmt.Errorf("overlay fixture already exists or could not be checked: %s (%v)", fixtureVirtual, err)
	}
	exportPath, err := filepath.Abs("difftest/fmt/argument-diagnostics/testdata/export_test.go")
	if err != nil {
		return err
	}
	exportVirtual := filepath.Join(filepath.Dir(source), "golean_diagnostics_control_export_test.go")
	if _, err := os.Lstat(exportVirtual); !os.IsNotExist(err) {
		return fmt.Errorf("overlay export already exists or could not be checked: %s (%v)", exportVirtual, err)
	}
	replacements := map[string]string{fixtureVirtual: fixturePath, exportVirtual: exportPath}
	overlayPath := filepath.Join(tmp, "overlay.json")
	check := func(wantFailed string) error {
		overlay, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlayPath, overlay, 0600); err != nil {
			return err
		}
		command := exec.Command(goBinary, "test", "-count=1", "-overlay", overlayPath,
			"-run", "^TestGoLeanDiagnosticsControl", "fmt")
		command.Env = append(os.Environ(), "GOROOT="+goroot, "GOTOOLCHAIN=local", "GOENV=off",
			"GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0",
			"GOMODCACHE="+filepath.Join(tmp, "modcache"), "GODEBUG=goindex=0")
		output, err := command.CombinedOutput()
		if wantFailed == "" && err == nil {
			return nil
		}
		if wantFailed != "" && err != nil &&
			strings.Count(string(output), "--- FAIL: TestGoLeanDiagnosticsControl") == 1 &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanDiagnosticsControl"+wantFailed+" (") &&
			strings.Contains(string(output), "property mismatch") {
			return nil
		}
		return fmt.Errorf("wanted failure for %q, got %v\n%s", wantFailed, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	fmt.Println("Go: all five diagnostic properties passed")
	for _, m := range mutations {
		signature := "func (p *pp) " + m.method + "("
		head, tail, found := strings.Cut(string(original), signature)
		if !found {
			return fmt.Errorf("could not locate pp.%s", m.method)
		}
		body, rest, found := strings.Cut(tail, "\nfunc ")
		if !found || strings.Count(body, m.before) != 1 {
			return fmt.Errorf("inapplicable mutation for pp.%s", m.method)
		}
		body = strings.Replace(body, m.before, m.after, 1)
		mutantPath := filepath.Join(tmp, m.method+"-print.go")
		if err := os.WriteFile(mutantPath, []byte(head+signature+body+"\nfunc "+rest), 0600); err != nil {
			return err
		}
		replacements[source] = mutantPath
		if err := check(m.test); err != nil {
			return fmt.Errorf("pp.%s: %w", m.method, err)
		}
		fmt.Printf("pp.%s: mutant failed exactly its diagnostic property\n", m.method)
	}
	return nil
}
