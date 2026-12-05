package tracev2_test

import (
	"bytes"
	"fmt"
	"internal/trace/tracev2"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanTraceV2Enums(t *testing.T) {
	goLabels := []string{"Bad", "Runnable", "Running", "Syscall", "Waiting"}
	procLabels := []string{"Bad", "Running", "Idle", "Syscall", "SyscallAbandoned"}
	lookup := func(labels []string, code int) string {
		if code >= len(labels) {
			return labels[0]
		}
		return labels[code]
	}
	names := tracev2.Experiments()
	wantNames := []string{"None", "AllocFree"}
	if !slices.Equal(names, wantNames) {
		t.Fatalf("Experiments() = %q, want %q", names, wantNames)
	}
	var rows bytes.Buffer
	for code := range 256 {
		got := fmt.Sprintf("%t %s %s", tracev2.EventType(code).Experimental(),
			tracev2.GoStatus(code).String(), tracev2.ProcStatus(code).String())
		want := fmt.Sprintf("%t %s %s", code >= 128 && code <= 136,
			lookup(goLabels, code), lookup(procLabels, code))
		if got != want {
			t.Fatalf("for code %d, got %q, want %q", code, got, want)
		}
		fmt.Fprintf(&rows, "%d|%s %s\n", code, got, strings.Join(names, ","))
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TRACEV2_ENUMS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
