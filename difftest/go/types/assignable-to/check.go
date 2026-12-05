package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	scalar = iota
	nilable
	channel
	inter
)

type fixture struct {
	typ                        types.Type
	id, underlying             int
	named, invalid             bool
	untyped, shape, a, b, meth int
}

func (f fixture) write(input *strings.Builder) {
	valid, named := 1, 0
	if f.invalid {
		valid = 0
	}
	if f.named {
		named = 1
	}
	fmt.Fprintf(input, "%d %d %d %d %d %d %d %d %d", valid, f.id, f.underlying, named, f.untyped, f.shape, f.a, f.b, f.meth)
}

func fixtures() []fixture {
	var all []fixture
	add := func(typ types.Type, shape, a, b, meth int) fixture {
		id := len(all) + 1
		f := fixture{typ: typ, id: id, underlying: id, shape: shape, a: a, b: b, meth: meth}
		all = append(all, f)
		return f
	}
	basic := func(kind types.BasicKind, category int) fixture {
		f := add(types.Typ[kind], scalar, category, 0, 0)
		f.named = true
		all[len(all)-1] = f
		return f
	}
	pkg := types.NewPackage("test/assignable", "fixture")
	obj := func(name string) *types.TypeName { return types.NewTypeName(token.NoPos, pkg, name, nil) }
	named := func(f fixture, name string) fixture {
		f.typ = types.NewNamed(obj(name), f.typ.Underlying(), nil)
		f.named = true
		f.id = len(all) + 1
		all = append(all, f)
		return f
	}
	alias := func(f fixture, name string) {
		f.typ = types.NewAlias(obj(name), f.typ)
		all = append(all, f)
	}

	integer := basic(types.Int, 2)
	basic(types.Float64, 2)
	basic(types.Bool, 1)
	basic(types.String, 3)
	basic(types.UnsafePointer, 4)
	number := named(integer, "Number")
	named(integer, "OtherNumber")
	alias(number, "AliasNumber")
	slice := add(types.NewSlice(integer.typ), nilable, 0, 0, 0)
	named(slice, "List")
	named(slice, "OtherList")
	alias(slice, "AliasSlice")
	add(types.NewPointer(integer.typ), nilable, 0, 0, 0)
	add(types.NewMap(integer.typ, integer.typ), nilable, 0, 0, 0)
	add(types.NewSignatureType(nil, nil, nil, nil, nil, false), nilable, 0, 0, 0)
	add(types.NewArray(integer.typ, 1), scalar, 0, 0, 0)

	for _, elem := range []fixture{integer, number} {
		for i, dir := range []types.ChanDir{types.SendRecv, types.SendOnly, types.RecvOnly} {
			ch := add(types.NewChan(dir, elem.typ), channel, i, elem.id, 0)
			named(ch, fmt.Sprintf("Channel%d_%d", elem.id, i))
		}
	}

	add(types.NewInterfaceType(nil, nil).Complete(), inter, 0, 0, 0)
	plain := add(types.NewStruct(nil, nil), scalar, 0, 0, 0)
	for id, result := range []*types.Basic{types.Typ[types.Int], types.Typ[types.String]} {
		makeMethod := func(receiver *types.Var) *types.Func {
			results := types.NewTuple(types.NewVar(token.NoPos, nil, "", result))
			sig := types.NewSignatureType(receiver, nil, nil, nil, results, false)
			return types.NewFunc(token.NoPos, pkg, "M", sig)
		}
		iface := add(types.NewInterfaceType([]*types.Func{makeMethod(nil)}, nil).Complete(), inter, id+1, 0, id+1)
		named(iface, fmt.Sprintf("Iface%d", id))
		for _, pointerOnly := range []bool{false, true} {
			value := named(plain, fmt.Sprintf("Method%d_%t", id, pointerOnly))
			pointer := add(types.NewPointer(value.typ), nilable, 0, 0, id+1)
			receiver := value.typ
			if pointerOnly {
				receiver = pointer.typ
			} else {
				all[len(all)-2].meth = id + 1
			}
			value.typ.(*types.Named).AddMethod(makeMethod(types.NewVar(token.NoPos, pkg, "", receiver)))
		}
	}
	invalid := basic(types.Invalid, 0)
	invalid.invalid = true
	all[len(all)-1] = invalid
	for i, index := range []types.BasicKind{types.UntypedBool, types.UntypedInt, types.UntypedString, types.UntypedNil} {
		f := basic(index, i+1)
		f.untyped = i + 1
		all[len(all)-1] = f
	}
	return all
}

func oracle(source, target fixture) bool {
	if target.invalid || source.id == target.id {
		return true
	}
	if source.untyped != 0 {
		switch target.shape {
		case inter:
			return target.a == 0 || source.untyped == 4
		case channel, nilable:
			return source.untyped == 4
		default:
			return source.untyped == target.a
		}
	}
	if target.shape == inter {
		return source.invalid || target.a == 0 || target.a == source.meth
	}
	if source.named && target.named {
		return false
	}
	return source.underlying == target.underlying ||
		source.shape == channel && target.shape == channel && source.a == 0 && source.b == target.b
}

func main() {
	var input strings.Builder
	var expected []string
	var names []string
	all := fixtures()
	for _, source := range all {
		for _, target := range all {
			if target.untyped != 0 {
				continue
			}
			want := oracle(source, target)
			if got := types.AssignableTo(source.typ, target.typ); got != want {
				log.Fatalf("%s to %s: Go returned %t, want %t", source.typ, target.typ, got, want)
			}
			source.write(&input)
			input.WriteByte(' ')
			target.write(&input)
			input.WriteByte('\n')
			names = append(names, fmt.Sprintf("%s to %s", source.typ, target.typ))
			expected = append(expected, strconv.FormatBool(want))
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-assignable-to", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("%s: Lean returned %q, want %q", names[i], got, expected[i])
		}
	}
	fmt.Printf("%d AssignableTo cases agreed in Go and Lean\n", len(expected))
}
