package ssagen

import (
	"cmd/compile/internal/ssa"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBlockHeap(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_BLOCK_HEAP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var owned [9]ssa.Block
	tags := map[*ssa.Block]int{}
	for i := range owned {
		owned[i].ID = ssa.ID(i % 4)
		tags[&owned[i]] = i
	}
	wire := func(values []*ssa.Block) string {
		parts := make([]string, len(values))
		for j, v := range values {
			id, ok := tags[v]
			if !ok {
				t.Fatalf("unexpected pointer %p", v)
			}
			parts[j] = strconv.Itoa(id)
		}
		return strings.Join(parts, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			I, J, Extra, Spare int
			Depth              [4]int32
			Values             []int
			Want               string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned block-heap rows", row)
				return
			}
			t.Fatal(err)
		}
		makeHeap := func() (blockHeap, []*ssa.Block) {
			n := len(c.Values)
			var storage []*ssa.Block
			if n+c.Spare != 0 {
				storage = make([]*ssa.Block, n+c.Spare)
			}
			for i, v := range c.Values {
				storage[i] = &owned[v]
			}
			for i := n; i < len(storage); i++ {
				storage[i] = &owned[8]
			}
			return blockHeap{a: storage[:n], level: c.Depth[:]}, storage
		}
		h, storage := makeHeap()
		n := len(c.Values)
		length := h.Len()
		less, swapped, popped := "-", "-", "-"
		if n > 0 {
			less = strconv.FormatBool(h.Less(c.I, c.J))
			old := wire(storage[n:])
			h.Swap(c.I, c.J)
			if &h.a[0] != &storage[0] || wire(storage[n:]) != old {
				t.Fatal("swap changed backing")
			}
			swapped = wire(h.a)
			h, storage = makeHeap()
			old = wire(storage)
			last := h.Pop().(*ssa.Block)
			if cap(h.a) != cap(storage) || &h.a[:cap(h.a)][0] != &storage[0] || wire(storage) != old {
				t.Fatal("pop modified the old backing")
			}
			popped = fmt.Sprintf("%d:%s", tags[last], wire(h.a))
		}
		h, storage = makeHeap()
		old := wire(storage)
		h.Push(&owned[c.Extra])
		reused := len(storage) > 0 && &h.a[0] == &storage[0]
		if !reused && old != wire(storage) {
			t.Fatal("push changed the previous backing after growth")
		}
		if reused {
			for _, v := range storage[n+1:] {
				if v != &owned[8] {
					t.Fatal("push changed spare storage")
				}
			}
		}
		if got := fmt.Sprintf("%d|%s|%s|%s:%t|%s", length, less, swapped, wire(h.a), reused, popped); got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
