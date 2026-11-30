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

type observedEntry struct {
	Key  int32
	Data uint8
}

func TestGoLeanABTObservations(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_ABT_OBSERVATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	var payloads [6]byte
	for row := 0; ; row++ {
		var c struct {
			Query    int32
			Inserted []observedEntry
			Want     string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned tree observation rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var tree T
		for _, e := range c.Inserted {
			var data any
			if e.Data != 0 {
				data = &payloads[e.Data]
			}
			tree.Insert(e.Key, data)
		}
		identity := func(data any) int {
			if data == nil {
				return 0
			}
			for i := 1; i < len(payloads); i++ {
				if data == &payloads[i] {
					return i
				}
			}
			t.Fatalf("row %d: unexpected payload identity", row)
			return -1
		}
		wire := func(key int32, data any) string { return fmt.Sprintf("%d:%d", key, identity(data)) }
		var visited []string
		tree.VisitInOrder(func(key int32, data any) { visited = append(visited, wire(key, data)) })
		got := strings.Join([]string{fmt.Sprint(tree.IsEmpty()), fmt.Sprint(tree.IsSingle()), fmt.Sprint(tree.Size()),
			strings.Join(visited, ","), fmt.Sprint(identity(tree.Find(c.Query))), wire(tree.Min()), wire(tree.Max()),
			wire(tree.Glb(c.Query)), wire(tree.GlbEq(c.Query)), wire(tree.Lub(c.Query)), wire(tree.LubEq(c.Query))}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
