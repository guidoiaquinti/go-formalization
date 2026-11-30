package abt

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

type metadataEntry struct {
	Key  int32
	Data uint8
}

func TestGoLeanABTNodeMeta(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_ABT_NODE_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	var words [6]byte
	data := func(id uint8) any {
		if id == 0 {
			return nil
		}
		return &words[id]
	}
	token := func(v any) int {
		if v == nil {
			return 0
		}
		for i := 1; i < len(words); i++ {
			if v == &words[i] {
				return i
			}
		}
		t.Fatal("invalid payload pointer")
		return -1
	}
	wire := func(k int32, v any) string { return fmt.Sprintf("%d:%d", k, token(v)) }
	entry := func(n *node32) string {
		if n == nil {
			return wire(NOT_KEY32, nil)
		}
		return wire(n.key, n.data)
	}
	summary := func(n *node32) string {
		if n == nil {
			return "-"
		}
		return fmt.Sprintf("%s:%d:%s:%s", entry(n), n.height_, entry(n.left), entry(n.right))
	}
	for row := 0; ; row++ {
		var c struct {
			Query            int32
			Upper, Inclusive bool
			Entries          []metadataEntry
			Want             string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned AVL node rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		nodes := make(map[int32]*node32, len(c.Entries))
		var build func([]metadataEntry) (*node32, int8)
		build = func(es []metadataEntry) (*node32, int8) {
			if len(es) == 0 {
				return nil, 0
			}
			i := (len(es) - 1) / 2
			if c.Upper {
				i = len(es) / 2
			}
			left, hl := build(es[:i])
			right, hr := build(es[i+1:])
			e := es[i]
			n := &node32{left: left, right: right, key: e.Key, data: data(e.Data), height_: 1 + max(hl, hr)}
			nodes[n.key] = n
			return n, n.height_
		}
		root, _ := build(c.Entries)
		fresh := makeNode(max(c.Query, math.MinInt32+1))
		leaf, copyWire := "-", "-"
		var visit []string
		if root != nil {
			leaf = fmt.Sprint(root.isLeaf())
			root.visitInOrder(func(k int32, v any) { visit = append(visit, wire(k, v)) })
			copied := root.copy()
			if copied == root || copied.left != root.left || copied.right != root.right || copied.data != root.data {
				t.Fatalf("row %d: shallow-copy metadata identity mismatch", row)
			}
			copyWire = summary(copied)
		}
		checked := func(n *node32) string {
			if n != nil && n != nodes[n.key] {
				t.Fatalf("row %d: lookup returned a different node identity", row)
			}
			return entry(n)
		}
		got := strings.Join([]string{summary(fresh), fmt.Sprint(token(root.nilOrData())), wire(root.nilOrKeyAndData()),
			fmt.Sprint(root.height()), leaf, strings.Join(visit, ","), checked(root.find(c.Query)), checked(root.min()),
			checked(root.max()), checked(root.glb(c.Query, c.Inclusive)), checked(root.lub(c.Query, c.Inclusive)), copyWire}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
