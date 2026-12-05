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
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerSlices(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_SLICES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/slices", "slices")
	file, err := parser.ParseFile(fs, "decls.go", `package slices
 var I int
 var A [3]int
 var A0 [0]int
 var P5 *[5]int
 var P *[3]int
 type MySlice []bool
 var S MySlice
 func F() [3]int { return [3]int{} }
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
		e, err := parser.ParseExprFrom(fs, "slice.go", "  "+s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	suffix := func() string {
		t.Helper()
		var b strings.Builder
		for _, e := range diagnostics {
			label := map[Code]string{InvalidSliceExpr: "slice", NonSliceableOperand: "nonsliceable", SwappedSliceIndices: "order", InvalidConstVal: "conversion", TruncatedFloat: "fraction", InvalidLitIndex: "variable", DuplicateLitKey: "duplicate", OversizeArrayLit: "oversize", IncompatibleAssign: "assignment"}[e.go116code]
			if e.go116code == InvalidIndex {
				switch {
				case strings.Contains(e.Msg, "must not be negative"):
					label = "negative"
				case strings.Contains(e.Msg, "out of bounds"):
					label = "bounds"
				default:
					t.Fatalf("unrecognized index error %v", e)
				}
			}
			if label == "" {
				t.Fatalf("unrecognized diagnostic %v", e)
			}
			fmt.Fprintf(&b, ":%s@%d", label, fs.Position(e.Pos).Offset)
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil
		return b.String()
	}
	position := func(e ast.Expr) int {
		if e == nil {
			return 0
		}
		return fs.Position(e.Pos()).Offset
	}
	type indexInput struct {
		text           string
		kind, typ, val int
	}
	bounds := []indexInput{
		{"", -1, 0, 0}, {"-1", 0, 0, -1}, {"0", 0, 0, 0}, {"1", 0, 0, 1},
		{"2", 0, 0, 2}, {"3", 0, 0, 3}, {"4", 0, 0, 4}, {"I", 1, 0, 0}, {"0.5", 3, 0, 0},
	}
	pkg.Scope().Insert(NewConst(token.NoPos, pkg, "Unknown", Typ[Int], constant.MakeUnknown()))
	for _, base := range []struct {
		text     string
		capacity int
		kind     int
	}{
		{"A", 3, 0}, {"P", 3, 1}, {"S", -1, 2}, {"\"abc\"", 3, 3}, {"F()", 3, 4}, {"I", -1, 5},
		{"A0", 0, 0}, {"P5", 5, 1},
	} {
		for _, low := range bounds {
			for _, high := range bounds {
				for _, max := range bounds {
					if high.kind < 0 && max.kind >= 0 {
						continue
					}
					src := base.text + "[" + low.text + ":" + high.text
					if max.kind >= 0 {
						src += ":" + max.text
					}
					src += "]"
					e := parse(src).(*ast.SliceExpr)
					var x operand
					check.sliceExpr(&x, e)
					result := "invalid"
					switch base.kind {
					case 0, 1:
						s, ok := x.typ().(*Slice)
						if !ok || s.Elem() != Typ[Int] || x.mode() != value {
							t.Fatalf("%s got %v", src, x)
						}
						result = "[]int"
					case 2:
						if x.typ() != pkg.Scope().Lookup("S").Type() || x.mode() != value {
							t.Fatalf("%s changed named slice type", src)
						}
						result = "named-slice"
					case 3:
						if max.kind < 0 {
							if x.typ() != Typ[String] || x.mode() != value {
								t.Fatalf("%s got %v", src, x)
							}
							result = "string"
						} else if x.isValid() {
							t.Fatalf("%s kept a valid operand %v", src, x)
						}
					default:
						if x.isValid() {
							t.Fatalf("%s kept a valid operand %v", src, x)
						}
					}
					fmt.Fprintf(rows, "0 %d %d %d %d %d %d %d %d %d %d %d %d|%s%s\n",
						base.kind, base.capacity, position(e.X), low.kind, low.val, position(e.Low), high.kind, high.val,
						position(e.High), max.kind, max.val, position(e.Max), result, suffix())
				}
			}
		}
	}
	for _, max := range []int64{-1, 0, 3} {
		inputs := []indexInput{
			{"I", 1, 0, 0}, {"1.5", 3, 0, 0}, {"false", 4, 0, 0}, {"Unknown", 5, 0, 0},
		}
		for n := -2; n <= 5; n++ {
			inputs = append(inputs, indexInput{fmt.Sprint(n), 0, 0, n}, indexInput{fmt.Sprintf("%d.0", n), 2, 0, n})
			if n >= 0 {
				inputs = append(inputs, indexInput{fmt.Sprintf("uint8(%d)", n), 0, 1, n})
			}
		}
		for _, in := range inputs {
			e := parse(in.text)
			typ, val := check.index(e, max)
			fmt.Fprintf(rows, "1 %d %d %d %d %d|%s:%d%s\n", in.kind, in.typ, max, in.val, position(e), typ, val, suffix())
		}
	}
	type element struct {
		text                         string
		keyKind, keyValue, valueKind int
	}
	items := []element{
		{"1", -1, 0, 0}, {"0: 1", 0, 0, 0}, {"1: 1", 0, 1, 0}, {"2: 1", 0, 2, 0},
		{"I: 1", 1, 0, 0}, {"true", -1, 0, 1}, {"0: true", 0, 0, 1}, {"1: true", 0, 1, 1},
		{"-1: true", 0, -1, 1}, {"0.5: 1", 3, 0, 0},
	}
	runElements := func(length int64, target int, forms []element) {
		texts := make([]string, len(forms))
		for i, form := range forms {
			texts[i] = form.text
		}
		elementType := []Type{Typ[Int], Typ[Bool]}[target]
		literalType := "[]" + elementType.String()
		if length >= 0 {
			literalType = fmt.Sprintf("[%d]%s", length, elementType)
		}
		lit := parse(literalType + "{" + strings.Join(texts, ", ") + "}").(*ast.CompositeLit)
		got := check.indexedElts(lit.Elts, elementType, length)
		fmt.Fprintf(rows, "2 %d %d", length, target)
		for i, form := range forms {
			e := lit.Elts[i]
			v := e
			if keyed, ok := e.(*ast.KeyValueExpr); ok {
				v = keyed.Value
			}
			fmt.Fprintf(rows, " %d %d %d %d %d", form.keyKind, form.keyValue, position(e), form.valueKind, position(v))
		}
		fmt.Fprintf(rows, "|%d%s\n", got, suffix())
	}
	for _, length := range []int64{-1, 2} {
		for target := 0; target < 2; target++ {
			runElements(length, target, nil)
			for _, a := range items {
				runElements(length, target, []element{a})
				for _, b := range items {
					runElements(length, target, []element{a, b})
					for _, c := range items {
						runElements(length, target, []element{a, b, c})
					}
				}
			}
			runElements(length, target, []element{items[0], items[1], items[2], items[6], items[7]})
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
