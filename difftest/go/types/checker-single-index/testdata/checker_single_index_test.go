package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerSingleIndex(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_SINGLE_INDEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, NewPackage("probe/index", "fixture"), nil)
	position := func(p token.Pos) int { return fs.Position(p).Offset }
	run := func(text string, offset, emptyForm int) {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "index.go", strings.Repeat(" ", offset)+text, 0)
		if err != nil {
			t.Fatal(err)
		}
		indexed := unpackIndexedExpr(e)
		if indexed == nil {
			t.Fatalf("%s: expected parsed index expression", text)
		}
		switch emptyForm {
		case 1:
			indexed.indices = nil
		case 2:
			indexed.indices = make([]ast.Expr, 0)
		}
		before := *indexed
		oldIndices := slices.Clone(before.indices)
		fmt.Fprintf(rows, "%d %d", position(e.Pos()), position(e.End()))
		for i, child := range oldIndices {
			fmt.Fprintf(rows, " %d %d %d", i+1, position(child.Pos()), position(child.End()))
		}
		got := check.singleIndex(indexed)
		id := 0
		if got != nil {
			id = slices.Index(oldIndices, got) + 1
			if id == 0 {
				t.Fatalf("%s: returned node %v not shared with the input", text, got)
			}
		}
		if indexed.orig != before.orig || indexed.x != before.x || indexed.lbrack != before.lbrack ||
			indexed.rbrack != before.rbrack || (indexed.indices == nil) != (before.indices == nil) ||
			!slices.Equal(indexed.indices, oldIndices) {
			t.Fatalf("%s: singleIndex modified the input", text)
		}
		suffix := ""
		if len(diagnostics) > 1 {
			t.Fatalf("%s: unexpected diagnostics %v", text, diagnostics)
		}
		if len(diagnostics) == 1 {
			d := diagnostics[0]
			label := ""
			switch {
			case d.go116code == InvalidSyntaxTree && strings.Contains(d.Msg, "with 0 indices"):
				label = "empty"
			case d.go116code == InvalidIndex && strings.Contains(d.Msg, "more than one index"):
				label = "additional"
			default:
				t.Fatalf("%s: unexpected diagnostic %v", text, d)
			}
			suffix = fmt.Sprintf(":%s@%d:%d:%d", label, position(d.Pos), position(d.go116start), position(d.go116end))
		}
		fmt.Fprintf(rows, "|%d%s\n", id, suffix)
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	firstForms := []string{"0", "\"k\"", "n+1", "f()", "(z)"}
	moreForms := []string{"int", "pkg.T", "[]int", "*T", "map[string]int"}
	for _, base := range []string{"A", "pkg.A", "(A)"} {
		for _, offset := range []int{0, 2, 7} {
			for _, variant := range []int{1, 2} {
				run(base+"[0]", offset, variant)
			}
			for _, trailing := range []string{"", ","} {
				for _, a := range firstForms {
					run(base+"["+a+trailing+"]", offset, 0)
					for _, b := range moreForms {
						run(base+"["+a+", "+b+trailing+"]", offset, 0)
						for _, c := range moreForms {
							run(base+"["+a+", "+b+", "+c+trailing+"]", offset, 0)
						}
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
