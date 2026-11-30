package abt

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type equalityEntry struct{ Key, Value int32 }

func TestGoLeanABTEquality(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ABT_EQUALITY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	build := func(entries []equalityEntry) *T {
		tree := new(T)
		for _, e := range entries {
			tree.Insert(e.Key, e.Value)
		}
		return tree
	}
	for row := 0; ; row++ {
		var c struct {
			Left, Right   []equalityEntry
			Sharing, Mode int
			Want          string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned AVL equality rows", row)
				return
			}
			t.Fatal(err)
		}
		left := build(c.Left)
		right := left
		switch c.Sharing {
		case 0:
			right = build(c.Right)
		case 2:
			right = left.Copy()
		}
		marker := new(int)
		trace := func(run func(func(any, any) bool) bool) (transcript string) {
			var calls []string
			defer func() {
				if p := recover(); p != nil {
					if p != marker {
						panic(p)
					}
					transcript = "panic:" + strings.Join(calls, ",")
				}
			}()
			ok := run(func(x, y any) bool {
				a, b := x.(int32), y.(int32)
				calls = append(calls, fmt.Sprintf("%d:%d", a, b))
				switch c.Mode {
				case 0:
					return a == b
				case 1:
					return a&1 == b&1
				case 2:
					return a < b
				default:
					panic(marker)
				}
			})
			return fmt.Sprintf("%t:%s", ok, strings.Join(calls, ","))
		}
		top := trace(func(cmp func(any, any) bool) bool { return left.Equiv(right, cmp) })
		nodes := trace(func(cmp func(any, any) bool) bool { return left.root.equiv(right.root, cmp) })
		actual := fmt.Sprintf("%t|%s|%t|%s|%s", left.Equals(right), top, left.root.equals(right.root), nodes, left.String())
		if actual != c.Want {
			t.Fatalf("row %d %+v got %q", row, c, actual)
		}
	}
}
