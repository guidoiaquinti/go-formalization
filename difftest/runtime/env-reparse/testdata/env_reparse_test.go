package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const goleanReparseMarker = "GOLEAN_REPARSE_CHILD=1"

var goleanReparseEnvs = [][]string{
	{goleanReparseMarker, "GOMAXPROCS=2"},
	{goleanReparseMarker, "GOMAXPROCS=2", "GOLEAN_DEMO=", "GOLEAN_DEMO2=a=b", "GOLEAN_DEMO=repeat", "GOLEAN_É= café ", "NOVALUE"},
}

type goleanReparseExample struct {
	env, defaults  string
	labels, allocs int32
}

var goleanReparseExamples = []goleanReparseExample{
	{"", "", 0, 0},
	{"tracebacklabels=0", "", 0, 0},
	{"tracebacklabels=0,traceallocfree=1", "tracebacklabels=1,traceallocfree=0", 0, 1},
	{"tracebacklabels=0,tracebacklabels=1", "traceallocfree=1", 1, 1},
	{"tracebacklabels=bad", "tracebacklabels=0,traceallocfree=0", 1, 0},
	{"tracebacklabels=0,tracebacklabels=bad", "tracebacklabels=0", 1, 0},
	{"golean_debug_missing=1,profstackdepth=8", "tracebacklabels=1", 1, 0},
	{"traceallocfree=bad", "tracebacklabels=0,traceallocfree=0", 0, 1},
	{"tracebacklabels=1", "traceallocfree=1,traceallocfree=0", 1, 0},
	{"tracebacklabels", "traceallocfree=1", 0, 1},
}

func TestGoLeanOwnedEnvReparseChild(t *testing.T) {
	if os.Getenv("GOLEAN_REPARSE_CHILD") != "1" {
		t.Skip("owned synthetic subprocess only")
	}
	index := 0
	if os.Getenv("GOLEAN_DEMO2") == "a=b" {
		index = 1
	}
	expected := goleanReparseEnvs[index]
	first := runtime.GoLeanRuntimeEnviron()
	if !slices.Equal(first, expected) {
		t.Fatalf("owned startup entries differ from the fixture, got %d entries and expected %d", len(first), len(expected))
	}
	if err := os.Setenv("GOLEAN_DEMO2", "after-start"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("GOLEAN_DEMO"); err != nil {
		t.Fatal(err)
	}
	again := runtime.GoLeanRuntimeEnviron()
	if !slices.Equal(again, expected) || &first[0] != &again[0] {
		t.Fatalf("runtime startup slice changed after synthetic environment update")
	}

	for _, c := range goleanReparseExamples {
		labels, allocs, safe := runtime.GoLeanRuntimeReparseTelemetry(c.env, c.defaults, 1, 1)
		if !safe || labels != c.labels || allocs != c.allocs {
			t.Fatalf("env %q defaults %q: diagnostics=(%d, %d), invariant=%t, want=(%d, %d)",
				c.env, c.defaults, labels, allocs, safe, c.labels, c.allocs)
		}
	}
}

func runOwnedReparse(t *testing.T, env []string) {
	t.Helper()
	output, err := os.CreateTemp("", "golean-runtime-owned-reparse-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(output.Name())
	defer output.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	process, err := os.StartProcess(exe, []string{exe, "-test.run=^TestGoLeanOwnedEnvReparseChild$", "-test.timeout=10s"},
		&os.ProcAttr{Env: env, Files: []*os.File{nil, output, output}})
	if err != nil {
		t.Fatal(err)
	}
	state, err := process.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if !state.Success() {
		data, err := os.ReadFile(output.Name())
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("owned runtime test failed: %s", data)
	}
}

func TestGoLeanEnvReparse(t *testing.T) {
	output, err := os.Create(os.Getenv("GOLEAN_ENV_REPARSE_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()

	for _, env := range goleanReparseEnvs {
		runOwnedReparse(t, env)
		joined := strings.Join(env, "|")
		fmt.Fprintf(output, "env|%s\t%s\n", joined, joined)
		for _, c := range goleanReparseExamples {
			fmt.Fprintf(output, "reparse|%s|%s|1|1\t%d %d\n", c.env, c.defaults, c.labels, c.allocs)
		}
	}
}
