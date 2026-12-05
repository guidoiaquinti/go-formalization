package traceviewer

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestGoLeanGoCmd(t *testing.T) {
	if want := os.Getenv("GOLEAN_GOCMD_WANT"); want != "" {
		if got := goCmd(); got != want {
			t.Fatalf("goCmd() = %q, want %q", got, want)
		}
		return
	}
	root := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "bin")
	executable := filepath.Join(bin, "go")
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	assertCommand := func(want string) {
		t.Helper()
		cmd := exec.Command(self, "-test.run=^TestGoLeanGoCmd$")
		cmd.Env = append(os.Environ(), "GOROOT="+root, "GOLEAN_GOCMD_WANT="+want)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("testing goCmd with GOROOT=%q: %v\n%s", root, err, output)
		}
	}
	assertCommand("go")
	// A non-directory bin prevents lookup of the candidate.
	if err := os.WriteFile(bin, nil, 0600); err != nil {
		t.Fatal(err)
	}
	assertCommand("go")
	if err := os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	// The implementation accepts any successful Stat, including a directory.
	if err := os.MkdirAll(executable, 0700); err != nil {
		t.Fatal(err)
	}
	assertCommand(executable)
	if err := os.Remove(executable); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executable, nil, 0600); err != nil {
		t.Fatal(err)
	}
	assertCommand(executable)
}
