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

//go:embed canonical_test.go.txt
var fixture []byte

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-uleb128-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	testFile := filepath.Join(dir, "canonical_test.go")
	if err := os.WriteFile(testFile, fixture, 0600); err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	const pkg = "internal/coverage/uleb128"
	pkgDir := filepath.Join(goroot, "src", filepath.FromSlash(pkg))
	source := filepath.Join(pkgDir, "uleb128.go")
	virtualTest := filepath.Join(pkgDir, "golean_uleb128_canonical_test.go")
	if _, err := os.Lstat(virtualTest); !os.IsNotExist(err) {
		return fmt.Errorf("overlay test path must be absent: %s (%v)", virtualTest, err)
	}
	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	overlay := filepath.Join(dir, "overlay.json")
	replacements := map[string]string{virtualTest: testFile}
	check := func(witness string) error {
		data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
		if err != nil {
			return err
		}
		if err := os.WriteFile(overlay, data, 0600); err != nil {
			return err
		}
		command := exec.Command(goTool, "test", "-count=1", "-timeout=15s", "-overlay", overlay,
			"-run", "^TestGoLeanUleb128Canonical$", pkg)
		command.Env = append(os.Environ(),
			"GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=", "GOFLAGS=",
			"GOEXPERIMENT=", "CGO_ENABLED=0", "GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		output, err := command.CombinedOutput()
		if witness == "" && err == nil {
			return nil
		}
		if witness != "" && err != nil &&
			strings.Contains(string(output), "--- FAIL: TestGoLeanUleb128Canonical") &&
			strings.Contains(string(output), witness) {
			return nil
		}
		return fmt.Errorf("expected witness %q, got %v\n%s", witness, err, output)
	}
	if err := check(""); err != nil {
		return err
	}
	original, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	const originalReturn = "\treturn b\n"
	const mutatedReturn = "\tb[len(b)-1] |= 0x80\n\treturn append(b, 0)\n"
	if strings.Count(string(original), originalReturn) != 1 {
		return fmt.Errorf("expected exactly one matching AppendUleb128 return in %s", source)
	}
	mutant := filepath.Join(dir, "uleb128.go")
	if err := os.WriteFile(mutant, []byte(strings.Replace(string(original), originalReturn, mutatedReturn, 1)), 0600); err != nil {
		return err
	}
	replacements[source] = mutant
	const witness = "canonical 0: got e1008000, want e10000 after successful round-trip"
	if err := check(witness); err != nil {
		return err
	}
	fmt.Printf("Go passed all six ULEB128 controls and the fixture rejected the noncanonical mutant: %s\n", witness)
	return nil
}
