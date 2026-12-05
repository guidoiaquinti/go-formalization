package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerNames(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_NAMES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/names", "names")
	file, err := parser.ParseFile(fs, "decls.go", "package names; var X int; const C = 7; type T bool", 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Defs: map[*ast.Ident]Object{}, Uses: map[*ast.Ident]Object{}, Types: map[ast.Expr]TypeAndValue{}}
	check := NewChecker(&Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	check.version = go1_27
	parse := func(s string, offset int) ast.Expr {
		e, err := parser.ParseExprFrom(fs, "name.go", strings.Repeat(" ", offset)+s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	observe := func(codes []Code, offsets ...int) {
		t.Helper()
		if len(codes) != len(diagnostics) {
			t.Fatalf("got %v, want %v", diagnostics, codes)
		}
		for i, code := range codes {
			if diagnostics[i].go116code != code || fs.Position(diagnostics[i].Pos).Offset != offsets[i] {
				t.Fatalf("got %v, want diagnostic %v at offset %d", diagnostics, code, offsets[i])
			}
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	for offset := 0; offset <= 4; offset++ {
		for form, name := range []string{"Y", "_", "X", "X", "Y"} {
			outer := NewScope(pkg.Scope(), token.NoPos, token.NoPos, "outer")
			child := NewScope(outer, token.NoPos, token.NoPos, "child")
			old := NewVar(parse(name, 0).Pos(), pkg, name, Typ[Int])
			if form == 2 || form == 3 {
				outer.Insert(old)
			}
			scope := child
			if form == 2 {
				scope = outer
			}
			id := parse(name, offset).(*ast.Ident)
			obj := NewVar(id.Pos(), pkg, name, Typ[Bool])
			defID := id
			if form == 4 {
				defID = nil
			}
			check.declare(scope, defID, obj, id.End())
			result := "binding:def"
			switch form {
			case 1:
				observe(nil)
				if scope.Lookup("_") != nil || info.Defs[id] != obj {
					t.Fatal("blank introduced a binding or lost definition")
				}
				result = "no-binding:def"
			case 2:
				observe([]Code{DuplicateDecl, DuplicateDecl}, offset, 0)
				if scope.Lookup(name) != old || info.Defs[id] != nil {
					t.Fatal("duplicate displaced original or recorded definition")
				}
				result = fmt.Sprintf("duplicate@%d", offset)
			default:
				observe(nil)
				if scope.Lookup(name) != obj || obj.Parent() != scope || obj.scopePos() != id.End() {
					t.Fatal("missing declaration or scope position")
				}
				if form == 4 {
					if info.Defs[id] != nil {
						t.Fatal("nil id recorded definition")
					}
					result = "binding:no-def"
				} else if info.Defs[id] != obj {
					t.Fatal("definition missing")
				}
				if form == 3 && outer.Lookup(name) != old {
					t.Fatal("shadowing displaced outer declaration")
				}
			}
			fmt.Fprintf(rows, "0 %d %d|%s\n", form, offset, result)
		}
		child := NewScope(pkg.Scope(), token.NoPos, token.NoPos, "local")
		local := NewVar(token.NoPos, pkg, "X", Typ[Bool])
		child.Insert(local)
		for scope, active := range []*Scope{pkg.Scope(), child} {
			check.scope = active
			v := active.Lookup("X").(*Var)
			for kind, name := range []string{"X", "C", "T", "missing", "_", "int"} {
				for _, wantType := range []bool{false, true} {
					id := parse(name, offset).(*ast.Ident)
					check.usedVars[v] = false
					var x operand
					check.ident(&x, id, wantType)
					var code Code
					var wantMode operandMode
					var want Type
					result := ""
					switch kind {
					case 0:
						wantMode, want = variable, v.Type()
						if !check.usedVars[v] {
							t.Fatalf("variable %v not marked used", v)
						}
					case 1:
						wantMode, want = constant_, Typ[UntypedInt]
					case 2:
						wantMode, want = typexpr, pkg.Scope().Lookup(name).Type()
					case 3:
						code, result = UndeclaredName, "undefined"
					case 4:
						code, result = InvalidBlank, "blank"
					case 5:
						wantMode, want = typexpr, Typ[Int]
					}
					if wantType && kind <= 1 {
						code, result = NotAType, "not-type"
					}
					if kind == 3 || kind == 4 {
						if info.Uses[id] != nil {
							t.Fatal("unexpected recorded use")
						}
					} else {
						expected := active.Lookup(name)
						if expected == nil {
							expected = pkg.Scope().Lookup(name)
						}
						if expected == nil {
							expected = Universe.Lookup(name)
						}
						if info.Uses[id] != expected {
							t.Fatalf("%s recorded %v want %v", name, info.Uses[id], expected)
						}
					}
					if code != 0 {
						observe([]Code{code}, offset)
						if x.isValid() {
							t.Fatalf("diagnostic kept valid operand %v", x)
						}
						result = fmt.Sprintf("%s@%d", result, offset)
					} else {
						observe(nil)
						if x.mode() != wantMode || x.typ() != want {
							t.Fatalf("got %v, want mode %v type %v", x, wantMode, want)
						}
						result = fmt.Sprintf("%s:%s", map[operandMode]string{variable: "var", constant_: "const", typexpr: "type"}[wantMode], want)
						if kind == 1 {
							if x.val.ExactString() != "7" {
								t.Fatalf("unexpected constant %v", x.val)
							}
							result += ":7"
						}
					}
					fmt.Fprintf(rows, "1 %d %d %d %d|%s\n", scope, kind, offset, checkerNamesFlag(wantType), result)
				}
			}
		}
		check.scope = pkg.Scope()
		outerVar := pkg.Scope().Lookup("X").(*Var)
		for a := 0; a < 6; a++ {
			for b := 0; b < 6; b++ {
				var args []ast.Expr
				var failures []Code
				var positions []int
				wantUses := 0
				check.usedVars[outerVar] = false
				for i, kind := range []int{a, b} {
					at := offset + i
					if kind == 0 {
						args = append(args, nil)
						continue
					}
					e := parse([]string{"", "_", "X", "missing", "int", "X+1"}[kind], at)
					args = append(args, e)
					if kind == 3 {
						failures = append(failures, UndeclaredName)
						positions = append(positions, at)
					}
					if kind == 2 || kind == 5 {
						wantUses++
					}
				}
				got := check.use(args...)
				observe(failures, positions...)
				uses := 0
				for _, e := range args {
					if e == nil {
						continue
					}
					ast.Inspect(e, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok && info.Uses[id] == outerVar {
							uses++
						}
						return true
					})
				}
				if got != (len(failures) == 0) || uses != wantUses || check.usedVars[outerVar] != (wantUses > 0) {
					t.Fatalf("use %d %d: result %t, %d uses, expected %d uses and %d errors", a, b, got, uses, wantUses, len(failures))
				}
				fmt.Fprintf(rows, "2 %d %d %d|%t:%d", a, b, offset, got, uses)
				for _, pos := range positions {
					fmt.Fprintf(rows, ":%d", pos)
				}
				fmt.Fprintln(rows)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

func checkerNamesFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}
