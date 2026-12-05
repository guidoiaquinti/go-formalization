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

//go:embed handoff_test.go.txt
var fixture []byte

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-iter-handoff-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	testFile := filepath.Join(dir, "handoff_test.go")
	if err := os.WriteFile(testFile, fixture, 0600); err != nil {
		return err
	}
	exportFile, err := filepath.Abs("difftest/iter/coro/testdata/export_coro_test.go")
	if err != nil {
		return err
	}
	goroot := runtime.GOROOT()
	pkgDir := filepath.Join(goroot, "src", "iter")
	replacements := map[string]string{
		filepath.Join(pkgDir, "golean_handoff_control_test.go"): testFile,
		filepath.Join(pkgDir, "golean_handoff_export_test.go"):  exportFile,
	}
	for virtualPath := range replacements {
		if _, err := os.Lstat(virtualPath); !os.IsNotExist(err) {
			return fmt.Errorf("overlay path must be absent: %s (%v)", virtualPath, err)
		}
	}
	data, err := json.Marshal(struct{ Replace map[string]string }{replacements})
	if err != nil {
		return err
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, data, 0600); err != nil {
		return err
	}
	goTool := filepath.Join(goroot, "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	check := func(test, mutant string) ([]byte, error) {
		cmd := exec.Command(goTool, "test", "-count=1", "-timeout=15s", "-overlay", overlay,
			"-run", "^"+test+"$", "iter")
		cmd.Env = append(os.Environ(),
			"GOLEAN_ITER_HANDOFF_MUTANT="+mutant, "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off",
			"GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0",
			"GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		return cmd.CombinedOutput()
	}
	cases := []struct{ test, witness string }{
		{"TestGoLeanPullControl", "second next did not resume: got 0,false; resumes=0"},
		{"TestGoLeanPull2Control", "second next did not resume: got {0 0},false; resumes=0"},
		{"TestGoLeanSwitchControl", "first handoff: got [], want [worker entered]"},
	}
	for _, c := range cases {
		if output, err := check(c.test, "0"); err != nil {
			return fmt.Errorf("%s pinned implementation: %w\n%s", c.test, err, output)
		}
		output, err := check(c.test, "1")
		if err == nil || !strings.Contains(string(output), "--- FAIL: "+c.test) ||
			!strings.Contains(string(output), c.witness) {
			return fmt.Errorf("%s mutation did not fail at %q: %v\n%s", c.test, c.witness, err, output)
		}
		fmt.Printf("%s: pinned Go passed; mutant rejected: %s\n", c.test, c.witness)
	}
	return nil
}
