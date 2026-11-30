package runtime_test

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMergeSummaries(t *testing.T) {
	if strconv.IntSize != 64 || runtime.GoLeanMergeSummariesProfile() != 21 {
		t.Fatal("merge fixture requires 64-bit words and 21-bit fields")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_MERGE_SUMMARIES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Shift        uint64
			Words        []uint64
			Oracle, Want string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60299 {
			t.Logf("%d direct native summary merge rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var got string
		if len(c.Words) == 0 {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalMergeSummary$")
			cmd.Env = append(os.Environ(), "GOLEAN_RUNTIME_FATAL_MERGE=yes")
			out, err := cmd.CombinedOutput()
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 ||
				!strings.Contains(string(out), "fatal error: index out of range") {
				t.Fatalf("expected fatal bounds failure, got %v: %s", err, out)
			}
			got = "fatal"
		} else {
			got = strconv.FormatUint(runtime.GoLeanMergeSummaries(c.Words, c.Shift), 10)
		}
		if got != c.Want || c.Oracle != "" && got != c.Oracle {
			t.Fatalf("row %d: native %s, Lean %s, bitmap oracle %s", i, got, c.Want, c.Oracle)
		}
	}
}

func TestGoLeanFatalMergeSummary(t *testing.T) {
	if os.Getenv("GOLEAN_RUNTIME_FATAL_MERGE") != "yes" {
		t.Skip("requires subprocess fixture")
	}
	runtime.GoLeanMergeSummaries(nil, 0)
	t.Fatal("empty merge returned")
}
