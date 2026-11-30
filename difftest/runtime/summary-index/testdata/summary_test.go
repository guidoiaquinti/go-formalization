package runtime_test

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSummaryIndex(t *testing.T) {
	offset, heap48, shifts, bits := runtime.GoLeanSummaryIndexProfile()
	if strconv.IntSize != 64 || !heap48 || shifts != [5]uint{34, 31, 28, 25, 22} || bits != [5]uint{14, 3, 3, 3, 3} {
		t.Fatalf("unsupported summary index profile: %t %v %v", heap48, shifts, bits)
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SUMMARY_INDEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Level          int
			Lo, Hi, Offset uint64
			Want           string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 61127 {
			t.Logf("%d direct native summary index rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if c.Offset != offset {
			t.Fatalf("fixture arena offset %x differs from native %x", c.Offset, offset)
		}
		var parts []string
		if c.Level < 0 || c.Level >= len(shifts) {
			for which := range 4 {
				cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalSummaryIndex$")
				cmd.Env = append(os.Environ(), fmt.Sprintf("GOLEAN_RUNTIME_SUMMARY_FATAL=%d %d", which, c.Level))
				out, err := cmd.CombinedOutput()
				if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 ||
					!strings.Contains(string(out), "fatal error: index out of range") {
					t.Fatalf("operation %d level %d: expected fatal bounds failure, got %v: %s", which, c.Level, err, out)
				}
			}
			parts = []string{"fatal", "fatal", "fatal", "fatal", strconv.FormatUint(offset+(1<<48-1), 10)}
		} else {
			v := runtime.GoLeanSummaryIndex(c.Level, c.Lo, c.Hi)
			parts = []string{strconv.FormatUint(v[0], 10), strconv.FormatUint(v[1], 10),
				fmt.Sprintf("%d:%d", v[2], v[3]), fmt.Sprintf("%d:%d", v[4], v[5]), strconv.FormatUint(v[6], 10)}
		}
		if got := strings.Join(parts, "|"); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}

func TestGoLeanFatalSummaryIndex(t *testing.T) {
	value := os.Getenv("GOLEAN_RUNTIME_SUMMARY_FATAL")
	if value == "" {
		t.Skip("requires subprocess fixture")
	}
	var which, level int
	if _, err := fmt.Sscan(value, &which, &level); err != nil {
		t.Fatal(err)
	}
	runtime.GoLeanInvalidSummaryIndex(which, level)
	t.Fatal("invalid summary index returned")
}
