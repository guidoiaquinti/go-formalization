package runtime_test

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

const probeTag = "GOLEAN_STARTUP_PROBE "

var queryKeys = []string{
	"GOLEAN_SYNTH", "GOLEAN_SYNTH_EXTRA", "GOLEAN_SYN", "golean_synth",
	"GOLEAN_EMPTY", "GOLEAN_MISSING", "GOLEAN_É", "GODEBUG", "godebug", "BROKEN", "",
}

type startupObservation struct {
	Values    []string
	Early     string
	Supported bool
}

func TestGoLeanOwnedEnvChild(t *testing.T) {
	// This test is explicitly selected only by the owned child launcher.
	if os.Getenv("GOLEAN_OWNED_STARTUP_PROBE") != "1" {
		t.Skip("synthetic startup subprocess only")
	}
	for phase := range 3 {
		switch phase {
		case 1:
			if err := os.Setenv("GODEBUG", "tracebackancestors=0"); err != nil {
				t.Fatal(err)
			}
			if err := os.Setenv("GOLEAN_SYNTH", "changed"); err != nil {
				t.Fatal(err)
			}
		case 2:
			if err := os.Unsetenv("GODEBUG"); err != nil {
				t.Fatal(err)
			}
			if err := os.Unsetenv("GOLEAN_SYNTH"); err != nil {
				t.Fatal(err)
			}
		}
		var observed startupObservation
		for _, key := range queryKeys {
			observed.Values = append(observed.Values, runtime.GoLeanGogetenv(key))
		}
		observed.Early, observed.Supported = runtime.GoLeanGodebugEarly()
		encoded, err := json.Marshal(observed)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("%s%s\n", probeTag, encoded)
	}
}

func runOwnedChild(t *testing.T, env []string) []startupObservation {
	t.Helper()
	output, err := os.CreateTemp("", "golean-runtime-owned-env-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(output.Name())
	defer output.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	// StartProcess retains raw duplicate entries. exec.Cmd would deduplicate.
	process, err := os.StartProcess(exe, []string{exe, "-test.run=^TestGoLeanOwnedEnvChild$", "-test.timeout=10s"},
		&os.ProcAttr{Env: append(append([]string(nil), env...), "GOLEAN_OWNED_STARTUP_PROBE=1"), Files: []*os.File{nil, output, output}})
	if err != nil {
		t.Fatal(err)
	}
	state, err := process.Wait()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !state.Success() {
		t.Fatalf("owned startup probe failed: %s", data)
	}
	var observations []startupObservation
	for line := range strings.SplitSeq(string(data), "\n") {
		if raw, ok := strings.CutPrefix(line, probeTag); ok {
			var observed startupObservation
			if err := json.Unmarshal([]byte(raw), &observed); err != nil {
				t.Fatal(err)
			}
			observations = append(observations, observed)
		}
	}
	return observations
}

func TestGoLeanStartupEnv(t *testing.T) {
	output, err := os.Create(os.Getenv("GOLEAN_STARTUP_FIXTURE_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()

	common := []string{"GOMAXPROCS=2", "GOLEAN_SYNTH_EXTRA=longer", "GOLEAN_SYNTH=first=part", "GOLEAN_EMPTY=", "GOLEAN_É= café ", "BROKEN", "godebug=notboot"}
	cases := []struct {
		extra []string
		debug string
	}{
		{nil, ""},
		{[]string{"GODEBUG="}, ""},
		{[]string{"GODEBUG=asyncpreemptoff=1"}, "asyncpreemptoff=1"},
		{[]string{"GODEBUG_EXTRA=wrong", "GODEBUG=tracebackancestors=1", "GODEBUG=asyncpreemptoff=1", "GOLEAN_SYNTH=second"}, "tracebackancestors=1"},
		{[]string{"GODEBUG=", "GODEBUG=tracebackancestors=1"}, ""},
	}
	for i, c := range cases {
		env := append(append([]string(nil), common...), c.extra...)
		encodedEnv := strings.Join(env, "|")
		want := []string{"first=part", "longer", "", "", "", "", " café ", c.debug, "notboot", "", ""}
		observations := runOwnedChild(t, env)
		if len(observations) != 3 {
			t.Fatalf("fixture %d: expected three observations, received %d", i, len(observations))
		}
		for phase, got := range observations {
			if len(got.Values) != len(want) || got.Early != c.debug || !got.Supported {
				t.Fatalf("fixture %d phase %d: unexpected owned observation %+v", i, phase, got)
			}
			for j, key := range queryKeys {
				if got.Values[j] != want[j] {
					t.Fatalf("fixture %d phase %d key %q: got %q, want %q", i, phase, key, got.Values[j], want[j])
				}
			}
		}
		for j, key := range queryKeys {
			fmt.Fprintf(output, "lookup|%s|%s\t%s\n", key, encodedEnv, want[j])
		}
		fmt.Fprintf(output, "early|%s\t%s:true\n", encodedEnv, c.debug)
	}
}
