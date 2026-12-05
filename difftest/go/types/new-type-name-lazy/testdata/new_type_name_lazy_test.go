package types

import (
	"bufio"
	"fmt"
	"go/token"
	"os"
	"testing"
)

func TestGoLeanTypesNewTypeNameLazy(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_NEW_TYPE_NAME_LAZY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	packages := []*Package{nil, NewPackage("probe/first", "first"), NewPackage("probe/first", "other")}
	for _, pos := range []token.Pos{0, 1, 77} {
		for packageID, pkg := range packages {
			for _, name := range []string{"Plain", "node", "名前", ""} {
				for mode := range 3 {
					calls, delayed := 0, 0
					var callback func(*Named) ([]*TypeParam, Type, []*Func, []func())
					var receiver *Named
					var parameter *TypeParam
					underlying := Type(Typ[String])
					var method *Func
					if mode != 0 {
						callback = func(typeArgument *Named) ([]*TypeParam, Type, []*Func, []func()) {
							calls++
							receiver = typeArgument
							if mode == 1 {
								return nil, underlying, nil, nil
							}
							parameter = NewTypeParam(NewTypeName(6, pkg, "P", nil), NewInterfaceType(nil, nil).Complete())
							underlying = NewSlice(parameter)
							recv := NewParam(7, pkg, "r", typeArgument)
							recv.SetKind(RecvVar)
							sig := NewSignatureType(recv, nil, nil, nil, nil, false)
							method = NewFunc(8, pkg, "Get", sig)
							return []*TypeParam{parameter}, underlying, []*Func{method}, []func(){func() { delayed++ }}
						}
					}
					obj := _NewTypeNameLazy(pos, pkg, name, callback)
					named, ok := obj.Type().(*Named)
					if !ok || *obj != (TypeName{object{pos: pos, pkg: pkg, name: name, typ: named}}) ||
						named.obj != obj || named.loader == nil && mode != 0 || named.loader != nil && mode == 0 ||
						named.state_ != 0 || named.check != nil || named.fromRHS != nil || named.underlying != nil ||
						named.tparams != nil || named.methods != nil || named.inst != nil || calls != 0 {
						t.Fatalf("position %d name %q loader %d: unexpected construction state", pos, name, mode)
					}
					duplicate := _NewTypeNameLazy(pos, pkg, name, callback)
					duplicateNamed := duplicate.Type().(*Named)
					if duplicate == obj || duplicateNamed == named || calls != 0 {
						t.Fatal("construction reused descriptors or invoked callback eagerly")
					}
					fmt.Fprintf(rows, "%d %d %d", pos, packageID, mode)
					for _, point := range name {
						fmt.Fprintf(rows, " %d", point)
					}
					fmt.Fprintf(rows, "|%d:%d:%s:%t:%d:%t:%d:%d:%t:%t\n", obj.Pos(), packageID, obj.Name(),
						named.loader != nil, named.state_, named.fromRHS == nil, len(named.methods), calls,
						obj.Type() == named && named.obj == obj, duplicate != obj && duplicateNamed != named)
					if mode == 0 {
						continue
					}
					named.unpack()
					named.unpack()
					if calls != 1 || receiver != named || named.loader != nil || named.Underlying() != underlying ||
						duplicateNamed.loader == nil || duplicateNamed.state_ != 0 {
						t.Fatalf("position %d name %q loader %d: wrong first-use behavior", pos, name, mode)
					}
					if mode == 2 && (delayed != 1 || named.TypeParams().Len() != 1 || named.TypeParams().At(0) != parameter ||
						named.NumMethods() != 1 || named.Method(0) != method) {
						t.Fatal("loader result did not populate parameters or method metadata exactly once")
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
