package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"regexp/syntax"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type node struct {
	Op, Flags, Min, Max, Cap int
	Runes                    []rune
	Children                 []int
	Name                     string
}
type fixture struct {
	X, Y    int
	Nodes   []node
	Initial []string
	Want    string
}
type literal struct {
	fixture
	altered string
}

func main() {
	names := func(values ...string) string {
		fields := make([]string, len(values))
		for i, s := range values {
			octets := make([]string, len(s))
			for j, b := range []byte(s) {
				octets[j] = strconv.Itoa(int(b))
			}
			fields[i] = strings.Join(octets, ",")
		}
		return fmt.Sprintf("%d:%s", len(values), strings.Join(fields, ";"))
	}
	makeNode := func(op syntax.Op, flags syntax.Flags, runes []rune, children ...int) node {
		return node{Op: int(op), Flags: int(flags), Runes: runes, Children: children}
	}
	capNode := func(cap int, name string) node { return node{Op: int(syntax.OpCapture), Cap: cap, Name: name} }
	status := func(equal, max, all, fill string) string { return strings.Join([]string{equal, max, all, fill}, "|") }
	root := func(children ...int) node { return makeNode(syntax.OpConcat, 0, nil, children...) }
	empty := names("")
	unchanged := ":" + names("Q")
	cases := []literal{
		{fixture{-1, -1, nil, []string{"Q"}, status("true", "panic:nil receiver", "panic:nil receiver", "nil receiver:"+names("Q"))},
			status("false", "panic:nil receiver", "panic:nil receiver", "nil receiver:"+names("Q"))},
		{fixture{0, 1, []node{makeNode(syntax.OpLiteral, syntax.FoldCase, []rune{'k'}), makeNode(syntax.OpLiteral, syntax.FoldCase|syntax.NonGreedy, []rune{'k'})}, []string{"Q"}, status("true", "0", empty, unchanged)}, status("false", "0", empty, unchanged)},
		{fixture{0, 1, []node{makeNode(syntax.OpEndText, syntax.WasDollar, nil), makeNode(syntax.OpEndText, 0, nil)}, []string{"Q"}, status("false", "0", empty, unchanged)}, status("true", "0", empty, unchanged)},
		{fixture{0, 1, []node{makeNode(syntax.OpStar, syntax.NonGreedy, nil), makeNode(syntax.OpStar, 0, nil)}, []string{"Q"}, status("false", "0", empty, unchanged)}, status("panic:bounds", "0", empty, unchanged)},
		{fixture{0, 1, []node{makeNode(syntax.OpStar, 0, nil), makeNode(syntax.OpStar, 0, nil)}, []string{"Q"}, status("panic:bounds", "0", empty, unchanged)}, status("true", "0", empty, unchanged)},
		{fixture{0, 1, []node{root(2, 3), root(3, 2), makeNode(syntax.OpLiteral, 0, []rune{'x'}), makeNode(syntax.OpLiteral, 0, []rune{'y'})}, nil, status("false", "0", empty, ":"+names())}, status("true", "0", empty, ":"+names())},
		{fixture{0, -1, []node{root(1, 2, 3), capNode(1, "a\xff"), capNode(3, "fail"), capNode(0, "late")}, []string{"Z", "old"}, status("false", "3", names("late", "a\xff", "", "fail"), "bounds:"+names("Z", "a\xff"))}, status("false", "3", names("late", "a\xff", "", "fail"), "bounds:"+names("Z", "old"))},
		{fixture{0, -1, []node{root(1, -1, 2), capNode(1, "a"), capNode(0, "late")}, []string{"Z", "old"}, status("false", "panic:nil receiver", "panic:nil receiver", "nil receiver:"+names("Z", "a"))}, status("false", "panic:nil receiver", "panic:nil receiver", "nil receiver:"+names("late", "a"))},
		{fixture{0, -1, []node{root(1, 2, 1), capNode(1, "a"), capNode(1, "b")}, []string{"Z", "old"}, status("false", "1", names("", "a"), ":"+names("Z", "a"))}, status("false", "1", names("", "b"), ":"+names("Z", "b"))},
		{fixture{0, -1, []node{capNode(-3, "x")}, []string{"Q"}, status("false", "-3", "panic:negative length", "bounds:"+names("Q"))}, status("false", "0", "panic:bounds", "bounds:"+names("Q"))},
		{fixture{0, -1, []node{capNode(-1, "x")}, []string{"Q"}, status("false", "-1", "panic:bounds", "bounds:"+names("Q"))}, status("false", "-1", "panic:negative length", "bounds:"+names("Q"))},
	}
	f, err := os.CreateTemp("", "go-lean-regexp-tree-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire strings.Builder
	field := func(s string) {
		fmt.Fprint(&wire, " ", len(s))
		for _, b := range []byte(s) {
			fmt.Fprint(&wire, " ", b)
		}
	}
	for _, c := range cases {
		fmt.Fprint(&wire, c.X, " ", c.Y, " ", len(c.Nodes), " ", len(c.Initial))
		for _, s := range c.Initial {
			field(s)
		}
		for _, n := range c.Nodes {
			fmt.Fprint(&wire, " ", n.Op, " ", n.Flags, " ", n.Min, " ", n.Max, " ", n.Cap, " ", len(n.Runes), " ", len(n.Children))
			for _, r := range n.Runes {
				fmt.Fprint(&wire, " ", r)
			}
			for _, k := range n.Children {
				fmt.Fprint(&wire, " ", k)
			}
			field(n.Name)
		}
		fmt.Fprintln(&wire)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-regexp-syntax-tree-metadata", len(cases), strings.NewReader(wire.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_REGEXP_TREE_METADATA", f.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanTreeMetadata", "difftest/regexp/syntax/tree-metadata/testdata/tree_test.go"))
	fmt.Printf("passed %d literal tree observations and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
