package runtime_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const goleanTelemetryProbe = "GOLEAN_TELEMETRY_PROBE="

func TestGoLeanDebugParserBoot(t *testing.T) {
	if os.Getenv("GOLEAN_TELEMETRY_PROBE") != "1" {
		t.Skip("owned startup subprocess only")
	}
	labels, depth := runtime.GoLeanRuntimeDebugTelemetry()
	fmt.Printf("%s%d %d\n", goleanTelemetryProbe, labels, depth)
}

func bootTelemetry(raw string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(exe, "-test.run=^TestGoLeanDebugParserBoot$", "-test.timeout=10s")
	cmd.Env = []string{"GOMAXPROCS=2", goleanTelemetryProbe + "1", "GODEBUG=" + raw}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("owned boot probe: %w\n%s", err, out)
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if observed, ok := strings.CutPrefix(line, goleanTelemetryProbe); ok {
			return observed, nil
		}
	}
	return "", fmt.Errorf("owned boot probe did not emit telemetry")
}

func TestGoLeanDebugParsers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DEBUG_FIXTURE_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	labels, _ := runtime.GoLeanRuntimeDebugTelemetry()
	defer runtime.GoLeanRuntimeSetLabels(labels)

	decode := json.NewDecoder(file)
	for {
		var fixture [2]string
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		fields := strings.Split(fixture[0], "|")
		var got string
		switch fields[0] {
		case "bytes":
			n, ok := runtime.ParseByteCount(fields[1])
			got = fmt.Sprintf("%d %t", n, ok)
		case "debug":
			initial, err := strconv.ParseInt(fields[2], 10, 32)
			if err != nil {
				t.Fatal(err)
			}
			runtime.GoLeanRuntimeSetLabels(int32(initial))
			var seen map[string]bool
			if fields[3] == "true" {
				seen = make(map[string]bool)
				if fields[4] == "true" {
					seen["tracebacklabels"] = true
				}
			}
			runtime.GoLeanRuntimeParseDebug(fields[1], seen)
			value, _ := runtime.GoLeanRuntimeDebugTelemetry()
			got = fmt.Sprintf("%d %t %t", value, seen["tracebacklabels"], seen["golean_telemetry"])
		case "boot":
			got, err = bootTelemetry(fields[1])
			if err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unknown fixture %q", fixture[0])
		}
		if got != fixture[1] {
			t.Fatalf("%q: Go = %q, want %q", fixture[0], got, fixture[1])
		}
	}
}

// TestGoLeanByteGrammarReplay preserves the documented grammar and the
// known pinned disagreement, so a change in either outcome is visible.
func TestGoLeanByteGrammarReplay(t *testing.T) {
	grammar := regexp.MustCompile(`^[0-9]+(([KMGT]i)?B)?$`)
	fixtures := []struct {
		input string
		value int64
	}{
		{"+1", 1},
		{"+1B", 1},
		{"+1KiB", 1024},
		{"-0", 0},
		{"-0B", 0},
		{"-0MiB", 0},
	}
	for _, fixture := range fixtures {
		expected := grammar.MatchString(fixture.input)
		value, ok := runtime.ParseByteCount(fixture.input)
		if expected || value != fixture.value || !ok {
			t.Errorf("%q: grammar accepts=%t, runtime=(%d, %t), pinned disagreement=(%d, true)",
				fixture.input, expected, value, ok, fixture.value)
		}
		t.Logf("%q: grammar accepts=%t, runtime=(%d, %t)", fixture.input, expected, value, ok)
	}
	for _, control := range []struct {
		input string
		value int64
		ok    bool
	}{{"0", 0, true}, {"1KiB", 1024, true}, {"-1KiB", 0, false}} {
		value, ok := runtime.ParseByteCount(control.input)
		if grammar.MatchString(control.input) != control.ok || value != control.value || ok != control.ok {
			t.Errorf("control %q: runtime=(%d, %t), want (%d, %t)", control.input, value, ok, control.value, control.ok)
		}
	}
}
