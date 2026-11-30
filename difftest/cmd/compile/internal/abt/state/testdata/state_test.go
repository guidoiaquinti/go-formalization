package abt

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type stateEntry struct {
	Key  int32
	Data uint8
}

func TestGoLeanABTState(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_ABT_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	var payloads [6]byte
	data := func(i uint8) any {
		if i == 0 {
			return nil
		}
		return &payloads[i]
	}
	id := func(value any) int {
		if value == nil {
			return 0
		}
		for i := 1; i < len(payloads); i++ {
			if value == &payloads[i] {
				return i
			}
		}
		t.Fatal("unexpected payload")
		return -1
	}
	pair := func(k int32, v any) string { return fmt.Sprintf("%d:%d", k, id(v)) }
	state := func(tree *T) string {
		var parts []string
		tree.VisitInOrder(func(key int32, value any) { parts = append(parts, pair(key, value)) })
		return fmt.Sprintf("%d:%s", tree.Size(), strings.Join(parts, ","))
	}
	for row := 0; ; row++ {
		var c struct {
			Key      int32
			Data     uint8
			Inserted []stateEntry
			Want     string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned AVL state rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		build := func() *T {
			z := new(T)
			for _, e := range c.Inserted {
				z.Insert(e.Key, data(e.Data))
			}
			return z
		}
		inserted, deleted, low, high := build(), build(), build(), build()
		old, removed := inserted.Insert(c.Key, data(c.Data)), deleted.Delete(c.Key)
		lo, hi := pair(low.DeleteMin()), pair(high.DeleteMax())
		original := build()
		clone := original.Copy()
		if clone == original || clone.root != original.root {
			t.Fatalf("row %d: copy identity or root sharing mismatch", row)
		}
		before := state(clone)
		clone.Insert(c.Key, data(c.Data))
		it := original.Iterator()
		var trace []string
		for i := 0; i < original.Size()+2; i++ {
			done := it.Done()
			trace = append(trace, fmt.Sprintf("%t:%s", done, pair(it.Next())))
		}
		got := fmt.Sprintf("%d/%s|%s/%s/%s|%d/%s|%s/%s|%s/%s|%s", id(old), state(inserted),
			before, state(original), state(clone), id(removed), state(deleted), lo, state(low), hi, state(high), strings.Join(trace, ","))
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
