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

func TestGoLeanRangeListStorage(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("range storage requires 64-bit words")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RANGE_LIST_STORAGE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	render := func(s runtime.GoLeanRangeStorage) string {
		parts := make([]string, len(s.Ranges))
		for i, r := range s.Ranges {
			parts[i] = fmt.Sprintf("%d:%d", r[0], r[1])
		}
		return fmt.Sprintf("%d:%d:%s", s.Cap, s.Total, strings.Join(parts, ","))
	}
	for i := 0; ; i++ {
		var c struct {
			Mode               int
			Offset, Lo, Hi     uint64
			SourceCap, DestCap int
			Ranges             [][2]uint64
			Want               string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60542 {
			t.Logf("%d direct range storage rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		if c.Mode != 0 {
			state, ok := runtime.GoLeanRangeStorageInit()
			if !ok {
				t.Fatal("init lost statistics or initial array identity")
			}
			got = render(state)
		} else {
			clone, updated, reuse, independent, offset := runtime.GoLeanRangeListStorage(c.Ranges, c.SourceCap, c.DestCap, c.Lo, c.Hi)
			if !independent || offset != c.Offset {
				t.Fatal("clone aliased its source or offset differed")
			}
			added := render(updated)
			if c.Lo == c.Hi {
				added = "fatal"
				cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalRangeStorage$")
				cmd.Env = append(os.Environ(), "GOLEAN_FATAL_RANGE_STORAGE=yes")
				out, err := cmd.CombinedOutput()
				if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 || !strings.Contains(string(out), "fatal error: attempted to add zero-sized address range") {
					t.Fatalf("expected fatal empty range: %v %s", err, out)
				}
			}
			got = fmt.Sprintf("%s:%t|%s", render(clone), reuse, added)
		}
		if got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
func TestGoLeanFatalRangeStorage(t *testing.T) {
	if os.Getenv("GOLEAN_FATAL_RANGE_STORAGE") != "yes" {
		t.Skip("requires subprocess fixture")
	}
	runtime.GoLeanFatalRangeListStorage()
	t.Fatal("zero range add returned")
}
