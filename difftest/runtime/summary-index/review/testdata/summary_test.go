package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanSummaryIndexIndependent(t *testing.T) {
	offset, heap48, _, _ := runtime.GoLeanSummaryIndexProfile()
	if !heap48 {
		t.Fatal("unsupported heap width")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SUMMARY_INDEX_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Level          int
			Lo, Hi, Offset uint64
			Want           string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == 8 {
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		if c.Offset != offset {
			t.Fatalf("row %d wrong offset %#x", row, offset)
		}
		var got string
		if c.Level < 0 || c.Level >= 5 {
			for which := range 4 {
				cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalSummaryIndex$")
				cmd.Env = append(os.Environ(), fmt.Sprintf("GOLEAN_RUNTIME_SUMMARY_FATAL=%d %d", which, c.Level))
				content, err := cmd.CombinedOutput()
				failure, ok := err.(*exec.ExitError)
				if !ok || failure.ExitCode() != 2 || !strings.Contains(string(content), "fatal error: index out of range\n") {
					t.Fatalf("operation %d level %d: %v: %s", which, c.Level, err, content)
				}
			}
			max := runtime.GoLeanSummaryIndex(0, 0, 0)[6]
			got = fmt.Sprintf("fatal|fatal|fatal|fatal|%d", max)
		} else {
			v := runtime.GoLeanSummaryIndex(c.Level, c.Lo, c.Hi)
			got = fmt.Sprintf("%d|%d|%d:%d|%d:%d|%d", v[0], v[1], v[2], v[3], v[4], v[5], v[6])
		}
		if got != c.Want {
			t.Fatalf("row %d: got %q, want %q", row, got, c.Want)
		}
	}
}
