package types

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type operandTypeFixture struct {
	typ                    Type
	kind                   int
	text, desc, constraint string
	canonicalNil, emptySet int
}

func observeOperandString(x *operand) (out string) {
	defer func() {
		if fault := recover(); fault != nil {
			if _, ok := fault.(runtime.Error); !ok {
				panic(fault)
			}
			out = "panic"
		}
	}()
	value := x.String()
	bytes := make([]string, len(value))
	for i := range len(value) {
		bytes[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(bytes, ",")
}

func TestGoLeanOperandString(t *testing.T) {
	if isTypes2 {
		t.Fatal("expected pinned go/types branch")
	}
	catalog := []operandTypeFixture{
		{},
		{typ: Typ[UntypedNil], kind: 1, text: "untyped nil", canonicalNil: 1},
		{typ: Typ[UntypedInt], kind: 1, text: "untyped int"},
		{typ: Typ[UntypedString], kind: 1, text: "untyped string"},
		{typ: Typ[Invalid], kind: 2},
		{typ: Typ[Int], kind: 3, text: "int"},
		{typ: NewSlice(Typ[Int]), kind: 3, text: "[]int"},
	}
	twin := *Typ[UntypedNil]
	catalog = append(catalog, operandTypeFixture{typ: &twin, kind: 1, text: "untyped nil"})
	pkg := NewPackage("example.org/p", "p")
	named := NewNamed(NewTypeName(token.NoPos, pkg, "Named", nil), Typ[Int32], nil)
	alias := NewAlias(NewTypeName(token.NoPos, pkg, "Alias", nil), NewSlice(Typ[Int]))
	any := Universe.Lookup("any").Type()
	param := NewTypeParam(NewTypeName(token.NoPos, pkg, "T", nil), any)
	generic := NewNamed(NewTypeName(token.NoPos, pkg, "Gen", nil), NewSlice(param), nil)
	generic.SetTypeParams([]*TypeParam{param})
	emptyConstraint := NewInterfaceType(nil, []Type{Typ[Int], Typ[String]}).Complete()
	emptyParam := NewTypeParam(NewTypeName(token.NoPos, pkg, "E", nil), emptyConstraint)
	catalog = append(catalog,
		operandTypeFixture{typ: named, kind: 3, text: "example.org/p.Named", desc: "int32 "},
		operandTypeFixture{typ: alias, kind: 3, text: "example.org/p.Alias", desc: "slice "},
		operandTypeFixture{typ: generic, kind: 3, text: "example.org/p.Gen[T any]", desc: "generic slice "},
		operandTypeFixture{typ: param, kind: 3, text: "T", constraint: "any"},
		operandTypeFixture{typ: emptyParam, kind: 3, text: "E", constraint: "interface{int; string}", emptySet: 1},
	)

	var rows strings.Builder
	fmt.Fprintf(&rows, "-1|%s\n", observeOperandString(nil))
	add := func(mode int, fixture operandTypeFixture, exprText string, chooseConst int) {
		constants := []struct {
			value constant.Value
			text  string
		}{
			{constant.MakeInt64(-42), "-42"},
			{constant.MakeBool(true), "true"},
			{constant.MakeString("quoted\ntext"), "\"quoted\\ntext\""},
		}
		c := constants[chooseConst]
		op := &operand{mode_: operandMode(mode), typ_: fixture.typ, val: c.value, id: _Len}
		if exprText != "" {
			op.expr = ast.NewIdent(exprText)
		}
		fmt.Fprintf(&rows, "%d %d %d %d", mode, fixture.canonicalNil, fixture.kind, fixture.emptySet)
		for _, field := range []string{exprText, "len", c.text, fixture.text, fixture.desc, fixture.constraint} {
			runes := []rune(field)
			fmt.Fprintf(&rows, " %d", len(runes))
			for _, r := range runes {
				fmt.Fprintf(&rows, " %d", r)
			}
		}
		fmt.Fprintf(&rows, "|%s\n", observeOperandString(op))
	}

	for mode := range 256 {
		for _, fixture := range catalog {
			add(mode, fixture, "", 0)
			add(mode, fixture, "式", 2)
		}
	}
	// The rendered expression can equal the constant text even when an AST is present.
	add(int(constant_), catalog[2], "true", 1)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			expr := ""
			if random.IntN(2) == 1 {
				expr = "operand" + strconv.Itoa(random.IntN(100000))
			}
			add(random.IntN(12), catalog[random.IntN(len(catalog))], expr, random.IntN(3))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_OPERAND_STRING_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
