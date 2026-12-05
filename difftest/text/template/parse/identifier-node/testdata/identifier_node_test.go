package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func identifierObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func identifierByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanIdentifierNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_IDENTIFIER_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	treeID := map[*Tree]int{nil: 0, trees[1]: 1, trees[2]: 2}
	emit := func(present, hasBuilder, kind, pos, tree, newPos, newTree int, initial, ident string) {
		t.Helper()
		newNode := func() *IdentifierNode {
			if present == 0 {
				return nil
			}
			return &IdentifierNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Ident: ident}
		}
		node := newNode()
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := identifierObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := identifierObserve(node.String)
		foundTree, treePanic := identifierObserve(node.tree)
		copy, copyPanic := identifierObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, tree,
			newPos, newTree, len(initial))
		for _, raw := range []string{initial, ident} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, identifierByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", identifierByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != trees[tree] {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		writeNode := func(mutated, original *IdentifierNode, panicked bool) {
			t.Helper()
			if panicked {
				fmt.Fprint(out, "~panic")
				return
			}
			id, known := treeID[mutated.tr]
			if !known {
				t.Fatal("operation returned an unexpected tree pointer")
			}
			fmt.Fprintf(out, "~%d,%d,%d,%t:%s", mutated.NodeType, mutated.Pos, id,
				mutated == original, identifierByteWire(mutated.Ident))
		}
		if copyPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fresh := copy.(*IdentifierNode)
			writeNode(fresh, node, false)
			fresh.Ident = "changed:" + ident
			if node.Ident != ident {
				t.Fatal("changing the copy modified the source text")
			}
		}
		node = newNode()
		positioned, posPanic := identifierObserve(func() *IdentifierNode { return node.SetPos(Pos(newPos)) })
		if !posPanic && node.Pos != Pos(newPos) {
			t.Fatal("SetPos did not mutate the source")
		}
		writeNode(positioned, node, posPanic)
		node = newNode()
		attached, treeSetPanic := identifierObserve(func() *IdentifierNode { return node.SetTree(trees[newTree]) })
		if !treeSetPanic && node.tr != trees[newTree] {
			t.Fatal("SetTree did not mutate the source")
		}
		writeNode(attached, node, treeSetPanic)
		constructed, other := NewIdentifier(ident), NewIdentifier(ident)
		if constructed == nil || other == nil || constructed == other {
			t.Fatal("NewIdentifier did not return fresh non-nil nodes")
		}
		writeNode(constructed, other, false)
		fmt.Fprintln(out)
	}

	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				for newTree := range trees {
					emit(present, builder, -1, math.MinInt, tree, math.MaxInt, newTree, "prefix\x00", "\xff")
					emit(present, builder, 9, math.MaxInt, tree, math.MinInt, newTree, "", "")
					emit(present, builder, 10, 0, tree, 0, newTree, "pre", "identifier")
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), int(random.Uint64()), random.IntN(len(trees)), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
