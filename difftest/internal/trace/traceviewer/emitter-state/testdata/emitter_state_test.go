package traceviewer

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestGoLeanEmitterState(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_STATE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Stored, Candidate                          uint64
		Start, Stop, Stamp                         int64
		Runnable, Running, Syscall, RuntimeSyscall int64
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		e := Emitter{gomaxprocs: c.Stored, rangeStart: time.Duration(c.Start), rangeEnd: time.Duration(c.Stop)}
		e.gstates[GRunnable], e.gstates[GRunning] = c.Runnable, c.Running
		e.threadStats[ThreadStateInSyscall], e.threadStats[ThreadStateInSyscallRuntime] = c.Syscall, c.RuntimeSyscall
		e.Gomaxprocs(c.Candidate)
		if want := max(c.Stored, c.Candidate); e.gomaxprocs != want {
			t.Fatalf("case %d: stored max = %d, want %d", i, e.gomaxprocs, want)
		}
		if got, want := e.tsWithinRange(time.Duration(c.Stamp)), c.Start <= c.Stamp && c.Stamp <= c.Stop; got != want {
			t.Fatalf("case %d: tsWithinRange = %t, want %t", i, got, want)
		}
		err := e.Err()
		if min(c.Runnable, c.Running, c.Syscall, c.RuntimeSyscall) >= 0 {
			if err != nil {
				t.Fatalf("case %d: nonnegative counts returned %v", i, err)
			}
		} else if want := fmt.Sprintf("runnable=%d running=%d insyscall=%d insyscallRuntime=%d", c.Runnable, c.Running, c.Syscall, c.RuntimeSyscall); err == nil || err.Error() != want {
			t.Fatalf("case %d: error %v, want %q", i, err, want)
		}
	}
}
