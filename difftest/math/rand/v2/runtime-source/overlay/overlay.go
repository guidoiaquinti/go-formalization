package overlay

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func Replay() error {
	dir, err := os.MkdirTemp("", "golean-runtime-source-overlay-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	env := append(os.Environ(), "GOENV=off", "GOWORK=off", "GOOS=", "GOARCH=",
		"GOFLAGS=", "GOEXPERIMENT=", "CGO_ENABLED=0")
	locate := exec.Command("go", "env", "GOROOT")
	locate.Env = append(env, "GOTOOLCHAIN="+runtime.Version())
	locate.Stderr = os.Stderr
	output, err := locate.Output()
	if err != nil {
		return fmt.Errorf("locate pinned GOROOT: %w", err)
	}
	root := strings.TrimSpace(string(output))
	if !filepath.IsAbs(root) {
		return fmt.Errorf("expected an absolute GOROOT, got %q", root)
	}
	stem := strings.ReplaceAll(filepath.Base(dir), "-", "_")
	replacements := map[string]string{}
	for virtual, fixture := range map[string]string{
		filepath.Join(root, "src", "runtime", stem+".go"):                 "replay_runtime.go",
		filepath.Join(root, "src", "math", "rand", "v2", stem+"_test.go"): "replay_test.go",
	} {
		path, err := filepath.Abs(filepath.Join("difftest/math/rand/v2/runtime-source/testdata", fixture))
		if err != nil {
			return err
		}
		replacements[virtual] = path
	}
	payload, err := json.Marshal(struct{ Replace map[string]string }{replacements})
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		return err
	}
	goBinary := filepath.Join(root, "bin", "go")
	if runtime.GOOS == "windows" {
		goBinary += ".exe"
	}
	test := exec.Command(goBinary, "test", "-count=1", "-v", "-overlay", path,
		"-run", "^TestGoLeanRuntimeSource$", "math/rand/v2")
	// Disable the source index so it sees both virtual files; the toolchain
	// module is outside the temporary module cache used for the test process.
	test.Env = append(env, "GOROOT="+root, "GOTOOLCHAIN=local",
		"GOMODCACHE="+filepath.Join(dir, "modcache"), "GODEBUG=goindex=0")
	test.Stderr = os.Stderr
	output, err = test.Output()
	fmt.Print(string(output))
	if err != nil {
		return fmt.Errorf("run pinned rand runtime-source overlay: %w", err)
	}
	if !strings.Contains(string(output), "--- PASS: TestGoLeanRuntimeSource ") {
		return fmt.Errorf("pinned rand runtime-source test did not run")
	}
	return nil
}
