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

func TestGoLeanAddrRangeMutationsIndependent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ADDR_RANGE_MUTATIONS_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Op                        int
			Base, Limit, X, Y, Offset uint64
			Want                      string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == 21 {
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		if c.Want == "fatal" {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanInteriorPruneLiteral$")
			cmd.Env = append(os.Environ(), fmt.Sprintf("GOLEAN_ADDR_RANGE_PRUNE_REVIEW=%d %d %d %d", c.Base, c.Limit, c.X, c.Y))
			content, err := cmd.CombinedOutput()
			failure, ok := err.(*exec.ExitError)
			if !ok || failure.ExitCode() != 2 || !strings.Contains(string(content), "fatal error: bad prune\n") {
				t.Fatalf("interior prune: error %v, output %s", err, content)
			}
			continue
		}
		v, ok, offset := runtime.GoLeanAddrRangeMutations(c.Op, c.Base, c.Limit, c.X, c.Y)
		if offset != c.Offset {
			t.Fatalf("row %d: native offset %x, want %x", row, offset, c.Offset)
		}
		got := fmt.Sprintf("%d:%d", v[0], v[1])
		if c.Op == 1 || c.Op == 2 {
			got += fmt.Sprintf(":%d:%t", v[2], ok)
		}
		if got != c.Want {
			t.Fatalf("row %d: got %q, want %q", row, got, c.Want)
		}
	}
}

func TestGoLeanInteriorPruneLiteral(t *testing.T) {
	var base, limit, x, y uint64
	if _, err := fmt.Sscan(os.Getenv("GOLEAN_ADDR_RANGE_PRUNE_REVIEW"), &base, &limit, &x, &y); err != nil {
		t.Fatal(err)
	}
	runtime.GoLeanAddrRangeMutations(0, base, limit, x, y)
	t.Fatal("interior prune returned")
}
