package sync_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"testing"
)

func TestGoLeanNotifyListCheck(t *testing.T) {
	const env = "GOLEAN_NOTIFY_LIST_CHECK_DELTA"
	if value, ok := os.LookupEnv(env); ok {
		delta, err := strconv.Atoi(value)
		if err != nil {
			t.Fatal(err)
		}
		if delta == 0 {
			if got, want := sync.GoLeanNotifyListSize(), uintptr(8+3*(strconv.IntSize/8)); got != want {
				t.Fatalf("native notifyList size %d, want %d", got, want)
			}
			return
		}
		sync.GoLeanNotifyListCheck(delta)
		return
	}
	sync.GoLeanNotifyListCheck(0)
	for _, delta := range []string{"0", "-1", "1"} {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestGoLeanNotifyListCheck$")
		cmd.Env = append(os.Environ(), env+"="+delta)
		output, err := cmd.CombinedOutput()
		if delta == "0" {
			if err != nil {
				t.Fatalf("fresh initialization failed: %v, output %s", err, output)
			}
			continue
		}
		var failure *exec.ExitError
		if !errors.As(err, &failure) || !bytes.Contains(output, []byte("fatal error: bad notifyList size")) {
			t.Fatalf("delta %s: got %v, output %s", delta, err, output)
		}
	}
}
