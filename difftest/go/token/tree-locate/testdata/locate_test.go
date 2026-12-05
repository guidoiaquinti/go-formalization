package token

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanTreeLocate(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_TREE_LOCATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	file := bufio.NewReader(input)
	for row := 0; ; row++ {
		var base, size, present, shift, start, end, wantStart, wantEnd, sign, found, parent, field int
		n, err := fmt.Fscan(file, &base, &size, &present, &shift, &start, &end, &wantStart, &wantEnd, &sign, &found, &parent, &field)
		if n == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if got := (&File{base: base, size: size}).key(); got != (key{wantStart, wantEnd}) {
			t.Fatalf("row %d: File.key = %v, want %v", row, got, key{wantStart, wantEnd})
		}
		query, rootKey := key{start, end}, key{shift + 10, shift + 12}
		if got := compareKey(query, rootKey); got != sign {
			t.Fatalf("row %d: compareKey(%v,%v) = %d, want %d", row, query, rootKey, got, sign)
		}
		var tree tree
		nodes := [4]*node{nil, {key: rootKey}, {key: key{shift + 1, shift + 4}}, {key: key{shift + 20, shift + 30}}}
		if present == 1 {
			tree.root = nodes[1]
			nodes[1].left, nodes[1].right = nodes[2], nodes[3]
			nodes[2].parent, nodes[3].parent = nodes[1], nodes[1]
		}
		loc, up := tree.locate(query)
		wantLink := &tree.root
		if field == 1 {
			wantLink = &nodes[parent].left
		} else if field == 2 {
			wantLink = &nodes[parent].right
		}
		if loc != wantLink || *loc != nodes[found] || up != nodes[parent] {
			t.Fatalf("row %d: locate returned incorrect link, contents or parent (want field %d, found %d, parent %d)", row, field, found, parent)
		}
	}
}
