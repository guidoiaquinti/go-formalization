package types

import (
	"fmt"
	"go/constant"
	"go/token"
	"os"
	"strings"
	"testing"
)

func verifyDependencyMarker[T comparable](t *testing.T, rows *strings.Builder, kind int, obj *T, invoke func(*T)) {
	t.Helper()
	if obj == nil {
		invoke(obj)
		fmt.Fprintln(rows, kind, 0)
		return
	}
	before := *obj
	invoke(obj)
	if *obj != before {
		t.Fatalf("marker %d mutated its receiver", kind)
	}
	fmt.Fprintln(rows, kind, 1)
}

func TestGoLeanDependencyMarker(t *testing.T) {
	var rows strings.Builder
	verifyDependencyMarker(t, &rows, 0, nil, (*Const).isDependency)
	verifyDependencyMarker(t, &rows, 1, nil, (*Func).isDependency)
	verifyDependencyMarker(t, &rows, 2, nil, (*Var).isDependency)
	verifyDependencyMarker(t, &rows, 0, &Const{}, (*Const).isDependency)
	verifyDependencyMarker(t, &rows, 1, &Func{}, (*Func).isDependency)
	verifyDependencyMarker(t, &rows, 2, &Var{}, (*Var).isDependency)
	pkg := NewPackage("example.test/m", "m")
	sig := NewSignatureType(nil, nil, nil, NewTuple(NewParam(9, pkg, "input", Typ[Int])), nil, false)
	for _, owner := range []*Package{nil, pkg} {
		for _, name := range []string{"private", "Exported"} {
			for _, pos := range []token.Pos{token.NoPos, 1, 23} {
				verifyDependencyMarker(t, &rows, 0, NewConst(pos, owner, name, Typ[UntypedInt], constant.MakeInt64(int64(pos))), (*Const).isDependency)
				verifyDependencyMarker(t, &rows, 1, NewFunc(pos, owner, name, sig), (*Func).isDependency)
				verifyDependencyMarker(t, &rows, 2, NewVar(pos, owner, name, Typ[String]), (*Var).isDependency)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPES_DEPENDENCY_MARKER"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
