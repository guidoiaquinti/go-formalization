package types

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type qualifiedOperandFixture struct {
	typ                    Type
	kind, canonical, empty int
	desc                   string
	spell                  func(Qualifier) (typ, bound string)
	typePackages           []*Package
	boundPackages          []*Package
}

func observeQualifiedOperand(x *operand, qualify Qualifier) (out string) {
	defer func() {
		if fault := recover(); fault != nil {
			if _, ok := fault.(runtime.Error); !ok {
				panic(fault)
			}
			out = "panic"
		}
	}()
	value := operandString(x, qualify)
	bytes := make([]string, len(value))
	for i := range len(value) {
		bytes[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(bytes, ",")
}

func TestGoLeanQualifiedOperandString(t *testing.T) {
	if isTypes2 {
		t.Fatal("expected pinned go/types branch")
	}
	a, b := NewPackage("example.org/alpha", "alpha"), NewPackage("example.net/beta", "beta")
	named := NewNamed(NewTypeName(token.NoPos, a, "Key", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(token.NoPos, b, "Items", nil), NewSlice(Typ[String]))
	bound := NewNamed(NewTypeName(token.NoPos, b, "Bound", nil), NewInterfaceType(nil, nil).Complete(), nil)
	param := NewTypeParam(NewTypeName(token.NoPos, a, "T", nil), bound)
	emptyBound := NewNamed(NewTypeName(token.NoPos, b, "EmptyBound", nil),
		NewInterfaceType(nil, []Type{Typ[Int], Typ[String]}).Complete(), nil)
	emptyParam := NewTypeParam(NewTypeName(token.NoPos, a, "E", nil), emptyBound)
	buildName := func(q Qualifier, pkg *Package, name string) string {
		prefix := pkg.Path()
		if q != nil {
			prefix = q(pkg)
		}
		if prefix == "" {
			return name
		}
		return prefix + "." + name
	}
	literal := func(text string) func(Qualifier) (string, string) {
		return func(Qualifier) (string, string) { return text, "" }
	}
	catalog := []qualifiedOperandFixture{
		{spell: literal("")},
		{typ: Typ[UntypedNil], kind: 1, canonical: 1, spell: literal("untyped nil")},
		{typ: Typ[UntypedInt], kind: 1, spell: literal("untyped int")},
		{typ: Typ[Invalid], kind: 2, spell: literal("")},
		{typ: Typ[Int], kind: 3, spell: literal("int")},
		{typ: named, kind: 3, desc: "int ", typePackages: []*Package{a},
			spell: func(q Qualifier) (string, string) { return buildName(q, a, "Key"), "" }},
		{typ: alias, kind: 3, desc: "slice ", typePackages: []*Package{b},
			spell: func(q Qualifier) (string, string) { return buildName(q, b, "Items"), "" }},
		{typ: NewMap(named, alias), kind: 3, typePackages: []*Package{a, b},
			spell: func(q Qualifier) (string, string) {
				return "map[" + buildName(q, a, "Key") + "]" + buildName(q, b, "Items"), ""
			}},
		{typ: param, kind: 3, boundPackages: []*Package{b},
			spell: func(q Qualifier) (string, string) { return "T", buildName(q, b, "Bound") }},
		{typ: emptyParam, kind: 3, empty: 1, boundPackages: []*Package{b},
			spell: func(q Qualifier) (string, string) { return "E", buildName(q, b, "EmptyBound") }},
	}
	qualifiers := []Qualifier{
		nil,
		(*Package).Name,
		func(*Package) string { return "" },
		func(p *Package) string { return "限定_" + p.Name() },
		func(p *Package) string {
			if p == a {
				return "renamed"
			}
			return ""
		},
	}

	var rows strings.Builder
	fmt.Fprintf(&rows, "-1|%s\n", observeQualifiedOperand(nil, nil))
	for index, qualify := range qualifiers {
		for _, fixture := range catalog {
			for mode := range 256 {
				for _, expr := range []string{"", "変数"} {
					typ, constraint := fixture.spell(nil)
					qtyp, qbound := fixture.spell(qualify)
					x := &operand{mode_: operandMode(mode), typ_: fixture.typ, id: _Len, val: constant.MakeInt64(23)}
					if expr != "" {
						x.expr = ast.NewIdent(expr)
					}
					var calls, wantCalls []*Package
					actualQualifier := qualify
					if qualify != nil {
						actualQualifier = func(p *Package) string {
							calls = append(calls, p)
							return qualify(p)
						}
						if mode == int(typexpr) && expr == "" {
							wantCalls = fixture.typePackages
						}
						if mode >= int(constant_) && mode <= int(cgofunc) {
							wantCalls = append(slices.Clone(fixture.typePackages), fixture.boundPackages...)
						}
					}
					got := observeQualifiedOperand(x, actualQualifier)
					if !slices.Equal(calls, wantCalls) {
						t.Fatalf("qualifier %d mode %d type %q expression %q: calls %v, want %v",
							index, mode, typ, expr, calls, wantCalls)
					}
					custom := 0
					if qualify != nil {
						custom = 1
					}
					fmt.Fprintf(&rows, "%d %d %d %d %d", mode, fixture.canonical, fixture.kind, fixture.empty, custom)
					for _, field := range []string{expr, "len", "23", typ, fixture.desc, constraint, qtyp, qbound} {
						runes := []rune(field)
						fmt.Fprintf(&rows, " %d", len(runes))
						for _, r := range runes {
							fmt.Fprintf(&rows, " %d", r)
						}
					}
					fmt.Fprintf(&rows, "|%s\n", got)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_QUALIFIED_OPERAND_STRING_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
