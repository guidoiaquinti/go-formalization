package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanInfoLookups(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INFO_LOOKUPS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	pkg := NewPackage("p", "p")
	pkgA := NewPkgName(1, nil, "a", pkg)
	pkgB := NewPkgName(2, nil, "b", pkg)
	objects := []Object{nil, nil, NewVar(1, nil, "v", Typ[Int]), NewLabel(1, nil, "l"), (*Var)(nil), pkgA, pkgB, (*PkgName)(nil), NewTypeName(1, nil, "T", Typ[String])}
	objectIDs := map[Object]int{nil: 0}
	for i := 2; i < len(objects); i++ {
		objectIDs[objects[i]] = i
	}
	packageIDs := map[*PkgName]int{nil: 0, pkgA: 5, pkgB: 6}
	typeIDs := map[Type]int{nil: 0, Typ[Int]: 1, Typ[String]: 2, Typ[Invalid]: 3}
	observeType := func(call func() Type) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		if id, ok := typeIDs[call()]; ok {
			return strconv.Itoa(id)
		}
		return "unexpected type identity"
	}
	for i := 0; ; i++ {
		var row struct {
			Mode, Target, Table, Def, Use int
			Want                          string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no Info lookup cases")
			}
			t.Logf("pinned Info helpers matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		info := Info{}
		var got string
		if row.Mode == 0 {
			id := ast.NewIdent("x")
			wrong := ast.NewIdent("x")
			expressions := []ast.Expr{id, &ast.BasicLit{Kind: token.INT, Value: "1"}, nil, (*ast.Ident)(nil)}
			expr := expressions[row.Target]
			if row.Def != 0 {
				info.Defs = map[*ast.Ident]Object{id: objects[row.Def], wrong: objects[6]}
			}
			if row.Use != 0 {
				info.Uses = map[*ast.Ident]Object{id: objects[row.Use], wrong: objects[5]}
			}
			if row.Table != 0 {
				info.Types = make(map[ast.Expr]TypeAndValue)
			}
			switch row.Table {
			case 2:
				info.Types[expr] = TypeAndValue{}
			case 3:
				info.Types[expr] = TypeAndValue{Type: Typ[String]}
			case 4:
				info.Types[wrong] = TypeAndValue{Type: Typ[String]}
			}
			obj, ok := objectIDs[info.ObjectOf(id)]
			if !ok {
				t.Fatalf("row %d returned an unknown object pointer", i)
			}
			got = fmt.Sprintf("%t|%d|%s", info.recordTypes(), obj, observeType(func() Type { return info.TypeOf(expr) }))
		} else {
			id := ast.NewIdent([]string{"", "alias", ".", "_"}[row.Target])
			spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: "\"p\""}}
			if row.Target != 0 {
				spec.Name = id
			}
			if row.Def != 0 {
				info.Defs = map[*ast.Ident]Object{id: objects[row.Def]}
			}
			if row.Use != 0 {
				info.Implicits = map[ast.Node]Object{spec: objects[row.Use]}
			}
			pkgName, ok := packageIDs[info.PkgNameOf(spec)]
			if !ok {
				t.Fatalf("row %d returned an unknown package name pointer", i)
			}
			got = strconv.Itoa(pkgName)
		}
		if got != row.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, row, got, row.Want)
		}
	}
}
