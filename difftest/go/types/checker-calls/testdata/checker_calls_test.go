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

func TestGoLeanTypesCheckerCalls(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_CALLS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/calls", "calls")
	file, err := parser.ParseFile(fs, "decls.go", `package calls
 func F(x uint8, b bool) int { return 0 }
 func V(x uint8, rest ...bool) {}
 func P() (uint8, bool) { return 0, false }
 var S []bool
 `, 0)
	if err != nil {
		t.Fatal(err)
	}
	check := NewChecker(&Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, nil)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	check.version = go1_27
	parse := func(s string) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "call.go", "  "+s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	observe := func(src string, code Code, offset int, reason string) {
		t.Helper()
		if code == 0 {
			if len(diagnostics) != 0 {
				t.Fatalf("%s: unexpected diagnostics %v", src, diagnostics)
			}
		} else if len(diagnostics) != 1 || diagnostics[0].go116code != code || fs.Position(diagnostics[0].Pos).Offset != offset || !strings.Contains(diagnostics[0].Msg, reason) {
			t.Fatalf("%s: got %v, want %v at %d containing %q", src, diagnostics, code, offset, reason)
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	for n := 0; n <= 8; n++ {
		for form, src := range []string{
			fmt.Sprintf("F(%d, true)", n), fmt.Sprintf("F(%d)", n), fmt.Sprintf("F(%d, true, false)", n),
			fmt.Sprintf("F(%d, 0)", n), "F(256, true)", "F(P())", "F(S...)",
			fmt.Sprintf("V(%d)", n), fmt.Sprintf("V(%d, true, false)", n), fmt.Sprintf("V(%d, S...)", n),
			"V()", "V(P()...)", "P()",
		} {
			if n != 0 && (form == 4 || form == 5 || form == 6 || form >= 10) {
				continue
			}
			call := parse(src).(*ast.CallExpr)
			sig := pkg.Scope().Lookup(call.Fun.(*ast.Ident).Name).Type().(*Signature)
			code, reason, label, offset := Code(0), "", "", 0
			switch form {
			case 1, 10:
				code, reason, label, offset = WrongArgCount, "not enough arguments", "arity", 2+strings.LastIndex(src, ")")
			case 2:
				code, reason, label, offset = WrongArgCount, "too many arguments", "arity", 2+strings.Index(src, "false")
			case 3:
				code, reason, label, offset = IncompatibleAssign, "argument to F", "assignment", 2+strings.LastIndex(src, "0")
			case 4:
				code, reason, label, offset = NumericOverflow, "overflows", "overflow", 2+strings.Index(src, "256")
			case 6:
				code, reason, label, offset = NonVariadicDotDotDot, "non-variadic", "dots", 2+strings.Index(src, "...")
			case 11:
				code, reason, label, offset = InvalidDotDotDot, "2-valued", "dots", 2+strings.Index(src, "...")
			}
			suffix := ""
			if code != 0 {
				suffix = fmt.Sprintf(":%s@%d", label, offset)
			}
			var x operand
			check.hasCallOrRecv = false
			if mode := check.callExpr(&x, call); mode != statement || x.expr != call || !check.hasCallOrRecv {
				t.Fatalf("%s: call classification %v and operand %v", src, mode, x)
			}
			observe(src, code, offset, reason)
			result := "int"
			switch call.Fun.(*ast.Ident).Name {
			case "F":
				if x.mode() != value || x.typ() != Typ[Int] {
					t.Fatalf("bad scalar result: %v", x)
				}
			case "V":
				result = "no-value"
				if x.mode() != novalue {
					t.Fatalf("bad void result: %v", x)
				}
			case "P":
				result = "uint8,bool"
				tuple, ok := x.typ().(*Tuple)
				if x.mode() != value || !ok || tuple.Len() != 2 || tuple.At(0).Type() != Typ[Uint8] || tuple.At(1).Type() != Typ[Bool] {
					t.Fatalf("bad tuple result: %v", x)
				}
			}
			fmt.Fprintf(rows, "0 %d|%s%s\n", form, result, suffix)

			call = parse(src).(*ast.CallExpr)
			args := check.exprList(call.Args)
			observe(src, 0, 0, "")
			if got := check.arguments(call, sig, nil, nil, args, nil); got != sig {
				t.Fatalf("%s: signature identity changed", src)
			}
			observe(src, code, offset, reason)
			result = "ok"
			if code == 0 && len(args) > 0 {
				first := args[0]
				if first.typ() != Typ[Uint8] || !first.isValid() {
					t.Fatalf("%s: wrong converted argument %v", src, first)
				}
				result = "uint8"
				if form != 5 {
					if first.mode() != constant_ || first.val.ExactString() != fmt.Sprint(n) {
						t.Fatalf("%s: wrong argument value %v", src, first)
					}
				}
				for i, arg := range args[1:] {
					if form == 9 {
						slice, ok := arg.typ().(*Slice)
						if !ok || slice.Elem() != Typ[Bool] {
							t.Fatalf("%s: wrong spread argument %v", src, arg)
						}
						result += ",[]bool"
					} else {
						if arg.typ() != Typ[Bool] {
							t.Fatalf("%s: wrong Boolean argument %d: %v", src, i+1, arg)
						}
						result += ",bool"
					}
				}
			} else if form == 3 {
				if args[0].typ() != Typ[Uint8] || args[1].isValid() {
					t.Fatalf("%s: assignment state %v", src, args)
				}
			} else if form == 4 && args[0].isValid() {
				t.Fatalf("%s: overflow left valid operand %v", src, args[0])
			}
			fmt.Fprintf(rows, "1 %d|%s%s\n", form, result, suffix)
		}
		for form, items := range [][]string{nil, {fmt.Sprint(n)}, {"P()"}, {fmt.Sprint(n), "true"}, {"Missing", "P()"}} {
			if n != 0 && form != 1 && form != 3 {
				continue
			}
			var exprs []ast.Expr
			for _, item := range items {
				exprs = append(exprs, parse(item))
			}
			args := check.exprList(exprs)
			result := ""
			var types []Type
			var modes []operandMode
			switch form {
			case 1:
				types, modes = []Type{Typ[UntypedInt]}, []operandMode{constant_}
				result = fmt.Sprint(n)
			case 2:
				types, modes = []Type{Typ[Uint8], Typ[Bool]}, []operandMode{value, value}
				result = "tuple:uint8,bool"
			case 3:
				types, modes = []Type{Typ[UntypedInt], Typ[UntypedBool]}, []operandMode{constant_, constant_}
				result = fmt.Sprintf("%d,true", n)
			case 4:
				types, modes = []Type{nil, nil}, []operandMode{invalid, invalid}
				result = "invalid,invalid"
			}
			if len(args) != len(types) {
				t.Fatalf("exprList %v: wrong count %d", items, len(args))
			}
			for i, arg := range args {
				if arg.mode() != modes[i] || (modes[i] != invalid && arg.typ() != types[i]) {
					t.Fatalf("exprList %v: wrong operand %v", items, arg)
				}
			}
			if form == 1 || form == 3 {
				if args[0].val.ExactString() != fmt.Sprint(n) {
					t.Fatalf("wrong untyped constant %v", args[0])
				}
				if form == 3 && args[1].val.ExactString() != "true" {
					t.Fatalf("wrong Boolean constant %v", args[1])
				}
			}
			if form == 4 {
				if len(diagnostics) != 2 || diagnostics[0].go116code != UndeclaredName || diagnostics[1].go116code != TooManyValues ||
					fs.Position(diagnostics[0].Pos).Offset != 2 || fs.Position(diagnostics[1].Pos).Offset != 2 {
					t.Fatalf("exprList %v: unexpected diagnostics %v", items, diagnostics)
				}
				diagnostics = diagnostics[:0]
				check.firstErr = nil
				result += "@2,2"
			} else {
				observe(fmt.Sprint(items), 0, 0, "")
			}
			fmt.Fprintf(rows, "2 %d %d|%s\n", form, n, result)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
