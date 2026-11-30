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

func TestGoLeanScavChunkData(t *testing.T) {
	pages, shift, dense := runtime.GoLeanScavChunkDataProfile()
	if strconv.IntSize != 64 || pages != 512 || shift != 10 || dense != 496 {
		t.Fatal("unsupported scavenger chunk profile")
	}
	f, err := os.Open(os.Getenv("GOLEAN_SCAV_CHUNK_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	fields := func(s [4]uint64) string { return fmt.Sprintf("%d:%d:%d:%d", s[0], s[1], s[2], s[3]) }
	for i := 0; ; i++ {
		var c struct {
			Mode                                                int
			Raw                                                 uint64
			InUse, Last, Gen, Flags, Current, Force, More, Less uint64
			Want                                                string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 61472 {
			t.Logf("%d direct scavenger state rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		if c.Mode != 0 {
			got = "too many pages allocated in chunk?"
			if c.Mode == 2 {
				got = "allocated pages below zero?"
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalScavChunkData$")
			cmd.Env = append(os.Environ(), "GOLEAN_SCAV_CHUNK_FATAL="+strconv.Itoa(c.Mode))
			out, err := cmd.CombinedOutput()
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 || !strings.Contains(string(out), "fatal error: "+got) {
				t.Fatalf("expected fatal state update: %v %s", err, out)
			}
		} else {
			word, states, stored, empty, e, n, should := runtime.GoLeanScavChunkData(c.Raw, c.InUse, c.Last, c.Gen, c.Flags, c.Current, c.More, c.Less, c.Force != 0)
			got = fmt.Sprintf("%d|%s|%s|%d|%t|%d|%d|%t|%s|%s", word, fields(states[0]), fields(states[1]), stored, empty, e, n, should, fields(states[2]), fields(states[3]))
		}
		if got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
func TestGoLeanFatalScavChunkData(t *testing.T) {
	mode := os.Getenv("GOLEAN_SCAV_CHUNK_FATAL")
	if mode == "" {
		t.Skip("requires fatal fixture")
	}
	runtime.GoLeanInvalidScavChunkData(mode)
	t.Fatal("invalid scavenger state mutation returned")
}
