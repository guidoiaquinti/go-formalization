package types

import (
	"fmt"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGoLeanNamedResolveUnderlying(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("example.org/fixture", "fixture")
	check := NewChecker(&Config{}, fset, pkg, nil)
	terminals := []Type{
		Typ[Int], Typ[String], Typ[Bool], NewSlice(Typ[Int]),
		NewStruct([]*Var{NewField(token.NoPos, pkg, "Value", Typ[Bool], false)}, nil),
	}
	code := func(typ Type) int {
		t.Helper()
		if typ == nil {
			return -1
		}
		for id, terminal := range terminals {
			if typ == terminal {
				return id
			}
		}
		t.Fatalf("unexpected underlying type identity %v", typ)
		return -2
	}
	var rows strings.Builder
	for id, terminal := range terminals {
		for length := 1; length <= 8; length++ {
			for layout := range 3 {
				for prewarm := 0; prewarm <= length; prewarm++ {
					nodes := make([]*Named, length)
					rhs := terminal
					for i := length - 1; i >= 0; i-- {
						if layout == 1 && i%2 == 0 || layout == 2 {
							rhs = NewAlias(NewTypeName(token.NoPos, pkg, "Alias", nil), rhs)
						}
						node := check.newNamed(NewTypeName(token.NoPos, pkg, "N", nil), rhs, nil)
						node.unpack()
						nodes[i], rhs = node, node
					}
					if prewarm < length {
						nodes[prewarm].resolveUnderlying()
					}
					fmt.Fprint(&rows, id)
					for _, node := range nodes {
						fmt.Fprintf(&rows, " %d", code(node.underlying))
					}
					rows.WriteByte('|')
					for repeat := range 2 {
						if repeat != 0 {
							rows.WriteByte(';')
						}
						nodes[0].resolveUnderlying()
						output := make([]string, len(nodes))
						for i, node := range nodes {
							output[i] = strconv.Itoa(code(node.underlying))
							if atomic.LoadUint32(&node.state_) != uint32(lazyLoaded|unpacked|hasMethods|hasUnder) ||
								node.check != check {
								t.Fatal("resolution changed flags outside hasUnder or detached the checker")
							}
						}
						fmt.Fprint(&rows, strings.Join(output, ","))
					}
					fmt.Fprintln(&rows)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_RESOLVE_UNDERLYING_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
