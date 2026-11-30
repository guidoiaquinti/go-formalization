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

type opsFixture struct {
	Size, Index int32
	A, B        []uint32
	Want        string
}

func opsWire(words []uint32) string {
	out := make([]string, len(words))
	for i, word := range words {
		out[i] = strconv.FormatUint(uint64(word), 10)
	}
	return strings.Join(out, ",")
}

func TestGoLeanBitVecOperations(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_COMPILER_BITVEC_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c opsFixture
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned native vector rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		a, b := BitVec{c.Size, c.A}, BitVec{c.Size, c.B}
		get, set, unset := "-", "-", "-"
		if c.Size > 0 {
			get = strconv.FormatBool(a.Get(c.Index))
			with, without := BitVec{c.Size, slices.Clone(c.A)}, BitVec{c.Size, slices.Clone(c.A)}
			with.Set(c.Index)
			without.Unset(c.Index)
			set, unset = opsWire(with.B), opsWire(without.B)
		}
		cleared := BitVec{c.Size, slices.Clone(c.A)}
		cleared.Clear()
		got := fmt.Sprintf("%t|%s|%s|%s|%t|%d|%s|%s", a.Eq(b), get, set, unset, a.IsEmpty(), a.Count(), a.String(), opsWire(cleared.B))
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q oracle %q", row, c, got, c.Want)
		}
	}
}
