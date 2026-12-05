package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerSingleIndexReview(t *testing.T) {
	const source = "\n\t索引[one, /* two starts on the next line */\n map[byte]*pkg.T, third, fourth,]"
	const second = "map[byte]*pkg.T"
	for _, tc := range []struct {
		name       string
		length     int
		emptyNil   bool
		code       Code
		start, end int
		message    string
	}{
		{"nil list", 0, true, InvalidSyntaxTree, strings.Index(source, "索引"), len(source), "with 0 indices"},
		{"empty list", 0, false, InvalidSyntaxTree, strings.Index(source, "索引"), len(source), "with 0 indices"},
		{"first node only", 1, false, 0, 0, 0, ""},
		{"four nodes", 4, false, InvalidIndex, strings.Index(source, second), strings.Index(source, second) + len(second), "more than one index"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			expr, err := parser.ParseExprFrom(fset, "input.go", source, 0)
			if err != nil {
				t.Fatal(err)
			}
			original := expr.(*ast.IndexListExpr)
			first := original.Indices[0]
			wrapper := unpackIndexedExpr(original)
			wrapper.indices = wrapper.indices[:tc.length]
			if tc.emptyNil {
				wrapper.indices = nil
			}
			before := slices.Clone(wrapper.indices)
			var diagnostics []Error
			conf := Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}
			checker := NewChecker(&conf, fset, NewPackage("probe/index", "fixture"), nil)
			actual := checker.singleIndex(wrapper)
			if tc.length == 0 && actual != nil || tc.length > 0 && actual != first {
				t.Fatalf("returned node %p, original first %p", actual, first)
			}
			if !slices.Equal(wrapper.indices, before) || (wrapper.indices == nil) != tc.emptyNil {
				t.Fatal("index wrapper changed")
			}
			if tc.code == 0 {
				if len(diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diagnostics)
				}
				return
			}
			if len(diagnostics) != 1 {
				t.Fatalf("diagnostic count %d", len(diagnostics))
			}
			d := diagnostics[0]
			if d.go116code != tc.code || !strings.Contains(d.Msg, tc.message) {
				t.Fatalf("unexpected diagnostic: %+v", d)
			}
			at := func(p token.Pos) int { return fset.Position(p).Offset }
			if at(d.Pos) != tc.start || at(d.go116start) != tc.start || at(d.go116end) != tc.end {
				t.Fatalf("got offsets %d:%d:%d, want %d:%d:%d", at(d.Pos), at(d.go116start), at(d.go116end), tc.start, tc.start, tc.end)
			}
		})
	}
}
