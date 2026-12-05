package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"testing"
)

func TestGoLeanTypesCheckerRecording(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_RECORDING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/recording", "recording")
	file, err := parser.ParseFile(fs, "decls.go", "package recording; var X int; var Y bool; var A [1]int", 0)
	if err != nil {
		t.Fatal(err)
	}
	info := new(Info)
	check := NewChecker(&Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	check.version = go1_27
	parse := func(s string) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "operand.go", s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	id := parse("X").(*ast.Ident)
	other := parse("X").(*ast.Ident)
	x, y := pkg.Scope().Lookup("X"), pkg.Scope().Lookup("Y")
	for op := 0; op < 2; op++ {
		for enabled := 0; enabled < 2; enabled++ {
			for prior := 0; prior <= enabled; prior++ {
				for next, obj := range []Object{x, y, nil} {
					if op == 1 && obj == nil {
						continue
					}
					var m map[*ast.Ident]Object
					if enabled == 1 {
						m = map[*ast.Ident]Object{other: y}
						if prior == 1 {
							m[id] = x
						}
					}
					if op == 0 {
						info.Defs = m
						check.recordDef(id, obj)
						m = info.Defs
					} else {
						info.Uses = m
						check.recordUse(id, obj)
						m = info.Uses
					}
					got, ok := m[id]
					result := "disabled"
					if enabled == 1 {
						if !ok || got != obj || m[other] != y || len(m) != 2 {
							t.Fatalf("unexpected object map: %v", m)
						}
						if got == nil {
							result = "nil-entry"
						} else {
							result = got.Name()
						}
					} else if m != nil {
						t.Fatal("disabled map was initialized")
					}
					fmt.Fprintf(rows, "%d %d %d %d|%s\n", op, enabled, prior, next, result)
				}
			}
		}
	}
	for enabled := 0; enabled < 2; enabled++ {
		for prior := 0; prior <= enabled; prior++ {
			for variant := 0; variant < 5; variant++ {
				anchor := TypeAndValue{mode: variable, Type: Typ[Bool]}
				info.Types = nil
				if enabled == 1 {
					info.Types = map[ast.Expr]TypeAndValue{other: anchor}
					if prior == 1 {
						info.Types[id] = anchor
					}
				}
				mode := []operandMode{invalid, variable, typexpr, constant_, constant_}[variant]
				typ := []Type{Typ[Invalid], Typ[Int], Typ[String], Typ[UntypedInt], Typ[UntypedBool]}[variant]
				var val constant.Value
				if variant == 3 {
					val = constant.MakeInt64(17)
				}
				if variant == 4 {
					val = constant.MakeBool(true)
				}
				check.recordTypeAndValue(id, mode, typ, val)
				got, ok := info.Types[id]
				result := "disabled"
				switch {
				case enabled == 0:
					if info.Types != nil {
						t.Fatal("disabled types map was initialized")
					}
				case variant == 0:
					result = "absent"
					if prior == 1 {
						result = "prior"
					}
					if ok != (prior == 1) || (ok && got != anchor) {
						t.Fatalf("invalid operand modified prior entry: %v", got)
					}
				default:
					if !ok || got.mode != mode || got.Type != typ || got.Value != val {
						t.Fatalf("unexpected recorded value: %v", got)
					}
					result = typ.String()
					if val != nil {
						result += ":" + val.ExactString()
					}
				}
				if enabled == 1 && info.Types[other] != anchor {
					t.Fatal("modified a distinct node with the same spelling")
				}
				fmt.Fprintf(rows, "2 %d %d %d|%s\n", enabled, prior, variant, result)
			}
		}
	}
	for lhs := 0; lhs < 2; lhs++ {
		for prior := 0; prior < 2; prior++ {
			for form, src := range []string{"", "_", "X", "(X)", "Missing", "int", "A[X]", "X+1"} {
				info.Uses = map[*ast.Ident]Object{}
				info.Types = map[ast.Expr]TypeAndValue{}
				xv := x.(*Var)
				check.usedVars[xv] = prior == 1
				var e ast.Expr
				if src != "" {
					e = parse("  " + src)
				}
				got := check.use1(e, lhs == 1)
				if got != (form != 4) {
					t.Fatalf("use1(%s): %t", src, got)
				}
				suffix := ""
				if form == 4 {
					if len(diagnostics) != 1 || diagnostics[0].go116code != UndeclaredName || fs.Position(diagnostics[0].Pos).Offset != 2 {
						t.Fatalf("unexpected diagnostic: %v", diagnostics)
					}
					suffix = "@2"
				} else if len(diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diagnostics)
				}
				diagnostics = diagnostics[:0]
				check.firstErr = nil
				wantUses := map[int]int{2: 1, 3: 1, 5: 1, 6: 2, 7: 1}[form]
				if len(info.Uses) != wantUses {
					t.Fatalf("use1(%s), recorded uses %v", src, info.Uses)
				}
				for id, obj := range info.Uses {
					want := pkg.Scope().Lookup(id.Name)
					if want == nil {
						want = Universe.Lookup(id.Name)
					}
					if want != obj {
						t.Fatalf("wrong binding %s: %v", id, obj)
					}
				}
				wantUsed := prior == 1 || form == 6 || form == 7 || (lhs == 0 && (form == 2 || form == 3))
				if check.usedVars[xv] != wantUsed {
					t.Fatalf("use1(%s), flag %t want %t", src, check.usedVars[xv], wantUsed)
				}
				fmt.Fprintf(rows, "3 %d %d %d|%t:%d:%t%s\n", lhs, prior, form, got, len(info.Uses), check.usedVars[xv], suffix)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
