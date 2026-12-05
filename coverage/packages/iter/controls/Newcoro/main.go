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

//go:embed newcoro_test.go.txt
var fixture []byte

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-newcoro-control-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	testFile := filepath.Join(dir, "newcoro_test.go")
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
		filepath.Join(pkgDir, "golean_newcoro_control_test.go"): testFile,
		filepath.Join(pkgDir, "golean_newcoro_export_test.go"):  exportFile,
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
	check := func(eager string) ([]byte, error) {
		cmd := exec.Command(goTool, "test", "-count=1", "-timeout=15s", "-overlay", overlay,
			"-run", "^TestGoLeanNewcoroControl$", "iter")
		cmd.Env = append(os.Environ(),
			"GOLEAN_ITER_EAGER_CORO="+eager, "GOTOOLCHAIN=local", "GOENV=off", "GOWORK=off",
			"GOOS=", "GOARCH=", "GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0",
			"GODEBUG=goindex=0", "GOMODCACHE="+filepath.Join(dir, "modcache"))
		return cmd.CombinedOutput()
	}
	if output, err := check("0"); err != nil {
		return fmt.Errorf("pinned implementation: %w\n%s", err, output)
	}
	const witness = "callback ran before first switch: calls=1"
	output, err := check("1")
	if err == nil || !strings.Contains(string(output), "--- FAIL: TestGoLeanNewcoroControl") ||
		!strings.Contains(string(output), witness) {
		return fmt.Errorf("eager wrapper did not fail at %q: %v\n%s", witness, err, output)
	}
	fmt.Printf("Go passed the newcoro control and the fixture rejected the eager wrapper: %s\n", witness)
	return nil
}
