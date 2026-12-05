package runtime_test

import (
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const reviewMarker = "GOLEAN_RUNTIME_ENV_REVIEW=1"

var reviewStartup = []string{
	reviewMarker, "GOMAXPROCS=2", "GOLEAN_REVIEW_Z=first", "GOLEAN_REVIEW_A=x=y",
	"GOLEAN_REVIEW_Z=last", "GOLEAN_REVIEW_É= café ", "GOLEAN_REVIEW_BARE",
}

func TestGoLeanEnvReview(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// StartProcess preserves the explicit environment order and duplicates.
	// exec.Cmd.Env would deduplicate repeated keys before starting the child.
	args := []string{exe, "-test.run=^TestGoLeanEnvReviewChild$", "-test.timeout=10s", "-test.v"}
	output, err := os.CreateTemp("", "golean-runtime-env-review-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(output.Name())
	defer output.Close()
	p, err := os.StartProcess(exe, args, &os.ProcAttr{
		Env:   reviewStartup,
		Files: []*os.File{nil, output, output},
	})
	if err != nil {
		t.Fatal(err)
	}
	state, err := p.Wait()
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !state.Success() {
		t.Fatalf("owned environment review failed: %s", text)
	}
	t.Log(string(text))
}

type telemetry struct{ labels, allocs int32 }

type reparseReviewCase struct {
	env, defaults string
	before, want  telemetry
}

var reparseReviews = []reparseReviewCase{
	{"", "", telemetry{1, 1}, telemetry{0, 0}},
	{"tracebacklabels=1", "tracebacklabels=0,traceallocfree=1", telemetry{0, 0}, telemetry{1, 1}},
	{"tracebacklabels=0,tracebacklabels=1,traceallocfree=1,traceallocfree=0", "", telemetry{0, 0}, telemetry{1, 0}},
	{"tracebacklabels=0,tracebacklabels=bad", "tracebacklabels=0,traceallocfree=1", telemetry{1, 0}, telemetry{1, 1}},
	{"traceallocfree=bad", "traceallocfree=0", telemetry{0, 1}, telemetry{0, 1}},
	{"tracebacklabels", "traceallocfree=1", telemetry{1, 0}, telemetry{0, 1}},
	{"tracebacklabels=0", "tracebacklabels=1,traceallocfree=0", telemetry{1, 1}, telemetry{0, 0}},
	{"traceallocfree=1", "tracebacklabels=1,tracebacklabels=0", telemetry{1, 0}, telemetry{0, 1}},
}

type reparseMutation int

const (
	reparseCorrect reparseMutation = iota
	reparseDefaultFirst
	reparseLeftmost
	reparseLeaveUnseen
	reparseIgnoreMalformed
)

func resolveTelemetry(c reparseReviewCase, key string, previous int32, variant reparseMutation) int32 {
	inputs := []string{c.env, c.defaults}
	if variant == reparseDefaultFirst {
		slices.Reverse(inputs)
	}
	for _, input := range inputs {
		fields := strings.Split(input, ",")
		if variant != reparseLeftmost {
			slices.Reverse(fields)
		}
		for _, field := range fields {
			name, arg, found := strings.Cut(field, "=")
			if !found || name != key {
				continue
			}
			value, err := strconv.ParseInt(arg, 10, 32)
			if err == nil {
				return int32(value)
			}
			if variant != reparseIgnoreMalformed {
				return previous
			}
		}
	}
	if variant == reparseLeaveUnseen {
		return previous
	}
	return 0
}

func TestGoLeanEnvReviewChild(t *testing.T) {
	if os.Getenv("GOLEAN_RUNTIME_ENV_REVIEW") != "1" {
		t.Skip("owned synthetic subprocess only")
	}
	start := runtime.GoLeanRuntimeEnviron()
	if !slices.Equal(start, reviewStartup) {
		t.Fatal("startup environment lost order or raw entries")
	}
	if err := os.Setenv("GOLEAN_REVIEW_A", "modified"); err != nil {
		t.Fatal(err)
	}
	again := runtime.GoLeanRuntimeEnviron()
	if !slices.Equal(again, reviewStartup) || &again[0] != &start[0] {
		t.Fatal("environment ABI no longer projects the startup slice")
	}
	sorted := slices.Clone(reviewStartup)
	slices.Sort(sorted)
	dedup := slices.DeleteFunc(slices.Clone(reviewStartup), func(entry string) bool {
		return entry == "GOLEAN_REVIEW_Z=first"
	})
	for _, mutant := range [][]string{sorted, dedup, os.Environ()} {
		if slices.Equal(mutant, reviewStartup) {
			t.Fatal("environment fixture failed to detect a sorting, duplicate-removal or live-environment mutant")
		}
	}
	t.Log("startup environment fixture rejects sorting, duplicate removal and live-environment substitution")

	var failures [5]int
	for i, c := range reparseReviews {
		labels, allocs, safe := runtime.GoLeanRuntimeReparseTelemetry(c.env, c.defaults, c.before.labels, c.before.allocs)
		if !safe || (telemetry{labels, allocs}) != c.want {
			t.Fatalf("case %d: runtime got %d,%d, safe=%t; want %+v", i, labels, allocs, safe, c.want)
		}
		for variant := reparseCorrect; variant <= reparseIgnoreMalformed; variant++ {
			observed := telemetry{
				resolveTelemetry(c, "tracebacklabels", c.before.labels, variant),
				resolveTelemetry(c, "traceallocfree", c.before.allocs, variant),
			}
			if observed != c.want {
				failures[variant]++
			}
		}
	}
	want := [5]int{0, 4, 3, 2, 2}
	if failures != want {
		t.Fatalf("control failure counts = %v; want %v", failures, want)
	}
	t.Logf("%d actual runtime controls passed; default-first, leftmost, leave-unseen and ignore-malformed mutants failed %v cases", len(reparseReviews), failures[1:])
}
