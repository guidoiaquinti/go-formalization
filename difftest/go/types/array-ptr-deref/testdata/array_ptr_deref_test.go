package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
)

func TestGoLeanTypesArrayPtrDeref(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_ARRAY_PTR_DEREF"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	identities := make(map[Type]int)
	identity := func(typ Type) int {
		if id, ok := identities[typ]; ok {
			return id
		}
		id := len(identities) + 1
		identities[typ] = id
		return id
	}
	add := func(input, want Type) {
		t.Helper()
		got := arrayPtrDeref(input)
		if got != want {
			t.Fatalf("arrayPtrDeref(%T %v) = %T %v, want exact descriptor %T %v",
				input, input, got, got, want, want)
		}
		pointer, arrayID := 0, 0
		if p, ok := Unalias(input).(*Pointer); ok {
			pointer = 1
			if a, ok := p.Elem().Underlying().(*Array); ok {
				arrayID = identity(a)
			}
		}
		fmt.Fprintf(rows, "%d %d %d|%d\n", identity(input), pointer, arrayID, identity(want))
	}
	pkg := NewPackage("probe/array", "probe")
	name := func(s string) *TypeName { return NewTypeName(token.NoPos, pkg, s, nil) }
	for _, elem := range []Type{Typ[Int], Typ[String], Typ[Bool], NewPointer(Typ[Int]),
		NewArray(Typ[Byte], 3), NewStruct(nil, nil)} {
		for _, size := range []int64{0, 1, 2, 7, 128, 1024} {
			array := NewArray(elem, size)
			named := NewNamed(name("Array"), array, nil)
			arrayAlias := NewAlias(name("ArrayAlias"), named)
			rawPointer := NewPointer(array)
			namedBase := NewPointer(named)
			aliasedBase := NewPointer(arrayAlias)
			ptrAlias := NewAlias(name("PtrAlias"), namedBase)
			ptrAliasChain := NewAlias(name("PtrAliasChain"), ptrAlias)
			namedPointer := NewNamed(name("NamedPointer"), rawPointer, nil)
			namedPointerAlias := NewAlias(name("NamedPointerAlias"), namedPointer)
			doublePointer := NewPointer(rawPointer)
			slicePointerAlias := NewAlias(name("SlicePtrAlias"), NewPointer(NewSlice(elem)))
			for _, typ := range []Type{array, named, arrayAlias, namedPointer, namedPointerAlias, doublePointer, slicePointerAlias} {
				add(typ, typ)
			}
			for _, typ := range []Type{rawPointer, namedBase, aliasedBase, ptrAlias, ptrAliasChain} {
				add(typ, array)
			}
		}
	}

	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "generic.go", `package fixture
type A[T any] [2]T
type Ptr[T any] = *A[T]
type DP[T any] *A[T]
type AliasDP[T any] = DP[T]
var Generic Ptr[string]
var Defined AliasDP[string]
var Expected A[string]
func Bound[T ~[2]int](p *T, s *A[T], d DP[T], a Ptr[T], v A[T], q **A[T]) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	config := Config{GoVersion: "go1.27"}
	checked, err := config.Check("probe/generic", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	lookup := func(name string) Type { return checked.Scope().Lookup(name).Type() }
	add(lookup("Generic"), lookup("Expected").Underlying())
	defined := lookup("Defined")
	add(defined, defined)
	params := lookup("Bound").(*Signature).Params()
	underlying := params.At(4).Type().Underlying()
	for i := 0; i < params.Len(); i++ {
		input := params.At(i).Type()
		if i == 1 || i == 3 {
			add(input, underlying)
		} else {
			add(input, input)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
