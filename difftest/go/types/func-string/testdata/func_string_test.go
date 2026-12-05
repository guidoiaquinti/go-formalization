package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesFuncString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_FUNC_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	writeText := func(text string, present bool) {
		if !present {
			fmt.Fprint(rows, " -1")
			return
		}
		points := []rune(text)
		fmt.Fprintf(rows, " %d", len(points))
		for _, point := range points {
			fmt.Fprintf(rows, " %d", point)
		}
	}
	receiverPkg := NewPackage("probe/receiver", "receiver")
	receiverType := NewNamed(NewTypeName(1, receiverPkg, "Object", nil), NewStruct(nil, nil), nil)
	iface := NewInterfaceType(nil, nil).Complete()
	namedIface := NewNamed(NewTypeName(2, receiverPkg, "Service", nil), iface, nil)
	recv := func(t Type) *Var {
		variable := NewParam(3, receiverPkg, "r", t)
		variable.SetKind(RecvVar)
		return variable
	}
	i, s := Typ[Int], Typ[String]
	any := Universe.Lookup("any").Type()
	param := NewTypeParam(NewTypeName(4, nil, "T", nil), any)
	signatures := []struct {
		kind           int
		typ            *Signature
		receiver, text string
	}{
		{0, nil, "", ""},
		{1, NewSignatureType(nil, nil, nil, nil, nil, false), "", "()"},
		{1, NewSignatureType(nil, nil, nil, NewTuple(NewParam(5, nil, "x", i)),
			NewTuple(NewParam(6, nil, "res", s)), false), "", "(x int) (res string)"},
		{1, NewSignatureType(nil, nil, nil, NewTuple(NewParam(5, nil, "args", NewSlice(s))),
			NewTuple(NewParam(6, nil, "", i)), true), "", "(args ...string) int"},
		{1, NewSignatureType(nil, nil, []*TypeParam{param}, NewTuple(NewParam(5, nil, "input", param)),
			NewTuple(NewParam(6, nil, "", param)), false), "", "[T any](input T) T"},
		{3, NewSignatureType(recv(receiverType), nil, nil, nil, nil, false), "probe/receiver.Object", "()"},
		{3, NewSignatureType(recv(NewPointer(receiverType)), nil, nil, NewTuple(NewParam(5, nil, "x", i)),
			nil, false), "*probe/receiver.Object", "(x int)"},
		{2, NewSignatureType(recv(iface), nil, nil, nil, NewTuple(NewParam(6, nil, "", s)), false),
			"interface", "() string"},
		{3, NewSignatureType(recv(namedIface), nil, nil, nil, nil, false), "probe/receiver.Service", "()"},
	}
	for _, p := range []struct {
		present bool
		path    string
	}{{false, ""}, {true, ""}, {true, "probe/func-scope"}, {true, "probe/café"}} {
		modes := 1
		if p.present {
			modes = 2
		}
		for _, name := range []string{"Run", "lower", "名前"} {
			for _, w := range signatures {
				for mode := range modes {
					var pkg *Package
					if p.present {
						pkg = NewPackage(p.path, "ignored")
					}
					obj := NewFunc(7, pkg, name, w.typ)
					if mode == 1 {
						pkg.Scope().Insert(obj)
					}
					want := "func "
					switch w.kind {
					case 1:
						if p.path != "" {
							want += p.path + "."
						}
					case 2, 3:
						want += "(" + w.receiver + ")."
					}
					want += name + w.text
					got := obj.String()
					if got != want {
						t.Fatalf("function %q package %q kind %d scope %d: got %q, want %q", name, p.path, w.kind, mode, got, want)
					}
					fmt.Fprint(rows, w.kind)
					writeText(name, true)
					writeText(p.path, p.present)
					writeText(w.receiver, w.receiver != "")
					writeText(w.text, w.typ != nil)
					fmt.Fprintf(rows, "|%s\n", got)
				}
			}
		}
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(runtime.Error); ok {
					fmt.Fprintln(rows, "-1|panic")
					return
				}
				t.Fatalf("nil function panicked %T %v", p, p)
			}
			t.Fatal("nil function returned normally")
		}()
		_ = (*Func)(nil).String()
	}()
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
