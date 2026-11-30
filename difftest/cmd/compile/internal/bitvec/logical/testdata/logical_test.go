package bitvec

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanVectorLogical(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_VECTOR_LOGICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			N, I, M int32
			A, B, C []uint32
			Want    string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned vector observations", row)
				return
			}
			t.Fatal(err)
		}
		a, b := BitVec{c.N, c.A}, BitVec{c.N, c.B}
		copied := BitVec{c.N, slices.Clone(c.A)}
		copied.Copy(BitVec{c.M, c.C})
		inverted := BitVec{c.N, slices.Clone(c.A)}
		inverted.Not()
		binary := func(op func(BitVec, BitVec, BitVec)) string {
			result := BitVec{c.N, make([]uint32, len(c.A))}
			left, right := BitVec{c.N, slices.Clone(c.A)}, BitVec{c.N, slices.Clone(c.B)}
			op(result, a, b)
			op(left, left, b)
			op(right, a, right)
			if !slices.Equal(result.B, left.B) || !slices.Equal(result.B, right.B) {
				t.Fatal("in-place alias results differ")
			}
			return logicalWire(result.B)
		}
		got := strings.Join([]string{logicalWire(copied.B), binary(BitVec.Or), binary(BitVec.And),
			binary(BitVec.AndNot), logicalWire(inverted.B), strconv.FormatInt(int64(a.Next(c.I)), 10)}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q, expected %q", row, c, got, c.Want)
		}
	}
}

func logicalWire(values []uint32) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = fmt.Sprint(v)
	}
	return strings.Join(out, ",")
}
