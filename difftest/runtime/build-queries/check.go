package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const source = "difftest/runtime/build-queries/check.go"

func child() error {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.GoVersion != runtime.Version() {
		return fmt.Errorf("Version does not match executable build information: %v", info)
	}
	for phase := range 3 {
		switch phase {
		case 1:
			if err := os.Setenv("GOROOT", "/golean/changed-after-startup"); err != nil {
				return err
			}
			done := make(chan struct{})
			go func() {
				runtime.Gosched()
				close(done)
			}()
			<-done
		case 2:
			if err := os.Unsetenv("GOROOT"); err != nil {
				return err
			}
		}
		fmt.Printf("%s|%s|%d\n", runtime.GOROOT(), runtime.Version(), runtime.NumCgoCall())
	}
	return nil
}

func run() error {
	version, err := os.ReadFile(".go-version")
	if err != nil {
		return err
	}
	build := "go" + strings.TrimSpace(string(version))
	root := os.Getenv("GOLEAN_PINNED_GOROOT")
	if root == "" {
		locate := exec.Command("go", "env", "GOROOT")
		locate.Env = append(os.Environ(), "GOTOOLCHAIN="+build, "GOENV=off", "GOFLAGS=", "GOROOT=")
		result, err := locate.Output()
		if err != nil {
			return err
		}
		root = strings.TrimSpace(string(result))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "golean-runtime-build-queries-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	trimmed := filepath.Join(dir, "trimmed")
	compile := exec.Command(filepath.Join(root, "bin", "go"), "build", "-trimpath", "-o", trimmed, source)
	compile.Env = append(os.Environ(), "GOROOT="+root, "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOFLAGS=")
	if output, err := compile.CombinedOutput(); err != nil {
		return fmt.Errorf("build trimpath probe: %w\n%s", err, output)
	}

	var input strings.Builder
	var wants []string
	for _, binary := range []struct{ path, fallback string }{{exe, root}, {trimmed, ""}} {
		for _, startup := range []struct {
			set   bool
			value string
		}{
			{},
			{true, ""},
			{true, "/golean/explicit/root/"},
			{true, " relative go root "},
		} {
			probe := exec.Command(binary.path, "observe")
			for _, value := range os.Environ() {
				if !strings.HasPrefix(value, "GOROOT=") {
					probe.Env = append(probe.Env, value)
				}
			}
			if startup.set {
				probe.Env = append(probe.Env, "GOROOT="+startup.value)
			}
			fallback := binary.fallback
			observedRoot := startup.value
			if observedRoot == "" {
				observedRoot = fallback
			}
			want := observedRoot + "|" + build + "|0"
			got, err := probe.CombinedOutput()
			if err != nil {
				return fmt.Errorf("observe build queries: %w\n%s", err, got)
			}
			lines := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n")
			if len(lines) != 3 {
				return fmt.Errorf("expected three phase observations, got %q", got)
			}
			for phase, row := range lines {
				if row != want {
					return fmt.Errorf("fallback %q, GOROOT set=%t value=%q, phase %d: Go = %q, want %q",
						fallback, startup.set, startup.value, phase, row, want)
				}
				fmt.Fprintf(&input, "%s|%s|%s\n", startup.value, fallback, build)
				wants = append(wants, want)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-runtime-build-queries", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic build-query rows across eight subprocesses.\n", len(wants))
	return nil
}

func main() {
	if len(os.Args) > 1 {
		if err := child(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
