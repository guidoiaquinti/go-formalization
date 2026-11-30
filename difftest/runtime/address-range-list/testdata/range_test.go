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

func TestGoLeanAddressRangeList(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("address range list requires 64-bit words")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalAddressRangeList$")
	cmd.Env = append(os.Environ(), "GOLEAN_ADDRESS_RANGE_LIST_FATAL=yes")
	out, err := cmd.CombinedOutput()
	if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 || !strings.Contains(string(out), "fatal error: index out of range") {
		t.Fatalf("expected fatal bounds failure: %v %s", err, out)
	}
	f, err := os.Open(os.Getenv("GOLEAN_ADDRESS_RANGE_LIST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	point := func(r [2]uint64) string { return fmt.Sprintf("%d:%d", r[0], r[1]) }
	layout := func(total uint64, rs [][2]uint64) string {
		parts := make([]string, len(rs))
		for i, r := range rs {
			parts[i] = point(r)
		}
		return fmt.Sprintf("%d:%s", total, strings.Join(parts, ","))
	}
	for i := 0; ; i++ {
		var c struct {
			Offset, Query, Count uint64
			Ranges               [][2]uint64
			Want                 string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60576 {
			t.Logf("%d direct address range list rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Offset != runtime.GoLeanAddressRangeListOffset() {
			t.Fatal("arena offset does not match native")
		}
		index, has, x, ok, removed, last, cut, lastTotal, cutTotal := runtime.GoLeanAddressRangeList(c.Ranges, c.Query, c.Count)
		greater := "fatal"
		if len(c.Ranges) > 0 {
			greater = fmt.Sprintf("%d:%t", x, ok)
		}
		got := fmt.Sprintf("%d|%t|%s|%s|%s|%s", index, has, greater, point(removed), layout(lastTotal, last), layout(cutTotal, cut))
		if got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
func TestGoLeanFatalAddressRangeList(t *testing.T) {
	if os.Getenv("GOLEAN_ADDRESS_RANGE_LIST_FATAL") != "yes" {
		t.Skip("requires subprocess fixture")
	}
	runtime.GoLeanFatalAddressRangeList()
	t.Fatal("empty range lookup returned")
}
