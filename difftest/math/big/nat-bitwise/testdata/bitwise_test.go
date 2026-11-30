package big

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
	"unsafe"
)

func TestGoLeanNatBitwise(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_BITWISE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := gob.NewDecoder(bufio.NewReader(f))
	build := func(words []uint64) nat {
		out := make(nat, len(words))
		for i, w := range words {
			out[i] = Word(w)
		}
		return out
	}
	wire := func(b nat) string {
		cells := make([]string, len(b))
		for i, w := range b {
			cells[i] = strconv.FormatUint(uint64(w), 10)
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y, Backing []uint64
			Tag, Length   int
			Nil           bool
			Want          string
		}
		if err := r.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned nat bitwise rows", row)
				return
			}
			t.Fatal(err)
		}
		var actual []string
		for _, op := range []func(nat, nat, nat) nat{nat.and, nat.andNot, nat.or, nat.xor} {
			xBack := build(append(slices.Clone(c.X), 91, 92))
			yBack := build(append(slices.Clone(c.Y), 93, 94))
			x, y := xBack[:len(c.X)], yBack[:len(c.Y)]
			if c.Tag >= 3 {
				y, yBack = x, xBack
			}
			zBack := build(c.Backing)
			if c.Nil {
				zBack = nil
			}
			z := zBack[:c.Length]
			switch c.Tag {
			case 1, 4:
				z, zBack = x, xBack
			case 2:
				z, zBack = y, yBack
			}
			oldX, oldY := slices.Clone(xBack), slices.Clone(yBack)
			res := op(z, x, y)
			reused := unsafe.SliceData(res) == unsafe.SliceData(zBack)
			if (c.Tag != 1 && c.Tag != 4 || !reused) && !slices.Equal(xBack, oldX) {
				t.Fatal("changed an independent first input")
			}
			if (c.Tag != 2 && c.Tag != 4 || !reused) && !slices.Equal(yBack, oldY) {
				t.Fatal("changed an independent second input")
			}
			actual = append(actual, fmt.Sprintf("%d:%t:%t:%s:%s", len(res), res == nil, reused, wire(res[:cap(res)]), wire(zBack)))
		}
		if got := strings.Join(actual, "|"); got != c.Want {
			t.Fatalf("row %d %+v: native gave %q", row, c, got)
		}
	}
}
