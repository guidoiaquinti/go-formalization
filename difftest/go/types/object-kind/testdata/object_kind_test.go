package types

import (
	"bufio"
	"fmt"
	"go/constant"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesObjectKind(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_OBJECT_KIND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/object-kind", "probe")
	imported := NewPackage("probe/imported", "imported")
	i := Typ[Int]
	add := func(obj Object, profile, expected string) {
		t.Helper()
		var got string
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = objectKind(obj)
		}()
		if expected == "panic" {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("%T: expected RuntimeError, got %T %v", obj, raised, raised)
			}
			got = "panic"
		} else if raised != nil || got != expected {
			t.Fatalf("%T: got %q with panic %v, want %q", obj, got, raised, expected)
		}
		fmt.Fprintf(rows, "%s|%s\n", profile, got)
	}
	add(nil, "0", "unknown symbol")
	add(NewPkgName(1, pkg, "local", imported), "1", "package name")
	add((*PkgName)(nil), "1", "package name")
	add(NewConst(2, pkg, "Entry", i, constant.MakeInt64(17)), "2", "constant")
	add((*Const)(nil), "2", "constant")
	add(NewLabel(3, pkg, "Retry"), "6", "label")
	add((*Label)(nil), "6", "label")
	add(Universe.Lookup("len"), "7", "built-in function")
	add((*Builtin)(nil), "7", "built-in function")
	add(Universe.Lookup("nil"), "8", "untyped nil")
	add((*Nil)(nil), "8", "untyped nil")

	plain := NewTypeName(4, pkg, "Plain", nil)
	NewNamed(plain, i, nil)
	alias := NewTypeName(5, pkg, "Alias", nil)
	NewAlias(alias, plain.Type())
	parameter := NewTypeName(6, pkg, "T", nil)
	param := NewTypeParam(parameter, NewInterfaceType(nil, nil).Complete())
	paramAlias := NewTypeName(7, pkg, "T2", param)
	for _, w := range []struct {
		obj               Object
		profile, expected string
	}{
		{plain, "3 1 0 0", "defined type"}, {alias, "3 1 1 0", "type alias"},
		{parameter, "3 1 0 1", "type parameter"}, {paramAlias, "3 1 1 1", "type alias"},
		{Universe.Lookup("int"), "3 1 0 0", "defined type"},
		{Universe.Lookup("byte"), "3 1 1 0", "type alias"},
		{Universe.Lookup("rune"), "3 1 1 0", "type alias"},
		{Unsafe.Scope().Lookup("Pointer"), "3 1 0 0", "defined type"},
		{NewTypeName(8, pkg, "Pending", nil), "3 1 0 0", "defined type"},
		{(*TypeName)(nil), "3 0 0 0", "panic"},
	} {
		add(w.obj, w.profile, w.expected)
	}

	recv := NewParam(9, pkg, "r", NewPointer(plain.Type()))
	recv.SetKind(RecvVar)
	method := NewFunc(10, pkg, "Ready", NewSignatureType(recv, nil, nil, nil, nil, false))
	bare := NewFunc(11, pkg, "Run", NewSignatureType(nil, nil, nil, nil, nil, false))
	add(method, "5 1 1", "method")
	add(bare, "5 1 0", "function")
	add(NewFunc(12, pkg, "MissingSignature", nil), "5 1 0", "function")
	add((*Func)(nil), "5 0 0", "panic")
	add((*Var)(nil), "4 0 0", "panic")
	kinds := []string{"unknown symbol", "package-level variable", "local variable", "receiver", "parameter", "result variable", "struct field"}
	for code := range 256 {
		variable := NewVar(13, pkg, "Value", i)
		variable.SetKind(VarKind(code))
		expected := "unknown symbol"
		if code < len(kinds) {
			expected = kinds[code]
		}
		add(variable, fmt.Sprintf("4 1 %d", code), expected)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
