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
	other = iota
	integer
	float
	complex
	str
	textSlice
	unsafePtr
	ptr
	uintptrKind
	slice
	array
	arrayPtr
	emptyInterface
)

type fixture struct {
	typ                                    types.Type
	id, underlying, tags, base, kind, elem int
	named                                  bool
}

func (f fixture) write(input *strings.Builder) {
	named := 0
	if f.named {
		named = 1
	}
	fmt.Fprintf(input, "%d %d %d %d %d %d %d", f.id, f.underlying, named, f.tags, f.base, f.kind, f.elem)
}

func fixtures() []fixture {
	var all []fixture
	add := func(typ types.Type, kind, elem, tags, base int, named bool) fixture {
		id := len(all) + 1
		if tags == 0 {
			tags = id
		}
		f := fixture{typ: typ, id: id, underlying: id, tags: tags, base: base, kind: kind, elem: elem, named: named}
		all = append(all, f)
		return f
	}
	basic := func(kind types.BasicKind, category int) fixture {
		return add(types.Typ[kind], category, 0, 0, 0, true)
	}
	pkg := types.NewPackage("test/convert", "fixture")
	obj := func(name string) *types.TypeName { return types.NewTypeName(token.NoPos, pkg, name, nil) }
	named := func(f fixture, name string) fixture {
		f.typ = types.NewNamed(obj(name), f.typ.Underlying(), nil)
		f.id, f.named, f.base = len(all)+1, true, 0
		all = append(all, f)
		return f
	}
	alias := func(f fixture, name string) {
		f.typ = types.NewAlias(obj(name), f.typ)
		all = append(all, f)
	}

	num := basic(types.Int, integer)
	byteType := basic(types.Uint8, integer)
	runeType := basic(types.Int32, integer)
	basic(types.Float32, float)
	basic(types.Float64, float)
	basic(types.Complex64, complex)
	basic(types.Complex128, complex)
	basic(types.Bool, other)
	text := basic(types.String, str)
	basic(types.UnsafePointer, unsafePtr)
	up := basic(types.Uintptr, uintptrKind)
	named(up, "Address")
	named(num, "Number")
	named(text, "Text")
	octet := named(byteType, "Octet")
	add(types.NewInterfaceType(nil, nil).Complete(), emptyInterface, 0, 0, 0, false)

	for i, elem := range []fixture{num, byteType, runeType, octet} {
		sliceKind := slice
		if i != 0 {
			sliceKind = textSlice
		}
		s := add(types.NewSlice(elem.typ), sliceKind, elem.id, 0, 0, false)
		alias(s, fmt.Sprintf("SliceAlias%d", i))
		named(s, fmt.Sprintf("Slice%d", i))
		for _, length := range []int64{0, 2} {
			a := add(types.NewArray(elem.typ, length), array, elem.id, 0, 0, false)
			n := named(a, fmt.Sprintf("Array%d_%d", i, length))
			add(types.NewPointer(a.typ), arrayPtr, elem.id, 0, a.tags, false)
			p := add(types.NewPointer(n.typ), arrayPtr, elem.id, 0, n.tags, false)
			named(p, fmt.Sprintf("ArrayPointer%d_%d", i, length))
		}
	}

	field := types.NewField(token.NoPos, pkg, "X", num.typ, false)
	first := add(types.NewStruct([]*types.Var{field}, []string{"a"}), other, 0, 0, 0, false)
	second := add(types.NewStruct([]*types.Var{field}, []string{"b"}), other, 0, first.tags, 0, false)
	for i, f := range []fixture{first, second} {
		n := named(f, fmt.Sprintf("Struct%d", i))
		p := add(types.NewPointer(n.typ), ptr, 0, 0, n.tags, false)
		named(p, fmt.Sprintf("StructPointer%d", i))
	}
	return all
}

func oracle(src, dst fixture) bool {
	in := func(kind int, kinds ...int) bool {
		for _, candidate := range kinds {
			if kind == candidate {
				return true
			}
		}
		return false
	}
	return types.AssignableTo(src.typ, dst.typ) ||
		src.tags == dst.tags ||
		src.base != 0 && src.base == dst.base ||
		in(src.kind, integer, float, uintptrKind) && in(dst.kind, integer, float, uintptrKind) ||
		src.kind == complex && dst.kind == complex ||
		in(src.kind, integer, uintptrKind, textSlice) && dst.kind == str ||
		src.kind == str && dst.kind == textSlice ||
		src.kind == unsafePtr && in(dst.kind, uintptrKind, ptr, arrayPtr) ||
		dst.kind == unsafePtr && in(src.kind, uintptrKind, ptr, arrayPtr) ||
		in(src.kind, slice, textSlice) && in(dst.kind, array, arrayPtr) && src.elem == dst.elem
}

func main() {
	var input strings.Builder
	var expected, names []string
	all := fixtures()
	for _, src := range all {
		for _, dst := range all {
			want := oracle(src, dst)
			if got := types.ConvertibleTo(src.typ, dst.typ); got != want {
				log.Fatalf("%s to %s: Go returned %t, want %t", src.typ, dst.typ, got, want)
			}
			src.write(&input)
			input.WriteByte(' ')
			dst.write(&input)
			input.WriteByte('\n')
			names = append(names, fmt.Sprintf("%s to %s", src.typ, dst.typ))
			expected = append(expected, strconv.FormatBool(want))
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-convertible-to", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("%s: Lean returned %q, want %q", names[i], got, expected[i])
		}
	}
	fmt.Printf("%d ConvertibleTo cases agreed in Go and Lean\n", len(expected))
}
