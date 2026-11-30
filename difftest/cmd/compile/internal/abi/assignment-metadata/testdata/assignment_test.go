package abi

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type assignmentFixture struct {
	In, Out []int32
	Meta    [11]int
	Want    string
}

func makeAssignments(offsets []int32, capacity, nilFlag int) []ABIParamAssignment {
	if nilFlag != 0 {
		return nil
	}
	a := make([]ABIParamAssignment, len(offsets), capacity)
	for i, value := range offsets {
		a[i] = ABIParamAssignment{offset: value}
	}
	return a
}

func assignmentWire(x []ABIParamAssignment) string {
	words := make([]string, len(x))
	for i, a := range x {
		words[i] = strconv.FormatInt(int64(a.offset), 10)
	}
	return fmt.Sprintf("%t:%d:%s", x == nil, cap(x), strings.Join(words, ","))
}

func TestGoLeanABIAssignmentMetadata(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ABI_ASSIGNMENT_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c assignmentFixture
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned ABI assignment rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.Meta
		in, out := makeAssignments(c.In, v[1], v[2]), makeAssignments(c.Out, v[3], v[4])
		r := ABIParamResultInfo{inparams: in, outparams: out}
		observedIn, observedOut := r.InParams(), r.OutParams()
		if cap(in) > 0 && unsafe.SliceData(observedIn) != unsafe.SliceData(in) ||
			cap(out) > 0 && unsafe.SliceData(observedOut) != unsafe.SliceData(out) {
			t.Fatalf("row %d: backing identity changed", row)
		}
		inAt, outAt := "-", "-"
		if len(in) > 0 {
			got := r.InParam(v[5])
			if got != &in[v[5]] {
				t.Fatalf("row %d: wrong incoming pointer", row)
			}
			inAt = strconv.FormatInt(int64(got.offset), 10)
		}
		if len(out) > 0 {
			got := r.OutParam(v[6])
			if got != &out[v[6]] {
				t.Fatalf("row %d: wrong outgoing pointer", row)
			}
			outAt = strconv.FormatInt(int64(got.offset), 10)
		}
		assignment := ABIParamAssignment{offset: int32(v[7])}
		counts := RegAmounts{intRegs: v[8], floatRegs: v[9]}
		got := strings.Join([]string{assignmentWire(observedIn), assignmentWire(observedOut), inAt, outAt,
			strconv.FormatInt(int64(assignment.Offset()), 10), counts.regString(RegIndex(v[10]))}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
