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

func TestGoLeanAddrRangeMutations(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("address range fixture requires 64-bit words")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ADDR_RANGE_MUTATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Op                        int
			Base, Limit, X, Y, Offset uint64
			Want                      string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60285 {
			t.Logf("%d direct native address range mutation rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var got string
		if c.Op == 0 && c.Base < c.X && c.Y < c.Limit {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanBadPrune$")
			cmd.Env = append(os.Environ(), "GOLEAN_RUNTIME_BAD_PRUNE=yes")
			out, err := cmd.CombinedOutput()
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 || !strings.Contains(string(out), "fatal error: bad prune") {
				t.Fatalf("expected fatal bad prune, got %v: %s", err, out)
			}
			got = "fatal"
		} else {
			v, ok, offset := runtime.GoLeanAddrRangeMutations(c.Op, c.Base, c.Limit, c.X, c.Y)
			if c.Offset != offset {
				t.Fatalf("fixture arena offset %x differs from native %x", c.Offset, offset)
			}
			got = fmt.Sprintf("%d:%d", v[0], v[1])
			if c.Op == 1 || c.Op == 2 {
				got += fmt.Sprintf(":%d:%t", v[2], ok)
			}
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q, Lean %q", i, c, got, c.Want)
		}
	}
}

func TestGoLeanBadPrune(t *testing.T) {
	if os.Getenv("GOLEAN_RUNTIME_BAD_PRUNE") != "yes" {
		t.Skip("requires subprocess fixture")
	}
	runtime.GoLeanAddrRangeMutations(0, 3, 18, 4, 17)
	t.Fatal("interior prune returned")
}
