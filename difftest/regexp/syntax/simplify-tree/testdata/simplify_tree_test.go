package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type goLeanSimplifyNode struct {
	Op            uint8
	Flags         uint16
	Min, Max, Cap int
	Runes         []rune
	Children      []int
}

type goLeanSimplifyFixture struct {
	Nodes                        []goLeanSimplifyNode
	Root, Unary, Child, Original int
	Flags                        uint16
	Want                         string
}

func goLeanRenderTree(nodes []Regexp, result *Regexp) string {
	seen := make(map[*Regexp]string)
	next := 0
	var render func(*Regexp) string
	render = func(r *Regexp) string {
		if r == nil {
			return "-"
		}
		if key, ok := seen[r]; ok {
			return key
		}
		key := ""
		for i := range nodes {
			if r == &nodes[i] {
				key = fmt.Sprintf("o%d", i)
				break
			}
		}
		if key == "" {
			key = fmt.Sprintf("n%d", next)
			next++
		}
		seen[r] = key
		var runes, names, sub []string
		for _, value := range r.Rune {
			runes = append(runes, strconv.Itoa(int(value)))
		}
		for i := range len(r.Name) {
			names = append(names, strconv.Itoa(int(r.Name[i])))
		}
		for _, child := range r.Sub {
			sub = append(sub, render(child))
		}
		return fmt.Sprintf("%s=%d,%d,%d,%d,%d:%s:%s[%s]", key, r.Op, r.Flags, r.Min, r.Max, r.Cap,
			strings.Join(runes, ","), strings.Join(names, ","), strings.Join(sub, ";"))
	}
	return render(result)
}

func goLeanSimplifyReceipt(nodes []Regexp, call func() *Regexp) (result string) {
	defer func() {
		if p := recover(); p != nil {
			r, ok := p.(runtime.Error)
			if !ok {
				panic(p)
			}
			switch {
			case strings.Contains(r.Error(), "index out of range"):
				result = "panic:bounds"
			case strings.Contains(r.Error(), "nil pointer dereference"):
				result = "panic:nil pointer"
			default:
				panic(p)
			}
		}
	}()
	return goLeanRenderTree(nodes, call())
}

func TestGoLeanSimplifyTree(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REGEXP_SIMPLIFY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for n := 0; ; n++ {
		var row goLeanSimplifyFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		nodes := make([]Regexp, len(row.Nodes))
		at := func(index int) *Regexp {
			if index < 0 {
				return nil
			}
			return &nodes[index]
		}
		for i, r := range row.Nodes {
			node := Regexp{Op: Op(r.Op), Flags: Flags(r.Flags), Min: r.Min, Max: r.Max, Cap: r.Cap, Name: "x", Rune: r.Runes}
			for _, child := range r.Children {
				node.Sub = append(node.Sub, at(child))
			}
			nodes[i] = node
		}
		before := make([]string, len(nodes))
		for i := range nodes {
			before[i] = goLeanRenderTree(nodes, &nodes[i])
		}
		first := goLeanSimplifyReceipt(nodes, func() *Regexp { return at(row.Root).Simplify() })
		second := goLeanSimplifyReceipt(nodes, func() *Regexp {
			return simplify1(Op(row.Unary), Flags(row.Flags), at(row.Child), at(row.Original))
		})
		for i, want := range before {
			if got := goLeanRenderTree(nodes, &nodes[i]); got != want {
				t.Fatalf("row %d: original %d changed", n, i)
			}
		}
		if got := first + "|" + second; got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
