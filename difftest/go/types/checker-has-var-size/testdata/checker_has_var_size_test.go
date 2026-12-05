package types

import (
	"fmt"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCheckerHasVarSize(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("example.org/fixture", "fixture")
	simd := NewPackage("simd", "simd")
	check := NewChecker(&Config{}, fset, pkg, nil)
	parameter := NewTypeParam(NewTypeName(token.NoPos, pkg, "T", nil), Universe.Lookup("any").Type())
	alias := func(rhs Type) *Alias {
		return NewAlias(NewTypeName(token.NoPos, pkg, "Alias", nil), rhs)
	}
	fields := func(left, right Type) *Struct {
		return NewStruct([]*Var{
			NewField(token.NoPos, pkg, "Left", left, false),
			NewField(token.NoPos, pkg, "Right", right, false),
		}, nil)
	}
	sig := NewSignatureType(nil, nil, nil, NewTuple(NewVar(token.NoPos, pkg, "", parameter)), nil, false)
	catalog := []Type{
		Typ[Int], parameter, NewPointer(parameter), NewSlice(parameter), NewMap(Typ[String], parameter),
		NewChan(SendRecv, parameter), sig, NewStruct(nil, nil), NewArray(parameter, 0), NewArray(Typ[Int], 3),
		alias(NewArray(parameter, 2)), fields(Typ[Bool], parameter),
	}
	named := func(name string, rhs Type) *Named {
		return check.newNamed(NewTypeName(token.NoPos, pkg, name, nil), rhs, nil)
	}
	var rows strings.Builder
	for left, l := range catalog {
		for right, r := range catalog {
			for form := range 5 {
				for warm := range 4 {
					lhs, rhs := named("L", l), named("R", r)
					var body Type
					switch form {
					case 0, 4:
						body = fields(lhs, rhs)
					case 1:
						body = NewArray(fields(lhs, rhs), 0)
					case 2:
						body = NewSlice(fields(lhs, rhs))
					case 3:
						body = alias(lhs)
					}
					var root *Named
					if form == 4 {
						root = check.newNamed(NewTypeName(token.NoPos, simd, "_simd", nil), body, nil)
					} else {
						root = named("Root", body)
					}
					nodes := []*Named{root, lhs, rhs}
					switch warm {
					case 1:
						check.hasVarSize(lhs)
					case 2:
						check.hasVarSize(rhs)
					case 3:
						check.hasVarSize(root)
					}
					fmt.Fprintf(&rows, "%d %d %d %d|", left, right, form, warm)
					for repeat := range 2 {
						if repeat != 0 {
							rows.WriteByte(';')
						}
						got := check.hasVarSize(root)
						fmt.Fprintf(&rows, "%t:", got)
						for _, node := range nodes {
							switch {
							case !node.stateHas(hasVarSize):
								rows.WriteByte('-')
							case node.varSize:
								rows.WriteByte('1')
							default:
								rows.WriteByte('0')
							}
						}
						if len(check.objPath) != 0 || len(check.objPathIdx) != 0 {
							t.Fatal("type size check left an active object path")
						}
					}
					fmt.Fprintln(&rows)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CHECKER_HAS_VAR_SIZE_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
