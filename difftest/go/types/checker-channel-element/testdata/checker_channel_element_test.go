package types

import (
	"bufio"
	"fmt"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerChannelElement(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_CHANNEL_ELEMENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	pkg := NewPackage("probe/channel", "channel")
	var diagnostics []Error
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, pkg, nil)
	namedElem := NewNamed(NewTypeName(token.NoPos, pkg, "NamedInt", nil), Typ[Int], nil)
	elements := []Type{Typ[Int], Typ[Bool], Typ[String], namedElem}
	directions := []ChanDir{SendRecv, SendOnly, RecvOnly}
	directionID := map[ChanDir]int{SendRecv: 0, SendOnly: 1, RecvOnly: 2}
	elementID := func(typ Type) int {
		t.Helper()
		for i, elem := range elements {
			if Identical(typ, elem) {
				return i + 1
			}
		}
		t.Fatalf("unexpected element type %v", typ)
		return 0
	}
	var choices []Type
	for _, elem := range elements {
		for _, dir := range directions {
			choices = append(choices, NewChan(dir, elem))
		}
	}
	choices = append(choices,
		NewNamed(NewTypeName(token.NoPos, pkg, "NamedChannelA", nil), NewChan(SendRecv, Typ[Int]), nil),
		NewNamed(NewTypeName(token.NoPos, pkg, "NamedChannelB", nil), NewChan(SendRecv, Typ[Int]), nil),
		Typ[Int],
	)
	type profile struct {
		operand Type
		terms   []Type
	}
	generic := func(descriptors ...Type) profile {
		var embeddeds []Type
		if len(descriptors) > 0 {
			terms := make([]*Term, len(descriptors))
			for i, typ := range descriptors {
				terms[i] = NewTerm(false, typ)
			}
			embeddeds = []Type{NewUnion(terms)}
		}
		constraint := NewInterfaceType(nil, embeddeds).Complete()
		param := NewTypeParam(NewTypeName(token.NoPos, pkg, "T", nil), constraint)
		return profile{param, descriptors}
	}
	profiles := []profile{generic()}
	for i, first := range choices {
		profiles = append(profiles, profile{first, []Type{first}}, generic(first))
		for j, second := range choices {
			if i != j {
				profiles = append(profiles, generic(first, second))
			}
		}
	}
	profiles = append(profiles,
		generic(choices[0], choices[12], choices[13]),
		generic(choices[0], choices[3], choices[1]),
		generic(choices[0], choices[1], choices[3]),
	)
	for _, p := range profiles {
		var terms strings.Builder
		for _, typ := range p.terms {
			if ch, ok := typ.Underlying().(*Chan); ok {
				fmt.Fprintf(&terms, " %d %d", directionID[ch.Dir()], elementID(ch.Elem()))
			} else {
				terms.WriteString(" 3 0")
			}
		}
		for _, offset := range []int{0, 2, 5} {
			e, err := parser.ParseExprFrom(fs, "channel.go", strings.Repeat(" ", offset)+"X", 0)
			if err != nil {
				t.Fatal(err)
			}
			for op := 0; op < 2; op++ {
				x := operand{mode_: variable, typ_: p.operand, expr: e}
				got := check.chanElem(e, &x, op == 1)
				result := ""
				if got != nil {
					if len(diagnostics) != 0 {
						t.Fatalf("successful channel operation produced %v", diagnostics)
					}
					result = fmt.Sprintf("elem:%d", elementID(got))
				} else {
					if len(diagnostics) != 1 {
						t.Fatalf("failed channel operation produced %v", diagnostics)
					}
					d := diagnostics[0]
					label := map[Code]string{InvalidSend: "send", InvalidReceive: "receive"}[d.go116code]
					cause := ""
					for _, entry := range [][2]string{
						{"no specific channel type", "no-specific"}, {"non-channel", "non-channel"},
						{"send-only channel", "send-only"}, {"receive-only channel", "receive-only"},
						{"different element types", "element"},
					} {
						if strings.Contains(d.Msg, entry[0]) {
							cause = entry[1]
							break
						}
					}
					if label == "" || cause == "" {
						t.Fatalf("unexpected channel diagnostic %v", d)
					}
					result = fmt.Sprintf("%s:%s@%d", label, cause, fs.Position(d.Pos).Offset)
				}
				if x.typ() != p.operand || x.expr != e || x.mode() != variable {
					t.Fatalf("chanElem changed its input operand: %v", x)
				}
				diagnostics = diagnostics[:0]
				check.firstErr = nil
				fmt.Fprintf(rows, "%d %d%s|%s\n", op, offset, terms.String(), result)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
